package chat

import (
	"fmt"
	"time"

	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/textarea"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/gum/v2/cursor"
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

// scroller is a field that the wheel of the mouse scrolls.
type scroller interface{ scroll(rows int) }

// leaver is a field with something to leave before quitting, such as a search.
type leaver interface {
	// canLeave returns whether there is something to leave right now.
	canLeave() bool
	// leave returns whether there was something to leave.
	leave() bool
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
	case typeNote:
		f = noteField{}
	case typeFile:
		f = newFileField(s, toText(initial), look)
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

var continueKey = key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "continue"))

// noteField only waits for the user to have read the message of the step.
type noteField struct{}

func (noteField) focus() tea.Cmd { return nil }

func (noteField) update(msg tea.Msg) (bool, tea.Cmd) {
	press, ok := msg.(tea.KeyPressMsg)
	return ok && key.Matches(press, continueKey), nil
}

func (noteField) click(int, int, time.Time) bool { return false }
func (noteField) resize(int, int)                {}
func (noteField) view() string                   { return "" }
func (noteField) answer() any                    { return true }
func (noteField) bindings() []key.Binding        { return []key.Binding{continueKey} }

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
