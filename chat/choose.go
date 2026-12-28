package chat

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"charm.land/gum/v2/mouse"
	"github.com/charmbracelet/x/ansi"
)

var (
	toggleKey = key.NewBinding(key.WithKeys("space", "x", "tab"), key.WithHelp("x", "toggle"))
	searchKey = key.NewBinding(key.WithKeys("/"), key.WithHelp("/", "search"))
	eraseKey  = key.NewBinding(key.WithKeys("backspace"))

	// Letters are part of the search while there is one.
	searchToggleKey = key.NewBinding(key.WithKeys("tab"), key.WithHelp("tab", "toggle"))
)

// chooseField asks to pick one or more options.
type chooseField struct {
	step      step
	selected  []bool // by option
	matches   []int  // options that match the search, the rows of the list
	list      list
	searching bool
	query     string
	width     int
	height    int
	clicks    mouse.Clicks
	look      fieldStyle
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
		f.list.index = i
		if s.multiple() {
			f.toggle(i)
		}
	}
	f.search("")
	return f
}

// search shows only the options that contain the text, keeping the cursor on
// its option if that is one of them.
func (f *chooseField) search(query string) {
	current := f.list.index
	if f.matches != nil {
		current = f.option()
	}
	f.query = query
	f.matches = []int{}
	row := 0
	for i, option := range f.step.Options {
		if !strings.Contains(strings.ToLower(oneLine(option)), strings.ToLower(query)) {
			continue
		}
		if i == current {
			row = len(f.matches)
		}
		f.matches = append(f.matches, i)
	}
	f.list.count = len(f.matches)
	f.list.index = row
	f.resize(f.width, f.height)
}

// option returns the option with the cursor, -1 if nothing matches the search.
func (f *chooseField) option() int {
	if len(f.matches) == 0 {
		return -1
	}
	return f.matches[f.list.index]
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

func (f *chooseField) focus() tea.Cmd { return nil }

func (f *chooseField) scroll(rows int) { f.list.move(f.list.index + rows) }

func (f *chooseField) canLeave() bool { return f.searching }

func (f *chooseField) leave() bool {
	if !f.searching {
		return false
	}
	f.searching = false
	f.search("")
	return true
}

func (f *chooseField) update(msg tea.Msg) (bool, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.PasteMsg:
		if f.searching {
			f.search(f.query + oneLine(msg.Content))
		}
	case tea.KeyPressMsg:
		return f.press(msg), nil
	}
	return false, nil
}

// press handles a key, and returns whether the user submitted.
func (f *chooseField) press(msg tea.KeyPressMsg) bool {
	switch {
	case key.Matches(msg, submitKey):
		return len(f.matches) > 0
	case f.searching && msg.Text != "":
		f.search(f.query + msg.Text)
	case f.searching && key.Matches(msg, eraseKey):
		if f.query == "" {
			f.leave()
			break
		}
		runes := []rune(f.query)
		f.search(string(runes[:len(runes)-1]))
	case key.Matches(msg, searchKey):
		f.searching = true
		f.resize(f.width, f.height)
	case key.Matches(msg, toggleKey):
		if f.step.multiple() && len(f.matches) > 0 {
			f.toggle(f.option())
		}
	default:
		f.list.press(msg)
	}
	return false
}

func (f *chooseField) click(_, y int, now time.Time) bool {
	if f.searching {
		y--
	}
	row, ok := f.list.at(y)
	if !ok {
		return false
	}
	f.list.move(row)
	if f.step.multiple() {
		f.toggle(f.option())
		return false
	}
	bindings := mouse.Options{Left: mouse.Focus, LeftDouble: mouse.Submit}
	action, _ := f.clicks.Resolve(bindings, tea.MouseLeft, f.option(), now)
	return action == mouse.Submit
}

func (f *chooseField) resize(width, height int) {
	f.width, f.height = width, height
	if f.searching {
		height--
	}
	f.list.resize(height)
}

func (f *chooseField) view() string {
	lines := f.list.view(f.look, f.width, func(row int) (string, bool) {
		i := f.matches[row]
		text := oneLine(f.step.Options[i])
		switch {
		case !f.step.multiple():
		case f.selected[i]:
			text = "✓ " + text
		default:
			text = "• " + text
		}
		return text, f.selected[i]
	})
	if len(f.matches) == 0 {
		lines = []string{f.look.subdued.Render(ansi.Truncate("no matches", f.width, "…"))}
	}
	if f.searching {
		query := f.look.promptStyle.Render("/") + f.query + f.look.selected.Reverse(true).Render(" ")
		if over := ansi.StringWidth(query) - f.width; over > 0 {
			query = ansi.TruncateLeft(query, over, "")
		}
		lines = append([]string{query}, lines...)
	}
	return strings.Join(lines, "\n")
}

func (f *chooseField) answer() any {
	if !f.step.multiple() {
		if len(f.matches) == 0 {
			return ""
		}
		return f.step.Options[f.option()]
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
	bindings := []key.Binding{submitKey}
	if f.step.multiple() {
		if f.searching {
			bindings = append(bindings, searchToggleKey)
		} else {
			bindings = append(bindings, toggleKey)
		}
	}
	bindings = append(bindings, moveKey)
	if !f.searching && len(f.step.Options) > maxRows {
		bindings = append(bindings, searchKey)
	}
	return bindings
}
