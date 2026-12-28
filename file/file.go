// Package file provides an interface to pick a file from a folder (tree).
// The user is provided a file manager-like interface to navigate, to
// select a file.
//
// Let's pick a file from the current directory:
//
// $ gum file
// $ gum file .
//
// Let's pick a file from the home directory:
//
// $ gum file $HOME
package file

import (
	"strings"
	"time"

	"charm.land/bubbles/v2/filepicker"
	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"charm.land/gum/v2/mouse"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

type keymap filepicker.KeyMap

var keyQuit = key.NewBinding(
	key.WithKeys("esc", "q"),
	key.WithHelp("esc", "close"),
)

var keyAbort = key.NewBinding(
	key.WithKeys("ctrl+c"),
	key.WithHelp("ctrl+c", "abort"),
)

func defaultKeymap() keymap {
	km := filepicker.DefaultKeyMap()
	return keymap(km)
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
		keyQuit,
		k.Select,
	}
}

type model struct {
	header       string
	headerStyle  lipgloss.Style
	filepicker   filepicker.Model
	selectedPath string
	quitting     bool
	showHelp     bool
	padding      []int
	help         help.Model
	keymap       keymap

	mouse         bool
	mouseBindings mouse.Options
	clicks        mouse.Clicks
}

func (m model) Init() tea.Cmd { return m.filepicker.Init() }

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		height := msg.Height - m.padding[0] - m.padding[2]
		if m.showHelp {
			height -= lipgloss.Height(m.helpView())
		}
		if m.mouse {
			// Unlike the inline view, the full screen has no room to spare for
			// the header and the blank row below the files.
			height = max(height-m.headerHeight()-1, 1)
		}
		m.filepicker.SetHeight(height)
	case tea.MouseWheelMsg:
		m.move(mouse.WheelDelta(msg))
		return m, nil
	case tea.MouseClickMsg:
		return m.click(tea.Mouse(msg), time.Now())
	case tea.KeyPressMsg:
		switch {
		case key.Matches(msg, keyAbort):
			m.quitting = true
			return m, tea.Interrupt
		case key.Matches(msg, keyQuit):
			m.quitting = true
			return m, tea.Quit
		}
	}
	var cmd tea.Cmd
	m.filepicker, cmd = m.filepicker.Update(msg)
	if didSelect, path := m.filepicker.DidSelectFile(msg); didSelect {
		m.selectedPath = path
		m.quitting = true
		return m, tea.Quit
	}
	return m, cmd
}

// Actions of clicks that only this command has.
const (
	actionOpen = "open"
	actionBack = "back"
)

// actionKeys are the keys performing the actions that clicks are bound to.
var actionKeys = map[string]tea.KeyPressMsg{
	actionOpen:   {Code: tea.KeyRight},
	actionBack:   {Code: tea.KeyLeft},
	mouse.Submit: {Code: tea.KeyEnter},
	mouse.Quit:   {Code: tea.KeyEscape},
}

// click performs the action bound to a click on the file under the pointer.
// Going back and quitting work anywhere.
func (m model) click(at tea.Mouse, now time.Time) (tea.Model, tea.Cmd) {
	row := at.Y - m.padding[0] - m.headerHeight()
	delta, ok := m.distance(row)
	if !ok {
		row = -1
	}

	action, _ := m.clicks.Resolve(m.mouseBindings, at.Button, row, now)
	if action == mouse.None || (!ok && action != actionBack && action != mouse.Quit) {
		return m, nil
	}

	m.move(delta)
	if press, ok := actionKeys[action]; ok {
		return m.Update(press)
	}
	return m, nil
}

// distance returns how many files the given row of the picker is below the
// cursor, and whether there is a file on it.
//
// The picker does not tell which files it shows, so this looks for the cursor
// in what it renders.
func (m model) distance(row int) (int, bool) {
	const marker = "\ue000"
	m.filepicker.Cursor = marker
	lines := strings.Split(ansi.Strip(m.filepicker.View()), "\n")
	if row < 0 || row >= len(lines) || strings.TrimSpace(lines[row]) == "" {
		return 0, false
	}
	for i, line := range lines {
		if strings.HasPrefix(strings.TrimSpace(line), marker) {
			return row - i, true
		}
	}
	return 0, false
}

// move moves the cursor down by a number of files, or up if it is negative.
func (m *model) move(delta int) {
	press := tea.KeyPressMsg{Code: tea.KeyDown}
	if delta < 0 {
		press.Code = tea.KeyUp
		delta = -delta
	}
	for range delta {
		m.filepicker, _ = m.filepicker.Update(press)
	}
}

func (m model) headerHeight() int {
	if m.header == "" {
		return 0
	}
	return lipgloss.Height(m.headerStyle.Render(m.header))
}

func (m model) View() tea.View {
	if m.quitting {
		return mouse.Closed(m.mouse)
	}
	var parts []string
	if m.header != "" {
		parts = append(parts, m.headerStyle.Render(m.header))
	}
	parts = append(parts, m.filepicker.View())
	if m.showHelp {
		parts = append(parts, m.helpView())
	}
	v := tea.NewView(lipgloss.NewStyle().
		Padding(m.padding...).
		Render(lipgloss.JoinVertical(
			lipgloss.Left,
			parts...,
		)))
	if m.mouse {
		mouse.Enable(&v)
	}
	return v
}

func (m model) helpView() string {
	return m.help.View(m.keymap)
}
