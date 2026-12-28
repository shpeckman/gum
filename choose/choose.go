// Package choose provides an interface to choose one option from a given list
// of options. The options can be provided as (new-line separated) stdin or a
// list of arguments.
//
// It is different from the filter command as it does not provide a fuzzy
// finding input, so it is best used for smaller lists of options.
//
// Let's pick from a list of gum flavors:
//
// $ gum choose "Strawberry" "Banana" "Cherry"
package choose

import (
	"strings"
	"time"

	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/paginator"
	tea "charm.land/bubbletea/v2"
	"charm.land/gum/v2/mouse"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/exp/ordered"
)

func defaultKeymap() keymap {
	return keymap{
		Down: key.NewBinding(
			key.WithKeys("down", "j", "ctrl+j", "ctrl+n"),
		),
		Up: key.NewBinding(
			key.WithKeys("up", "k", "ctrl+k", "ctrl+p"),
		),
		Right: key.NewBinding(
			key.WithKeys("right", "l", "ctrl+f"),
		),
		Left: key.NewBinding(
			key.WithKeys("left", "h", "ctrl+b"),
		),
		Home: key.NewBinding(
			key.WithKeys("g", "home"),
		),
		End: key.NewBinding(
			key.WithKeys("G", "end"),
		),
		ToggleAll: key.NewBinding(
			key.WithKeys("a", "A", "ctrl+a"),
			key.WithHelp("ctrl+a", "select all"),
			key.WithDisabled(),
		),
		Toggle: key.NewBinding(
			key.WithKeys(" ", "tab", "x", "ctrl+@"),
			key.WithHelp("x", "toggle"),
			key.WithDisabled(),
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
	Right,
	Left,
	Home,
	End,
	ToggleAll,
	Toggle,
	Abort,
	Quit,
	Submit key.Binding
}

// FullHelp implements help.KeyMap.
func (k keymap) FullHelp() [][]key.Binding { return nil }

// ShortHelp implements help.KeyMap.
func (k keymap) ShortHelp() []key.Binding {
	return []key.Binding{
		k.Toggle,
		key.NewBinding(
			key.WithKeys("up", "down", "right", "left"),
			key.WithHelp("←↓↑→", "navigate"),
		),
		k.Submit,
		k.ToggleAll,
	}
}

type model struct {
	height           int
	padding          []int
	cursor           string
	selectedPrefix   string
	unselectedPrefix string
	cursorPrefix     string
	header           string
	items            []item
	quitting         bool
	submitted        bool
	index            int
	limit            int
	numSelected      int
	currentOrder     int
	paginator        paginator.Model
	hasDarkBG        bool
	showHelp         bool
	help             help.Model
	keymap           keymap

	mouse         bool
	mouseBindings mouse.Options
	clicks        mouse.Clicks
	maxHeight     int // height to use when the screen has room for it

	// styles
	cursorStyle       lipgloss.Style
	headerStyle       lipgloss.Style
	itemStyle         lipgloss.Style
	selectedItemStyle lipgloss.Style
}

type item struct {
	text     string
	selected bool
	order    int
}

func (m model) Init() tea.Cmd { return tea.RequestBackgroundColor }

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.BackgroundColorMsg:
		m.hasDarkBG = msg.IsDark()
		return m, nil
	case tea.WindowSizeMsg:
		if m.mouse {
			m.fit(msg.Height)
		}
		return m, nil

	case tea.MouseWheelMsg:
		m.moveTo(m.index + mouse.WheelDelta(msg))
		return m, nil

	case tea.MouseClickMsg:
		return m.click(tea.Mouse(msg), time.Now())

	case tea.KeyPressMsg:
		start, end := m.paginator.GetSliceBounds(len(m.items))
		km := m.keymap
		switch {
		case key.Matches(msg, km.Down):
			m.index++
			if m.index >= len(m.items) {
				m.index = 0
				m.paginator.Page = 0
			}
			if m.index >= end {
				m.paginator.NextPage()
			}
		case key.Matches(msg, km.Up):
			m.index--
			if m.index < 0 {
				m.index = len(m.items) - 1
				m.paginator.Page = m.paginator.TotalPages - 1
			}
			if m.index < start {
				m.paginator.PrevPage()
			}
		case key.Matches(msg, km.Right):
			m.index = ordered.Clamp(m.index+m.height, 0, len(m.items)-1)
			m.paginator.NextPage()
		case key.Matches(msg, km.Left):
			m.index = ordered.Clamp(m.index-m.height, 0, len(m.items)-1)
			m.paginator.PrevPage()
		case key.Matches(msg, km.End):
			m.index = len(m.items) - 1
			m.paginator.Page = m.paginator.TotalPages - 1
		case key.Matches(msg, km.Home):
			m.index = 0
			m.paginator.Page = 0
		case key.Matches(msg, km.ToggleAll):
			if m.limit <= 1 {
				break
			}
			if m.numSelected < len(m.items) && m.numSelected < m.limit {
				m = m.selectAll()
			} else {
				m = m.deselectAll()
			}
		case key.Matches(msg, km.Quit):
			m.quitting = true
			return m, tea.Quit
		case key.Matches(msg, km.Abort):
			m.quitting = true
			return m, tea.Interrupt
		case key.Matches(msg, km.Toggle):
			if m.limit == 1 {
				break // no op
			}

			if m.items[m.index].selected {
				m.items[m.index].selected = false
				m.numSelected--
			} else if m.numSelected < m.limit {
				m.items[m.index].selected = true
				m.items[m.index].order = m.currentOrder
				m.numSelected++
				m.currentOrder++
			}
		case key.Matches(msg, km.Submit):
			m.quitting = true
			if m.limit <= 1 && m.numSelected < 1 {
				m.items[m.index].selected = true
			}
			m.submitted = true
			return m, tea.Quit
		}
	}

	var cmd tea.Cmd
	m.paginator, cmd = m.paginator.Update(msg)
	return m, cmd
}

// actionKeys are the keys performing the actions that clicks are bound to.
var actionKeys = map[string]tea.KeyPressMsg{
	mouse.Toggle:    {Code: 'x', Text: "x"},
	mouse.ToggleAll: {Code: 'a', Text: "a"},
	mouse.Submit:    {Code: tea.KeyEnter},
	mouse.Quit:      {Code: tea.KeyEscape},
}

// click performs the action bound to a click on the item under the pointer.
func (m model) click(at tea.Mouse, now time.Time) (tea.Model, tea.Cmd) {
	i, ok := m.itemAt(at.Y)
	if !ok {
		m.clicks.Reset()
		return m, nil
	}

	var action string
	x := at.X - m.padding[3] - lipgloss.Width(m.cursor)
	if at.Button == tea.MouseLeft && m.limit > 1 && x >= 0 && x < lipgloss.Width(m.prefix(i)) {
		// Quick clicks on the prefix keep toggling instead of being taken for a
		// double click.
		m.clicks.Reset()
		action = mouse.Toggle
	} else {
		action, _ = m.clicks.Resolve(m.mouseBindings, at.Button, i, now)
	}
	if action == mouse.None {
		return m, nil
	}

	m.moveTo(i)
	if press, ok := actionKeys[action]; ok {
		return m.Update(press)
	}
	return m, nil
}

// itemAt returns the index of the item on the given row of the screen, and
// whether there is one. Items can span several rows.
func (m model) itemAt(y int) (int, bool) {
	y -= m.padding[0]
	if m.header != "" {
		y -= lipgloss.Height(m.headerStyle.Render(m.header))
	}
	if y < 0 {
		return 0, false
	}
	start, end := m.paginator.GetSliceBounds(len(m.items))
	for i := start; i < end; i++ {
		y -= lipgloss.Height(m.itemView(i))
		if y < 0 {
			return i, true
		}
	}
	return 0, false
}

// moveTo puts the cursor on the item closest to the given index.
func (m *model) moveTo(index int) {
	m.index = ordered.Clamp(index, 0, len(m.items)-1)
	m.paginator.Page = m.index / m.height
}

// fit limits the height of the list to what the screen has room for.
func (m *model) fit(screen int) {
	const pagination = 2
	available := screen - m.padding[0] - m.padding[2] - pagination
	if m.header != "" {
		available -= lipgloss.Height(m.headerStyle.Render(m.header))
	}
	if m.showHelp {
		available -= 1 + lipgloss.Height(m.help.View(m.keymap))
	}
	m.height = max(min(m.maxHeight, available), 1)
	m.paginator.PerPage = m.height
	m.paginator.SetTotalPages(len(m.items))
	m.moveTo(m.index)
}

func (m model) selectAll() model {
	for i := range m.items {
		if m.numSelected >= m.limit {
			break // do not exceed given limit
		}
		if m.items[i].selected {
			continue
		}
		m.items[i].selected = true
		m.items[i].order = m.currentOrder
		m.numSelected++
		m.currentOrder++
	}
	return m
}

func (m model) deselectAll() model {
	for i := range m.items {
		m.items[i].selected = false
		m.items[i].order = 0
	}
	m.numSelected = 0
	m.currentOrder = 0
	return m
}

// prefix returns the marker shown before the text of an item.
func (m model) prefix(i int) string {
	switch {
	case m.items[i].selected:
		return m.selectedPrefix
	case i == m.index:
		return m.cursorPrefix
	default:
		return m.unselectedPrefix
	}
}

func (m model) itemView(i int) string {
	cursor := strings.Repeat(" ", lipgloss.Width(m.cursor))
	itemStyle := m.itemStyle
	if i == m.index {
		cursor = m.cursorStyle.Render(m.cursor)
		itemStyle = m.cursorStyle
	}
	if m.items[i].selected {
		itemStyle = m.selectedItemStyle
	}
	return cursor + itemStyle.Render(m.prefix(i)+m.items[i].text)
}

func (m model) View() tea.View {
	if m.quitting {
		return mouse.Closed(m.mouse)
	}

	var s strings.Builder

	start, end := m.paginator.GetSliceBounds(len(m.items))
	for i := start; i < end; i++ {
		s.WriteString(m.itemView(i))
		s.WriteRune('\n')
	}

	if m.paginator.TotalPages > 1 {
		lightDark := lipgloss.LightDark(m.hasDarkBG)
		subduedStyle := lipgloss.NewStyle().Foreground(lightDark(lipgloss.Color("#847A85"), lipgloss.Color("#979797")))
		verySubduedStyle := lipgloss.NewStyle().Foreground(lightDark(lipgloss.Color("#DDDADA"), lipgloss.Color("#3C3C3C")))
		m.paginator.ActiveDot = subduedStyle.Render("•")
		m.paginator.InactiveDot = verySubduedStyle.Render("•")
		s.WriteString(strings.Repeat("\n", m.height-m.paginator.ItemsOnPage(len(m.items))+1))
		s.WriteString("  " + m.paginator.View())
	}

	var parts []string

	if m.header != "" {
		parts = append(parts, m.headerStyle.Render(m.header))
	}
	parts = append(parts, s.String())
	if m.showHelp {
		parts = append(parts, "", m.help.View(m.keymap))
	}

	view := lipgloss.JoinVertical(lipgloss.Left, parts...)
	v := tea.NewView(lipgloss.NewStyle().
		Padding(m.padding...).
		Render(view))
	if m.mouse {
		mouse.Enable(&v)
	}
	return v
}
