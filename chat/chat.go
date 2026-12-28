// Package chat provides an interface for conversations with a command. The
// command runs once for every reply and can be anything that reads a prompt
// from stdin, such as the command-line tool of a language model:
//
// $ gum chat -- ollama run phi4-mini
//
// Messages that start with a slash are commands, and with several roles, those
// that start with an at sign are for a specific one:
//
// $ gum chat --role "fast=ollama run phi4-mini" --role "smart=claude -p"
//
// It can also be the script of a wizard, which reads the answers so far and
// prints the next step, both as JSON:
//
// $ gum chat --json -- ./wizard.sh
//
// Going back drops the last answer, and the command runs again with those that
// are left. It has no state of its own to undo.
package chat

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"

	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/spinner"
	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"charm.land/gum/v2/mouse"
	"charm.land/lipgloss/v2"
)

// phase is what the conversation is waiting for.
type phase int

const (
	asking   phase = iota // the user to answer
	waiting               // the handler to end
	failed                // the user to retry or go back
	finished              // the user to confirm the end of the wizard
)

type keymap struct {
	Abort, Quit, Leave, Stop, Back, Retry, Finish, PageUp, PageDown key.Binding
}

func defaultKeymap() keymap {
	return keymap{
		Abort:    key.NewBinding(key.WithKeys("ctrl+c")),
		Quit:     key.NewBinding(key.WithKeys("esc"), key.WithHelp("esc", "quit")),
		Leave:    key.NewBinding(key.WithKeys("esc"), key.WithHelp("esc", "cancel")),
		Stop:     key.NewBinding(key.WithKeys("esc"), key.WithHelp("esc", "stop")),
		Back:     key.NewBinding(key.WithKeys("ctrl+z"), key.WithHelp("ctrl+z", "back")),
		Retry:    key.NewBinding(key.WithKeys("enter", "r"), key.WithHelp("enter", "retry")),
		Finish:   key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "finish")),
		PageUp:   key.NewBinding(key.WithKeys("pgup")),
		PageDown: key.NewBinding(key.WithKeys("pgdown")),
	}
}

// runner starts handlers, and can stop and wait for all of them.
type runner struct {
	ctx   context.Context //nolint:containedctx
	group *sync.WaitGroup
}

type model struct {
	runner   runner
	roles    []*target
	role     *target // plain messages go to this one
	commands []*target
	modes    []mode
	wizard   bool
	markdown bool
	theme    string

	phase     phase
	history   []*exchange
	step      step // the current one, valid when asking or finished
	field     field
	handler   *handler // the running one, nil if there is none
	err       error
	problem   string // why the last answer is rejected
	submitted bool   // the wizard is complete
	quitting  bool

	width, height int
	padding       []int
	header        string
	prompt        string
	placeholder   string
	view          viewport.Model
	spinner       spinner.Model
	ticks         int // of the spinner for this handler
	showHelp      bool
	help          help.Model
	keymap        keymap
	mouse         bool
	clicks        mouse.Clicks

	look          fieldStyle
	headerStyle   lipgloss.Style
	answerStyle   lipgloss.Style
	questionStyle lipgloss.Style
	errorStyle    lipgloss.Style
}

func (m model) Init() tea.Cmd {
	return func() tea.Msg { return startMsg{} }
}

// startMsg begins the conversation.
type startMsg struct{}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	cmd := m.handle(msg)
	if !m.quitting {
		m.refresh()
	}
	return m, cmd
}

// handle changes the conversation according to a message.
func (m *model) handle(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case startMsg:
		if m.wizard {
			return m.run()
		}
		return m.ask(m.message(), nil)

	case tea.WindowSizeMsg:
		m.width = max(msg.Width-m.padding[1]-m.padding[3], 1)
		m.height = max(msg.Height-m.padding[0]-m.padding[2], 1)
		m.help.SetWidth(m.width)
		if m.field != nil {
			m.field.resize(m.width, m.fieldHeight())
		}
		return nil

	case spinner.TickMsg:
		if m.phase != waiting {
			return nil
		}
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		if cmd != nil {
			m.ticks++
		}
		return cmd

	case outputMsg:
		if msg.handler != m.handler {
			return nil
		}
		m.stream()
		return m.handler.wait

	case exitMsg:
		if msg.handler != m.handler {
			return nil
		}
		return m.exited()

	case tea.MouseWheelMsg:
		at := msg.Mouse()
		if _, ok := m.inField(at.X, at.Y); ok {
			if f, ok := m.field.(scroller); ok {
				f.scroll(mouse.WheelDelta(msg))
				return nil
			}
		}
		m.scroll(mouse.WheelDelta(msg))
		return nil

	case tea.MouseClickMsg:
		return m.click(msg.Mouse(), time.Now())

	case tea.KeyPressMsg:
		return m.press(msg)
	}
	return m.updateField(msg)
}

// press handles a key.
func (m *model) press(msg tea.KeyPressMsg) tea.Cmd {
	km := m.keymap
	switch {
	case key.Matches(msg, km.Abort):
		m.quitting = true
		return tea.Interrupt
	case key.Matches(msg, km.Quit):
		if m.phase == waiting && len(m.history) > 0 {
			return m.stop()
		}
		if f, ok := m.field.(leaver); ok && m.phase == asking && f.leave() {
			return nil
		}
		m.quitting = true
		return tea.Quit
	case key.Matches(msg, km.Back):
		return m.back(len(m.history) - 1)
	case key.Matches(msg, km.PageUp):
		m.scroll(-m.view.Height())
		return nil
	case key.Matches(msg, km.PageDown):
		m.scroll(m.view.Height())
		return nil
	case m.phase == failed && key.Matches(msg, km.Retry):
		return m.run()
	case m.phase == finished && key.Matches(msg, km.Finish):
		return m.finish()
	}
	return m.updateField(msg)
}

// updateField passes a message to the field, if there is one.
func (m *model) updateField(msg tea.Msg) tea.Cmd {
	if m.phase != asking || m.field == nil {
		return nil
	}
	submit, cmd := m.field.update(msg)
	if submit {
		return m.submit()
	}
	return cmd
}

// message returns the step that asks for the next message of a chat.
func (m *model) message() step {
	placeholder := m.placeholder
	switch {
	case placeholder != "":
	case len(m.roles) > 1:
		placeholder = "Message " + m.role.name + "..."
	default:
		placeholder = "Write a message..."
	}
	return step{Type: typeText, Placeholder: placeholder}
}

// ask lets the user answer a step, starting with the given answer.
func (m *model) ask(s step, initial any) tea.Cmd {
	m.phase = asking
	m.step = s
	m.problem = ""
	if m.wizard {
		m.field = newField(s, initial, m.look, m.width, m.fieldHeight())
	} else {
		m.field = newMessageField(s, initial, m.modes, m.look, m.width, m.fieldHeight())
	}
	return m.field.focus()
}

// submit adds the answer of the user and runs the handler on it.
func (m *model) submit() tea.Cmd {
	answer := m.field.answer()
	if m.wizard {
		return m.sendTo(m.role, answer)
	}
	return m.send(answer)
}

// run starts the handler for the conversation so far.
func (m *model) run() tea.Cmd {
	to := m.role
	input := wizardInput(m.history)
	if !m.wizard {
		last := m.last()
		last.reply, last.complete, last.lines = "", false, nil
		to = last.to
		input = chatInput(m.history)
	}
	m.phase = waiting
	m.field = nil
	m.err = nil
	m.ticks = 0
	m.handler = startHandler(m.runner.ctx, to.command, input, m.runner.group)
	m.view.GotoBottom()
	return tea.Batch(m.handler.wait, m.spinner.Tick)
}

// last returns the exchange that is being replied to.
func (m *model) last() *exchange { return m.history[len(m.history)-1] }

// stream shows what the handler of a chat printed so far.
func (m *model) stream() {
	if m.wizard {
		return
	}
	last := m.last()
	last.reply = strings.TrimSpace(clean(m.handler.output()))
	last.lines = nil
}

// exited handles the end of the handler.
func (m *model) exited() tea.Cmd {
	h := m.handler
	m.stream()
	m.handler = nil
	if h.err != nil {
		text := strings.TrimSpace(clean(h.stderr.String()))
		if text == "" {
			text = h.err.Error()
		}
		return m.fail(errors.New(text))
	}

	if !m.wizard {
		if m.last().reply == "" && !m.last().to.local {
			return m.fail(errors.New("the command printed no reply"))
		}
		m.last().complete = true
		return m.ask(m.message(), nil)
	}

	next, err := parseStep(h.output())
	if err != nil {
		return m.fail(err)
	}
	if next.Done {
		m.step = next
		if next.Message == "" {
			return m.finish()
		}
		m.phase = finished
		return nil
	}
	if next.Error != "" && len(m.history) > 0 && m.last().step.ID == next.ID {
		return m.reask(next)
	}
	if slices.ContainsFunc(m.history, func(e *exchange) bool { return e.step.ID == next.ID }) {
		return m.fail(fmt.Errorf("the command asked for %q again", next.ID))
	}
	return m.ask(next, next.Value)
}

// reask takes back the last answer, which the handler rejected, and lets the
// user change it.
func (m *model) reask(s step) tea.Cmd {
	rejected := m.last()
	m.history = m.history[:len(m.history)-1]
	initial := s.Value
	if s.accepts(rejected.step) {
		initial = rejected.answer
	}
	cmd := m.ask(s, initial)
	m.problem = s.Error
	m.view.GotoBottom()
	return cmd
}

// fail shows an error of the handler.
func (m *model) fail(err error) tea.Cmd {
	m.phase = failed
	m.err = err
	return nil
}

// finish ends a wizard that is complete.
func (m *model) finish() tea.Cmd {
	m.submitted = true
	m.quitting = true
	return tea.Quit
}

// cancel stops the handler, if it is running.
func (m *model) cancel() {
	if m.handler != nil {
		m.handler.stop()
		m.handler = nil
	}
}

// stop cancels a reply. What there is of it is kept, without any the user can
// edit their answer.
func (m *model) stop() tea.Cmd {
	if m.wizard || m.last().reply == "" {
		return m.back(len(m.history) - 1)
	}
	m.cancel()
	m.last().complete = true
	m.last().lines = nil
	return m.ask(m.message(), nil)
}

// back returns to an earlier exchange to answer it again, dropping it and those
// that follow.
func (m *model) back(index int) tea.Cmd {
	if index < 0 {
		return nil
	}
	m.cancel()
	m.err = nil
	e := m.history[index]
	m.history = m.history[:index]
	m.view.GotoBottom()
	if m.wizard {
		return m.ask(e.step, e.answer)
	}
	if _, ok := e.answer.(string); ok {
		m.role = e.to
	}
	return m.ask(m.message(), e.answer)
}

// scroll moves the conversation down by a number of lines.
func (m *model) scroll(lines int) {
	m.view.SetYOffset(m.view.YOffset() + lines)
}

// click handles a click of the mouse.
func (m *model) click(at tea.Mouse, now time.Time) tea.Cmd {
	if at.Button != tea.MouseLeft {
		return nil
	}
	if y, ok := m.inField(at.X, at.Y); ok {
		m.clicks.Reset()
		if m.field.click(at.X-m.padding[3], y, now) {
			return m.submit()
		}
		return nil
	}

	index, ok := m.answerAt(at.Y)
	if !ok {
		m.clicks.Reset()
		return nil
	}
	// A single click does nothing, as going back drops what follows.
	bindings := mouse.Options{Left: mouse.None, LeftDouble: mouse.Submit}
	if action, _ := m.clicks.Resolve(bindings, at.Button, index, now); action == mouse.Submit {
		return m.back(index)
	}
	return nil
}
