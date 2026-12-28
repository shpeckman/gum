package chat

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/textarea"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/gum/v2/cursor"
	"charm.land/gum/v2/mouse"
	"charm.land/gum/v2/style"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// field is what the user answers a step with. There is one for every type of
// step.
type field interface {
	// focus returns the command to start with.
	focus() tea.Cmd
	// update handles a message, and returns whether the user submitted.
	update(msg tea.Msg) (submit bool, cmd tea.Cmd)
	// click handles a left click at a position in the view, and returns whether
	// the user submitted.
	click(x, y int, now time.Time) (submit bool)
	// resize sets the size the view has to fit in.
	resize(width, height int)
	view() string
	answer() any
	bindings() []key.Binding
}

// fieldStyle is how fields look.
type fieldStyle struct {
	prompt      string
	cursorMode  string
	cursorStyle style.Styles
	promptStyle lipgloss.Style
	selected    lipgloss.Style
	subdued     lipgloss.Style
	problem     lipgloss.Style
}

// newField returns the field for a step, filled with the given answer.
func newField(s step, initial any, look fieldStyle, width, height int) field {
	var f field
	switch s.Type {
	case typeChoose:
		f = newChooseField(s, initial, look)
	case typeConfirm:
		answer, ok := initial.(bool)
		f = &confirmField{step: s, yes: answer || !ok, look: look}
	case typePassword:
		f = newPasswordField(s, toText(initial), look)
	default:
		// The width has to be known before the text is, see resize.
		text := newTextField(s, look)
		text.resize(width, height)
		text.area.SetValue(toText(initial))
		return text
	}
	f.resize(width, height)
	return f
}

// toText returns an initial answer as text.
func toText(value any) string {
	if value == nil {
		return ""
	}
	return clean(fmt.Sprint(value))
}

var submitKey = key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "submit"))

// textField asks for text of any number of lines.
type textField struct{ area textarea.Model }

func newTextField(s step, look fieldStyle) *textField {
	a := textarea.New()
	a.Placeholder = clean(s.Placeholder)
	a.ShowLineNumbers = false
	a.CharLimit = 0
	a.MaxContentHeight = 10000
	a.MinHeight = 1
	a.DynamicHeight = true
	a.KeyMap.InsertNewline = key.NewBinding(
		key.WithKeys("ctrl+j", "shift+enter", "alt+enter"),
		key.WithHelp("ctrl+j", "new line"),
	)
	styles := a.Styles()
	styles.Focused = textarea.StyleState{Placeholder: look.subdued, Prompt: look.promptStyle}
	styles.Blurred = styles.Focused
	a.SetStyles(styles)
	cursor.TextArea(&a, look.cursorMode, look.cursorStyle)
	f := &textField{area: a}
	f.setPrompt(look.prompt)
	return f
}

// setPrompt changes what is before the first line. The field has to be resized
// afterwards.
func (f *textField) setPrompt(prompt string) {
	f.area.SetPromptFunc(lipgloss.Width(prompt), func(info textarea.PromptInfo) string {
		if info.LineNumber == 0 {
			return prompt
		}
		return ""
	})
}

func (f *textField) focus() tea.Cmd { return f.area.Focus() }

func (f *textField) update(msg tea.Msg) (bool, tea.Cmd) {
	if msg, ok := msg.(tea.KeyPressMsg); ok && key.Matches(msg, submitKey) {
		return true, nil
	}
	var cmd tea.Cmd
	f.area, cmd = f.area.Update(msg)
	return false, cmd
}

func (f *textField) click(int, int, time.Time) bool { return false }

func (f *textField) resize(width, height int) {
	f.area.MaxHeight = max(height, 1)
	f.area.SetWidth(width)
}

func (f *textField) view() string { return f.area.View() }
func (f *textField) answer() any  { return f.area.Value() }

func (f *textField) bindings() []key.Binding {
	return []key.Binding{submitKey, f.area.KeyMap.InsertNewline}
}

// passwordField asks for a line of text without showing it.
type passwordField struct{ input textinput.Model }

func newPasswordField(s step, initial string, look fieldStyle) *passwordField {
	i := textinput.New()
	i.EchoMode = textinput.EchoPassword
	i.EchoCharacter = '•'
	i.Placeholder = oneLine(s.Placeholder)
	i.Prompt = look.prompt
	i.SetValue(initial)

	styles := i.Styles()
	styles.Focused.Prompt = look.promptStyle
	i.SetStyles(styles)
	cursor.TextInput(&i, look.cursorMode, look.cursorStyle)
	return &passwordField{input: i}
}

func (f *passwordField) focus() tea.Cmd { return f.input.Focus() }

func (f *passwordField) update(msg tea.Msg) (bool, tea.Cmd) {
	if msg, ok := msg.(tea.KeyPressMsg); ok && key.Matches(msg, submitKey) {
		return true, nil
	}
	var cmd tea.Cmd
	f.input, cmd = f.input.Update(msg)
	return false, cmd
}

func (f *passwordField) click(int, int, time.Time) bool { return false }

func (f *passwordField) resize(width, _ int) {
	// The cursor takes a column after the text.
	f.input.SetWidth(max(width-lipgloss.Width(f.input.Prompt)-1, 1))
}

func (f *passwordField) view() string            { return f.input.View() }
func (f *passwordField) answer() any             { return f.input.Value() }
func (f *passwordField) bindings() []key.Binding { return []key.Binding{submitKey} }

var (
	upKey     = key.NewBinding(key.WithKeys("up", "k", "ctrl+p"))
	downKey   = key.NewBinding(key.WithKeys("down", "j", "ctrl+n"))
	homeKey   = key.NewBinding(key.WithKeys("home", "g"))
	endKey    = key.NewBinding(key.WithKeys("end", "G"))
	moveKey   = key.NewBinding(key.WithKeys("up", "down"), key.WithHelp("↓↑", "navigate"))
	toggleKey = key.NewBinding(key.WithKeys("space", "x", "tab"), key.WithHelp("x", "toggle"))
)

// maxOptions is the largest number of options to show at once.
const maxOptions = 10

// chooseField asks to pick one or more options.
type chooseField struct {
	step     step
	selected []bool
	index    int
	offset   int // first option shown
	width    int
	height   int
	clicks   mouse.Clicks
	look     fieldStyle
}

func newChooseField(s step, initial any, look fieldStyle) *chooseField {
	f := &chooseField{step: s, selected: make([]bool, len(s.Options)), look: look}

	var picked []string
	switch initial := initial.(type) {
	case string:
		picked = []string{initial}
	case []string:
		picked = initial
	case []any: // decoded from JSON
		for _, option := range initial {
			picked = append(picked, fmt.Sprint(option))
		}
	}
	for i := len(s.Options) - 1; i >= 0; i-- {
		if !slices.Contains(picked, s.Options[i]) {
			continue
		}
		f.index = i
		if s.multiple() {
			f.toggle(i)
		}
	}
	return f
}

// toggle selects or deselects an option, unless that exceeds the limit.
func (f *chooseField) toggle(i int) {
	count := 0
	for _, selected := range f.selected {
		if selected {
			count++
		}
	}
	if f.selected[i] || count < f.step.limit() {
		f.selected[i] = !f.selected[i]
	}
}

// move puts the cursor on an option, as close to the given one as possible.
func (f *chooseField) move(index int) {
	f.index = min(max(index, 0), len(f.step.Options)-1)
	f.offset = min(max(f.offset, f.index-f.height+1), f.index)
	f.offset = min(f.offset, max(len(f.step.Options)-f.height, 0))
}

func (f *chooseField) focus() tea.Cmd { return nil }

func (f *chooseField) update(msg tea.Msg) (bool, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.MouseWheelMsg:
		f.move(f.index + mouse.WheelDelta(msg))
	case tea.KeyPressMsg:
		count := len(f.step.Options)
		switch {
		case key.Matches(msg, submitKey):
			return true, nil
		case key.Matches(msg, upKey):
			f.move((f.index - 1 + count) % count)
		case key.Matches(msg, downKey):
			f.move((f.index + 1) % count)
		case key.Matches(msg, homeKey):
			f.move(0)
		case key.Matches(msg, endKey):
			f.move(count - 1)
		case key.Matches(msg, toggleKey) && f.step.multiple():
			f.toggle(f.index)
		}
	}
	return false, nil
}

func (f *chooseField) click(_, y int, now time.Time) bool {
	i := f.offset + y
	if i >= len(f.step.Options) {
		return false
	}
	f.move(i)
	if f.step.multiple() {
		f.toggle(i)
		return false
	}
	bindings := mouse.Options{Left: mouse.Focus, LeftDouble: mouse.Submit}
	action, _ := f.clicks.Resolve(bindings, tea.MouseLeft, i, now)
	return action == mouse.Submit
}

func (f *chooseField) resize(width, height int) {
	f.width = width
	f.height = max(min(height, maxOptions, len(f.step.Options)), 1)
	f.move(f.index)
}

func (f *chooseField) view() string {
	rows := make([]string, 0, f.height)
	for i := f.offset; i < min(f.offset+f.height, len(f.step.Options)); i++ {
		row := strings.Repeat(" ", lipgloss.Width(f.look.prompt))
		if i == f.index {
			row = f.look.prompt
		}
		if f.step.multiple() {
			if f.selected[i] {
				row += "✓ "
			} else {
				row += "• "
			}
		}
		row = ansi.Truncate(row+oneLine(f.step.Options[i]), f.width, "…")
		if i == f.index || f.selected[i] {
			row = f.look.selected.Render(row)
		}
		rows = append(rows, row)
	}
	return strings.Join(rows, "\n")
}

func (f *chooseField) answer() any {
	if !f.step.multiple() {
		return f.step.Options[f.index]
	}
	picked := []string{}
	for i, option := range f.step.Options {
		if f.selected[i] {
			picked = append(picked, option)
		}
	}
	return picked
}

func (f *chooseField) bindings() []key.Binding {
	if f.step.multiple() {
		return []key.Binding{submitKey, toggleKey, moveKey}
	}
	return []key.Binding{submitKey, moveKey}
}

var (
	yesKey    = key.NewBinding(key.WithKeys("y", "Y"))
	noKey     = key.NewBinding(key.WithKeys("n", "N"))
	switchKey = key.NewBinding(
		key.WithKeys("left", "right", "h", "l", "tab", "shift+tab"),
		key.WithHelp("←→", "toggle"),
	)
)

// confirmField asks a yes or no question.
type confirmField struct {
	step  step
	yes   bool
	width int
	look  fieldStyle
}

// buttons returns the two buttons and the column the second one starts at.
func (f *confirmField) buttons() (yes, no string, column int) {
	button := func(label string, active bool) string {
		label = ansi.Truncate("  "+oneLine(label)+"  ", max(f.width/2-1, 1), "…") //nolint:mnd
		if active {
			return f.look.selected.Reverse(true).Render(label)
		}
		return label
	}
	yes = button(f.step.Affirmative, f.yes)
	return yes, button(f.step.Negative, !f.yes), lipgloss.Width(yes) + 1
}

func (f *confirmField) focus() tea.Cmd { return nil }

func (f *confirmField) update(msg tea.Msg) (bool, tea.Cmd) {
	press, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return false, nil
	}
	switch {
	case key.Matches(press, submitKey):
		return true, nil
	case key.Matches(press, yesKey):
		f.yes = true
		return true, nil
	case key.Matches(press, noKey):
		f.yes = false
		return true, nil
	case key.Matches(press, switchKey):
		f.yes = !f.yes
	}
	return false, nil
}

func (f *confirmField) click(x, _ int, _ time.Time) bool {
	yes, no, column := f.buttons()
	switch {
	case x < lipgloss.Width(yes):
		f.yes = true
	case x >= column && x < column+lipgloss.Width(no):
		f.yes = false
	default:
		return false
	}
	return true
}

func (f *confirmField) resize(width, _ int) { f.width = width }

func (f *confirmField) view() string {
	yes, no, _ := f.buttons()
	return yes + " " + no
}

func (f *confirmField) answer() any { return f.yes }

func (f *confirmField) bindings() []key.Binding {
	return []key.Binding{submitKey, switchKey}
}
