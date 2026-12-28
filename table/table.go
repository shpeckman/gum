// Package table provides a shell script interface for the table bubble.
// https://github.com/charmbracelet/bubbles/tree/master/table
//
// It is useful to render tabular (CSV) data in a terminal and allows
// the user to select a row from the table.
//
// Let's render a table of gum flavors:
//
// $ gum table <<< "Flavor,Price\nStrawberry,$0.50\nBanana,$0.99\nCherry,$0.75"
//
//	Flavor      Price
//	Strawberry  $0.50
//	Banana      $0.99
//	Cherry      $0.75
package table

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/table"
	tea "charm.land/bubbletea/v2"
	"charm.land/gum/v2/mouse"
	"charm.land/lipgloss/v2"
)

type keymap struct {
	Navigate,
	Select,
	Quit,
	Abort key.Binding
}

// FullHelp implements help.KeyMap.
func (k keymap) FullHelp() [][]key.Binding { return nil }

// ShortHelp implements help.KeyMap.
func (k keymap) ShortHelp() []key.Binding {
	return []key.Binding{
		k.Navigate,
		k.Select,
		k.Quit,
	}
}

func defaultKeymap() keymap {
	return keymap{
		Navigate: key.NewBinding(
			key.WithKeys("up", "down"),
			key.WithHelp("↓↑", "navigate"),
		),
		Select: key.NewBinding(
			key.WithKeys("enter"),
			key.WithHelp("enter", "select"),
		),
		Quit: key.NewBinding(
			key.WithKeys("esc", "ctrl+q", "q"),
			key.WithHelp("esc", "quit"),
		),
		Abort: key.NewBinding(
			key.WithKeys("ctrl+c"),
			key.WithHelp("ctrl+c", "abort"),
		),
	}
}

type model struct {
	table     table.Model
	selected  table.Row
	quitting  bool
	showHelp  bool
	hideCount bool
	help      help.Model
	keymap    keymap
	padding   []int

	mouse         bool
	mouseBindings mouse.Options
	clicks        mouse.Clicks
	clicked       int // row of the last click
	styles        table.Styles
	maxHeight     int // rows to show when the screen has room for them
}

func (m model) Init() tea.Cmd { return nil }

func (m model) countView() string {
	if m.hideCount {
		return ""
	}

	padding := strconv.Itoa(numLen(len(m.table.Rows())))
	return m.help.Styles.FullDesc.Render(fmt.Sprintf(
		"%"+padding+"d/%d%s",
		m.table.Cursor()+1,
		len(m.table.Rows()),
		m.help.ShortSeparator,
	))
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		if m.mouse {
			m.fit(msg.Height)
		}
	case tea.MouseWheelMsg:
		m.move(mouse.WheelDelta(msg))
		return m, nil
	case tea.MouseClickMsg:
		return m.click(tea.Mouse(msg), time.Now())
	case tea.KeyPressMsg:
		km := m.keymap
		switch {
		case key.Matches(msg, km.Select):
			m.selected = m.table.SelectedRow()
			m.quitting = true
			return m, tea.Quit
		case key.Matches(msg, km.Quit):
			m.quitting = true
			return m, tea.Quit
		case key.Matches(msg, km.Abort):
			m.quitting = true
			return m, tea.Interrupt
		}
	}

	m.table, cmd = m.table.Update(msg)
	return m, cmd
}

// actionKeys are the keys performing the actions that clicks are bound to.
var actionKeys = map[string]tea.KeyPressMsg{
	mouse.Submit: {Code: tea.KeyEnter},
	mouse.Quit:   {Code: tea.KeyEscape},
}

// click performs the action bound to a click on the row under the pointer.
func (m model) click(at tea.Mouse, now time.Time) (tea.Model, tea.Cmd) {
	y := at.Y - m.padding[0]
	i, ok := m.rowAt(y)
	if !ok {
		m.clicks.Reset()
		return m, nil
	}
	action, isDouble := m.clicks.Resolve(m.mouseBindings, at.Button, y, now)
	if isDouble {
		// The table may have scrolled a little since the first click.
		i = m.clicked
	}
	m.clicked = i
	if action == mouse.None {
		return m, nil
	}

	m.move(i - m.table.Cursor())
	if press, ok := actionKeys[action]; ok {
		return m.Update(press)
	}
	return m, nil
}

// rowAt returns the index of the row on the given line of the table, and
// whether there is one.
//
// The table does not tell which rows it shows, so this marks the selected one
// and looks for it in what the table renders.
func (m model) rowAt(y int) (int, bool) {
	const marker = "\ue000"
	styles := m.styles
	styles.Selected = lipgloss.NewStyle().Transform(func(s string) string { return marker + s })
	m.table.SetStyles(styles)

	lines := strings.Split(m.table.View(), "\n")
	first := len(lines) - m.table.Height()
	if y < first || y >= len(lines) {
		return 0, false
	}
	for line := first; line < len(lines); line++ {
		if strings.Contains(lines[line], marker) {
			i := m.table.Cursor() + y - line
			return i, i >= 0 && i < len(m.table.Rows())
		}
	}
	return 0, false
}

// move moves the cursor down by a number of rows, or up if it is negative. The
// table only scrolls smoothly when moving by one row at a time.
func (m *model) move(delta int) {
	for ; delta > 0; delta-- {
		m.table.MoveDown(1)
	}
	for ; delta < 0; delta++ {
		m.table.MoveUp(1)
	}
}

// fit limits the height of the table to what the screen has room for.
func (m *model) fit(screen int) {
	headerHeight := lipgloss.Height(m.table.View()) - m.table.Height()
	available := screen - m.padding[0] - m.padding[2]
	if m.showHelp {
		available--
	}
	m.table.SetHeight(max(min(m.maxHeight+headerHeight, available), headerHeight+1))
}

func (m model) View() tea.View {
	if m.quitting {
		return mouse.Closed(m.mouse)
	}
	s := m.table.View()
	if m.showHelp {
		s += "\n" + m.countView() + m.help.View(m.keymap)
	}
	v := tea.NewView(lipgloss.NewStyle().
		Padding(m.padding...).
		Render(s))
	if m.mouse {
		mouse.Enable(&v)
	}
	return v
}

func numLen(i int) int {
	if i == 0 {
		return 1
	}
	count := 0
	for i != 0 {
		i /= 10
		count++
	}
	return count
}
