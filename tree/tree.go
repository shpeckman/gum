// Package tree provides an interface to pick an item from a tree whose items
// can be expanded and collapsed. The lines of the tree can be provided as
// (new-line separated) stdin or a list of arguments.
//
// Lines are nested by their indentation, or by a delimiter if one is given.
//
// Let's pick from a tree of gum flavors:
//
// $ gum tree "Fruit" "  Strawberry" "  Banana" "Mint" "  Spearmint"
//
// Let's pick from the files of a repository:
//
// $ git ls-files | gum tree --delimiter /
package tree

import (
	"slices"
	"strings"

	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/charmbracelet/x/exp/ordered"
)

// fallbackHeight is the number of rows to show when fitting the terminal
// before its size is known.
const fallbackHeight = 10

func defaultKeymap() keymap {
	return keymap{
		Down: key.NewBinding(
			key.WithKeys("down", "j", "ctrl+j", "ctrl+n"),
		),
		Up: key.NewBinding(
			key.WithKeys("up", "k", "ctrl+k", "ctrl+p"),
		),
		PageDown: key.NewBinding(
			key.WithKeys("pgdown", "ctrl+f"),
		),
		PageUp: key.NewBinding(
			key.WithKeys("pgup", "ctrl+b"),
		),
		Home: key.NewBinding(
			key.WithKeys("g", "home"),
		),
		End: key.NewBinding(
			key.WithKeys("G", "end"),
		),
		Expand: key.NewBinding(
			key.WithKeys("right", "l"),
			key.WithHelp("→", "expand"),
		),
		Collapse: key.NewBinding(
			key.WithKeys("left", "h"),
			key.WithHelp("←", "collapse"),
		),
		Toggle: key.NewBinding(
			key.WithKeys("space", "tab", "x"),
			key.WithHelp("space", "toggle"),
		),
		ToggleAll: key.NewBinding(
			key.WithKeys("a", "A", "ctrl+a"),
			key.WithHelp("a", "toggle all"),
		),
		Abort: key.NewBinding(
			key.WithKeys("ctrl+c"),
			key.WithHelp("ctrl+c", "abort"),
		),
		Quit: key.NewBinding(
			key.WithKeys("esc"),
			key.WithHelp("esc", "quit"),
		),
		Submit: key.NewBinding(
			key.WithKeys("enter", "ctrl+q"),
			key.WithHelp("enter", "submit"),
		),
	}
}

type keymap struct {
	Down,
	Up,
	PageDown,
	PageUp,
	Home,
	End,
	Expand,
	Collapse,
	Toggle,
	ToggleAll,
	Abort,
	Quit,
	Submit key.Binding
}

// FullHelp implements help.KeyMap.
func (k keymap) FullHelp() [][]key.Binding { return nil }

// ShortHelp implements help.KeyMap.
func (k keymap) ShortHelp() []key.Binding {
	return []key.Binding{
		key.NewBinding(
			key.WithKeys("up", "down"),
			key.WithHelp("↓↑", "navigate"),
		),
		k.Collapse,
		k.Expand,
		k.Submit,
		k.ToggleAll,
	}
}

type model struct {
	nodes     []node
	visible   []int // indexes of the nodes not hidden by a collapsed ancestor, ascending
	index     int   // cursor position in visible
	offset    int   // first row on screen, as a position in visible
	maxHeight int
	width     int // terminal size, 0 until known
	height    int
	indent    int
	padding   []int
	quitting  bool
	submitted bool

	cursor          string
	expandedPrefix  string
	collapsedPrefix string
	leafPrefix      string
	header          string
	showHelp        bool
	help            help.Model
	keymap          keymap

	// styles
	cursorStyle lipgloss.Style
	headerStyle lipgloss.Style
	prefixStyle lipgloss.Style
	itemStyle   lipgloss.Style
}

func (m model) Init() tea.Cmd { return nil }

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.help.SetWidth(m.contentWidth())
		m.moveTo(m.index)

	case tea.KeyPressMsg:
		km := m.keymap
		switch {
		case key.Matches(msg, km.Down):
			m.moveTo((m.index + 1) % len(m.visible))
		case key.Matches(msg, km.Up):
			m.moveTo((m.index - 1 + len(m.visible)) % len(m.visible))
		case key.Matches(msg, km.PageDown):
			m.moveTo(m.index + m.rows())
		case key.Matches(msg, km.PageUp):
			m.moveTo(m.index - m.rows())
		case key.Matches(msg, km.Home):
			m.moveTo(0)
		case key.Matches(msg, km.End):
			m.moveTo(len(m.visible) - 1)
		case key.Matches(msg, km.Expand):
			m.expand()
		case key.Matches(msg, km.Collapse):
			m.collapse()
		case key.Matches(msg, km.Toggle):
			m.setExpanded(m.current(), !m.nodes[m.current()].expanded)
		case key.Matches(msg, km.ToggleAll):
			current := m.current()
			m.setAllExpanded(m.anyCollapsed())
			m.refresh(current)
		case key.Matches(msg, km.Quit):
			m.quitting = true
			return m, tea.Quit
		case key.Matches(msg, km.Abort):
			m.quitting = true
			return m, tea.Interrupt
		case key.Matches(msg, km.Submit):
			m.quitting = true
			m.submitted = true
			return m, tea.Quit
		}
	}
	return m, nil
}

// current returns the index of the node under the cursor.
func (m model) current() int { return m.visible[m.index] }

func (m model) hasChildren(i int) bool { return m.nodes[i].end > i+1 }

func (m model) anyCollapsed() bool {
	for i, n := range m.nodes {
		if m.hasChildren(i) && !n.expanded {
			return true
		}
	}
	return false
}

// expand expands the current node, or moves to its first child if it is
// already expanded.
func (m *model) expand() {
	i := m.current()
	switch {
	case !m.hasChildren(i):
	case m.nodes[i].expanded:
		m.moveTo(m.index + 1)
	default:
		m.setExpanded(i, true)
	}
}

// collapse collapses the current node, or moves to its parent if there is
// nothing to collapse.
func (m *model) collapse() {
	i := m.current()
	switch {
	case m.nodes[i].expanded:
		m.setExpanded(i, false)
	case m.nodes[i].parent != noParent:
		m.refresh(m.nodes[i].parent)
	}
}

func (m *model) setExpanded(i int, expanded bool) {
	if !m.hasChildren(i) {
		return
	}
	m.nodes[i].expanded = expanded
	m.refresh(i)
}

func (m *model) setAllExpanded(expanded bool) {
	for i := range m.nodes {
		m.nodes[i].expanded = expanded && m.hasChildren(i)
	}
}

// refresh recomputes the visible nodes and puts the cursor on the given node,
// or on its nearest visible ancestor.
func (m *model) refresh(target int) {
	m.visible = m.visible[:0:0]
	for i := 0; i < len(m.nodes); {
		m.visible = append(m.visible, i)
		if m.nodes[i].expanded {
			i++
		} else {
			i = m.nodes[i].end
		}
	}

	// In preorder, the last visible node before a hidden one is the collapsed
	// ancestor hiding it.
	index, found := slices.BinarySearch(m.visible, target)
	if !found {
		index--
	}
	m.moveTo(index)
}

// moveTo puts the cursor on the given row and scrolls it into view.
func (m *model) moveTo(index int) {
	rows := m.rows()
	m.index = ordered.Clamp(index, 0, len(m.visible)-1)
	m.offset = ordered.Clamp(m.offset, m.index-rows+1, m.index)
	m.offset = ordered.Clamp(m.offset, 0, max(len(m.visible)-rows, 0))
}

// rows returns the maximum number of nodes on screen.
func (m model) rows() int {
	rows := m.maxHeight
	if m.height > 0 {
		available := m.height - m.padding[0] - m.padding[2]
		if m.header != "" {
			available -= lipgloss.Height(m.headerStyle.Render(m.header))
		}
		if m.showHelp {
			available -= 1 + lipgloss.Height(m.help.View(m.keymap))
		}
		if rows <= 0 || rows > available {
			rows = available
		}
	} else if rows <= 0 {
		rows = fallbackHeight
	}
	return max(rows, 1)
}

// contentWidth returns the width inside the padding, 0 if unknown.
func (m model) contentWidth() int {
	if m.width == 0 {
		return 0
	}
	return max(m.width-m.padding[1]-m.padding[3], 1)
}

func (m model) View() tea.View {
	if m.quitting {
		return tea.NewView("")
	}

	var parts []string
	if m.header != "" {
		parts = append(parts, m.headerStyle.Render(m.header))
	}
	end := min(m.offset+m.rows(), len(m.visible))
	for row := m.offset; row < end; row++ {
		parts = append(parts, m.rowView(row))
	}
	if m.showHelp {
		parts = append(parts, "", m.help.View(m.keymap))
	}

	return tea.NewView(lipgloss.NewStyle().
		Padding(m.padding...).
		Render(lipgloss.JoinVertical(lipgloss.Left, parts...)))
}

func (m model) rowView(row int) string {
	i := m.visible[row]
	n := m.nodes[i]

	prefix := m.leafPrefix
	if m.hasChildren(i) {
		prefix = m.collapsedPrefix
		if n.expanded {
			prefix = m.expandedPrefix
		}
	}

	cursor := strings.Repeat(" ", lipgloss.Width(m.cursor))
	prefixStyle, itemStyle := m.prefixStyle, m.itemStyle
	if row == m.index {
		cursor = m.cursorStyle.Render(m.cursor)
		prefixStyle, itemStyle = m.cursorStyle, m.cursorStyle
	}

	line := cursor +
		strings.Repeat(" ", n.depth*m.indent) +
		prefixStyle.Render(prefix) +
		itemStyle.Render(n.label)
	if width := m.contentWidth(); width > 0 {
		line = ansi.Truncate(line, width, "…")
	}
	return line
}
