package chat

import (
	"strings"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

var (
	upKey   = key.NewBinding(key.WithKeys("up", "k", "ctrl+p"))
	downKey = key.NewBinding(key.WithKeys("down", "j", "ctrl+n"))
	homeKey = key.NewBinding(key.WithKeys("home", "g"))
	endKey  = key.NewBinding(key.WithKeys("end", "G"))
	moveKey = key.NewBinding(key.WithKeys("up", "down"), key.WithHelp("↓↑", "navigate"))
)

// maxRows is the largest number of rows of a list to show at once.
const maxRows = 10

// list is a cursor on rows of which only some may fit.
type list struct {
	count  int // of all rows
	index  int // row with the cursor
	offset int // first row shown
	height int // most rows to show
}

// move puts the cursor on a row, as close to the given one as possible.
func (l *list) move(index int) {
	l.index = max(min(index, l.count-1), 0)
	l.offset = min(max(l.offset, l.index-l.height+1), l.index)
	l.offset = max(min(l.offset, l.count-l.height), 0)
}

// resize sets the most rows to show.
func (l *list) resize(height int) {
	l.height = max(min(height, maxRows), 1)
	l.move(l.index)
}

// press moves the cursor if that is what the key does.
func (l *list) press(msg tea.KeyPressMsg) {
	if l.count == 0 {
		return
	}
	switch {
	case key.Matches(msg, upKey):
		l.move((l.index - 1 + l.count) % l.count)
	case key.Matches(msg, downKey):
		l.move((l.index + 1) % l.count)
	case key.Matches(msg, homeKey):
		l.move(0)
	case key.Matches(msg, endKey):
		l.move(l.count - 1)
	}
}

// at returns the row at a line of the view, and whether there is one.
func (l *list) at(y int) (row int, ok bool) {
	row = l.offset + y
	return row, y >= 0 && y < l.height && row < l.count
}

// view returns the visible rows. The function returns the text of a row, and
// whether it is selected.
func (l *list) view(look fieldStyle, width int, row func(i int) (text string, selected bool)) []string {
	lines := make([]string, 0, l.height)
	for i := l.offset; i < min(l.offset+l.height, l.count); i++ {
		prefix := strings.Repeat(" ", lipgloss.Width(look.prompt))
		if i == l.index {
			prefix = look.prompt
		}
		text, selected := row(i)
		line := ansi.Truncate(prefix+text, width, "…")
		if selected || i == l.index {
			line = look.selected.Render(line)
		}
		lines = append(lines, line)
	}
	return lines
}
