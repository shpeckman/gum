package graph

import (
	"strings"
	"time"

	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"charm.land/gum/v2/mouse"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/charmbracelet/x/exp/ordered"
)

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
		Range: key.NewBinding(
			key.WithKeys("v"),
			key.WithHelp("v", "range"),
		),
		Abort: key.NewBinding(
			key.WithKeys("ctrl+c"),
			key.WithHelp("ctrl+c", "abort"),
		),
		Quit: key.NewBinding(
			key.WithKeys("esc", "q"),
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
	Range,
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
		k.Range,
		k.Submit,
		k.Quit,
	}
}

type model struct {
	commits []commit
	rows    []row
	index   int // commit index
	anchor  int // first selected commit, -1 for no range
	offset  int // first graph row on screen

	maxHeight int
	width     int
	height    int
	padding   []int
	quitting  bool
	submitted bool

	cursor   string
	header   string
	showHelp bool
	help     help.Model
	keymap   keymap

	mouse         bool
	mouseBindings mouse.Options
	clicks        mouse.Clicks

	cursorStyle  lipgloss.Style
	headerStyle  lipgloss.Style
	messageStyle lipgloss.Style
	fieldStyles  []lipgloss.Style
}

func (m model) Init() tea.Cmd { return nil }

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.help.SetWidth(m.contentWidth())
		m.moveTo(m.index)

	case tea.MouseWheelMsg:
		m.scroll(mouse.WheelDelta(msg))

	case tea.MouseClickMsg:
		return m, m.click(tea.Mouse(msg), time.Now())

	case tea.KeyPressMsg:
		km := m.keymap
		switch {
		case key.Matches(msg, km.Down):
			m.moveTo(m.index + 1)
		case key.Matches(msg, km.Up):
			m.moveTo(m.index - 1)
		case key.Matches(msg, km.PageDown):
			m.moveTo(m.index + m.pageRows())
		case key.Matches(msg, km.PageUp):
			m.moveTo(m.index - m.pageRows())
		case key.Matches(msg, km.Home):
			m.moveTo(0)
		case key.Matches(msg, km.End):
			m.moveTo(len(m.commits) - 1)
		case key.Matches(msg, km.Range):
			if m.anchor == m.index {
				m.anchor = -1
			} else {
				m.anchor = m.index
			}
		case key.Matches(msg, km.Quit):
			return m, m.act(mouse.Quit)
		case key.Matches(msg, km.Abort):
			m.quitting = true
			return m, tea.Interrupt
		case key.Matches(msg, km.Submit):
			return m, m.act(mouse.Submit)
		}
	}
	return m, nil
}

func (m *model) act(action string) tea.Cmd {
	switch action {
	case mouse.Submit:
		m.submitted = true
		m.quitting = true
		return tea.Quit
	case mouse.Quit:
		m.quitting = true
		return tea.Quit
	}
	return nil
}

func (m *model) click(at tea.Mouse, now time.Time) tea.Cmd {
	row := m.offset + at.Y - m.padding[0] - m.headerHeight()
	if row < m.offset || row >= m.lastRow() || m.rows[row].commit < 0 {
		m.clicks.Reset()
		return nil
	}

	index := m.rows[row].commit
	action, _ := m.clicks.Resolve(m.mouseBindings, at.Button, index, now)
	m.moveTo(index)
	return m.act(action)
}

// scroll moves the window and keeps the selected commit in view.
func (m *model) scroll(delta int) {
	m.offset = ordered.Clamp(m.offset+delta, 0, max(len(m.rows)-m.visibleRows(), 0))
	selected := m.selectedRow()
	if selected < m.offset {
		m.moveTo(m.commitAtOrAfter(m.offset))
	} else if selected >= m.offset+m.visibleRows() {
		m.moveTo(m.commitBefore(m.offset + m.visibleRows()))
	}
}

func (m *model) moveTo(index int) {
	m.index = ordered.Clamp(index, 0, len(m.commits)-1)
	row := m.selectedRow()
	rows := m.visibleRows()
	m.offset = ordered.Clamp(m.offset, row-rows+1, row)
	m.offset = ordered.Clamp(m.offset, 0, max(len(m.rows)-rows, 0))
}

func (m model) selectedRow() int {
	for i, row := range m.rows {
		if row.commit == m.index {
			return i
		}
	}
	return 0
}

func (m model) commitAtOrAfter(row int) int {
	for ; row < len(m.rows); row++ {
		if m.rows[row].commit >= 0 {
			return m.rows[row].commit
		}
	}
	return len(m.commits) - 1
}

func (m model) commitBefore(row int) int {
	for row = min(row, len(m.rows)) - 1; row >= 0; row-- {
		if m.rows[row].commit >= 0 {
			return m.rows[row].commit
		}
	}
	return 0
}

// pageRows returns the number of commits spanned by a page movement. A page
// must move even when many connector rows are visible.
func (m model) pageRows() int {
	rows := max(m.visibleRows(), 1)
	start := m.commitAtOrAfter(m.offset)
	end := m.commitBefore(m.offset + rows)
	return max(end-start, 1)
}

func (m model) visibleRows() int {
	rows := m.maxHeight
	if m.height > 0 {
		available := m.height - m.padding[0] - m.padding[2]
		available -= m.headerHeight()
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

func (m model) lastRow() int {
	return min(m.offset+m.visibleRows(), len(m.rows))
}

func (m model) headerHeight() int {
	if m.header == "" {
		return 0
	}
	return lipgloss.Height(m.headerStyle.Render(m.header))
}

func (m model) contentWidth() int {
	if m.width == 0 {
		return 0
	}
	return max(m.width-m.padding[1]-m.padding[3], 1)
}

func (m model) View() tea.View {
	if m.quitting {
		return mouse.Closed(m.mouse)
	}

	parts := make([]string, 0, m.visibleRows()+3)
	if m.header != "" {
		parts = append(parts, m.headerStyle.Render(m.header))
	}
	for row := m.offset; row < m.lastRow(); row++ {
		parts = append(parts, m.rowView(row))
	}
	if m.showHelp {
		parts = append(parts, "", m.help.View(m.keymap))
	}

	v := tea.NewView(lipgloss.NewStyle().
		Padding(m.padding...).
		Render(lipgloss.JoinVertical(lipgloss.Left, parts...)))
	if m.mouse {
		mouse.Enable(&v)
	}
	return v
}

func (m model) rowView(index int) string {
	row := m.rows[index]
	cursor := strings.Repeat(" ", lipgloss.Width(m.cursor))
	if row.commit < 0 {
		graph := row.graph
		if row.label == "" {
			graph = strings.TrimRight(graph, " ")
		}
		if row.label != "" {
			style := m.messageStyle
			if row.labelCommit == m.index {
				style = m.cursorStyle
			}
			graph += style.Render(row.label)
		}
		return m.truncate(cursor + graph)
	}
	if row.commit == m.index {
		cursor = m.cursorStyle.Render(m.cursor)
	}

	commit := m.commits[row.commit]
	values := make([]string, 0, len(commit.fields))
	for i, value := range commit.fields {
		if value == "" {
			continue
		}
		if row.commit == m.index || row.commit == m.anchor {
			value = m.cursorStyle.Render(value)
		} else if i < len(m.fieldStyles) {
			value = m.fieldStyles[i].Render(value)
		}
		values = append(values, value)
	}
	line := cursor + row.graph + strings.Join(values, "  ")
	return m.truncate(line)
}

func (m model) truncate(line string) string {
	if width := m.contentWidth(); width > 0 {
		return ansi.Truncate(line, width, "…")
	}
	return line
}
