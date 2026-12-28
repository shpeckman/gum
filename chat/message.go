package chat

import (
	"slices"
	"strings"
	"time"
	"unicode"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// maxSuggestions is how many suggestions are visible at once.
const maxSuggestions = 5

// Prefixes of the modes of messages.
const (
	prefixCommand = "/"
	prefixRole    = "@"
)

// mode is a kind of message other than plain text. It is entered by typing its
// prefix first, and its messages start with a name.
type mode struct {
	prefix      string
	key         key.Binding // for the help
	suggestions []suggestion
}

// suggestion is a name that can be used in a mode.
type suggestion struct{ name, help string }

// draft is a message in a mode, without its prefix.
type draft struct{ prefix, text string }

// split returns the name the message starts with, and what follows it.
func (d draft) split() (name, text string) {
	i := strings.IndexFunc(d.text, unicode.IsSpace)
	if i < 0 {
		return d.text, ""
	}
	return d.text[:i], strings.TrimSpace(d.text[i:])
}

var (
	completeKey = key.NewBinding(key.WithKeys("tab"), key.WithHelp("tab", "complete"))
	previousKey = key.NewBinding(key.WithKeys("up", "ctrl+p"))
	nextKey     = key.NewBinding(key.WithKeys("down", "ctrl+n"))
)

// messageField asks for a message of a chat. Its answer is a string, or a draft
// in one of the modes.
type messageField struct {
	*textField
	look          fieldStyle
	placeholder   string
	modes         []mode
	mode          *mode // nil for plain text
	selected      int   // index in the matching suggestions
	problem       string
	width, height int
}

func newMessageField(s step, initial any, modes []mode, look fieldStyle, width, height int) *messageField {
	f := &messageField{textField: newTextField(s, look), look: look, modes: modes, width: width, height: height}
	f.placeholder = f.area.Placeholder
	text := initial
	if d, ok := initial.(draft); ok {
		text = d.text
		if i := slices.IndexFunc(modes, func(m mode) bool { return m.prefix == d.prefix }); i >= 0 {
			f.enter(&modes[i])
		}
	}
	f.layout()
	f.area.SetValue(toText(text))
	f.layout()
	return f
}

// enter switches to a mode, or to plain text if it is nil.
func (f *messageField) enter(m *mode) {
	f.mode = m
	f.selected = 0
	f.problem = ""
	if m == nil {
		f.setPrompt(f.look.prompt)
		f.area.Placeholder = f.placeholder
	} else {
		f.setPrompt(m.prefix)
		f.area.Placeholder = ""
	}
	f.layout()
}

// leave switches back to plain text, keeping what was typed, and returns whether
// the field was in another mode.
func (f *messageField) leave() bool {
	if f.mode == nil {
		return false
	}
	f.enter(nil)
	return true
}

// fail shows why a message can't be sent.
func (f *messageField) fail(problem string) {
	f.problem = problem
	f.layout()
}

// matches returns the suggestions for the name, while it is being typed.
func (f *messageField) matches() []suggestion {
	name := f.area.Value()
	if f.mode == nil || strings.ContainsFunc(name, unicode.IsSpace) {
		return nil
	}
	var list []suggestion
	for _, s := range f.mode.suggestions {
		if strings.HasPrefix(strings.ToLower(s.name), strings.ToLower(name)) {
			list = append(list, s)
		}
	}
	return list
}

// window returns the range of the matches that is visible.
func (f *messageField) window(count int) (start, end int) {
	size := max(min(count, maxSuggestions, f.height-1), 0)
	start = max(f.selected-size+1, 0)
	return start, min(start+size, count)
}

// complete replaces a name that is being typed with the selected suggestion.
func (f *messageField) complete(suffix string) {
	list := f.matches()
	if f.selected < len(list) {
		f.area.SetValue(list[f.selected].name + suffix)
	}
}

func (f *messageField) update(msg tea.Msg) (bool, tea.Cmd) {
	press, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return f.edit(msg)
	}
	value := f.area.Value()

	if f.mode == nil {
		for i := range f.modes {
			if value == "" && press.Text == f.modes[i].prefix {
				f.enter(&f.modes[i])
				return false, nil
			}
		}
		return f.edit(msg)
	}

	list := f.matches()
	atStart := f.area.Line() == 0 && f.area.Column() == 0
	switch {
	case key.Matches(press, submitKey):
		if value == "" {
			return false, nil
		}
		if !slices.ContainsFunc(list, func(s suggestion) bool { return s.name == value }) {
			f.complete("")
		}
		return true, nil
	case value == "" && press.Text == f.mode.prefix:
		// Typing the prefix twice writes it.
		f.enter(nil)
		f.area.InsertString(press.Text)
		return false, nil
	case atStart && key.Matches(press, f.area.KeyMap.DeleteCharacterBackward):
		f.leave()
		return false, nil
	case len(list) > 0 && key.Matches(press, previousKey):
		f.selected = (f.selected + len(list) - 1) % len(list)
		return false, nil
	case len(list) > 0 && key.Matches(press, nextKey):
		f.selected = (f.selected + 1) % len(list)
		return false, nil
	case key.Matches(press, completeKey):
		f.complete(" ")
		f.layout()
		return false, nil
	}
	return f.edit(msg)
}

// edit passes a message to the text.
func (f *messageField) edit(msg tea.Msg) (bool, tea.Cmd) {
	before := f.area.Value()
	submit, cmd := f.textField.update(msg)
	if f.area.Value() != before {
		f.selected = 0
		f.problem = ""
		f.layout()
	}
	return submit, cmd
}

func (f *messageField) click(_, y int, _ time.Time) bool {
	start, end := f.window(len(f.matches()))
	if i := start + y - lipgloss.Height(f.area.View()); i >= start && i < end {
		f.selected = i
		f.complete(" ")
		f.layout()
	}
	return false
}

func (f *messageField) resize(width, height int) {
	f.width, f.height = width, height
	f.layout()
}

// layout gives the text the space that is left by what is below it.
func (f *messageField) layout() {
	start, end := f.window(len(f.matches()))
	below := end - start
	if f.problem != "" {
		below++
	}
	f.textField.resize(f.width, f.height-below)
}

func (f *messageField) view() string {
	lines := []string{f.area.View()}
	list := f.matches()
	names := 0
	for _, s := range list {
		names = max(names, lipgloss.Width(s.name))
	}
	start, end := f.window(len(list))
	for i := start; i < end; i++ {
		s := list[i]
		name := s.name + strings.Repeat(" ", names-lipgloss.Width(s.name))
		marker := "  "
		if i == f.selected {
			marker = "> "
			name = f.look.selected.Render(name)
		}
		line := marker + name + "  " + f.look.subdued.Render(s.help)
		lines = append(lines, ansi.Truncate(line, f.width, "…"))
	}
	if f.problem != "" {
		lines = append(lines, ansi.Truncate(f.look.problem.Render(f.problem), f.width, "…"))
	}
	return strings.Join(lines, "\n")
}

func (f *messageField) answer() any {
	if f.mode == nil {
		return f.area.Value()
	}
	return draft{prefix: f.mode.prefix, text: f.area.Value()}
}

func (f *messageField) bindings() []key.Binding {
	if f.mode != nil && len(f.matches()) > 0 {
		return []key.Binding{submitKey, completeKey}
	}
	list := f.textField.bindings()
	if f.mode == nil && f.area.Value() == "" {
		for _, m := range f.modes {
			list = append(list, m.key)
		}
	}
	return list
}

func (f *messageField) canLeave() bool { return f.mode != nil }
