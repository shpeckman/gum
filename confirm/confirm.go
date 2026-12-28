// Package confirm provides an interface to ask a user to confirm an action.
// The user is provided with an interface to choose an affirmative or negative
// answer, which is then reflected in the exit code for use in scripting.
//
// If the user selects the affirmative answer, the program exits with 0. If the
// user selects the negative answer, the program exits with 1.
//
// I.e. confirm if the user wants to delete a file
//
// $ gum confirm "Are you sure?" && rm file.txt
package confirm

import (
	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/key"

	tea "charm.land/bubbletea/v2"
	"charm.land/gum/v2/mouse"
	"charm.land/lipgloss/v2"
)

func defaultKeymap(affirmative, negative string) keymap {
	return keymap{
		Abort: key.NewBinding(
			key.WithKeys("ctrl+c"),
			key.WithHelp("ctrl+c", "cancel"),
		),
		Quit: key.NewBinding(
			key.WithKeys("esc"),
			key.WithHelp("esc", "quit"),
		),
		Negative: key.NewBinding(
			key.WithKeys("n", "N", "q"),
			key.WithHelp("n", negative),
		),
		Affirmative: key.NewBinding(
			key.WithKeys("y", "Y"),
			key.WithHelp("y", affirmative),
		),
		Toggle: key.NewBinding(
			key.WithKeys(
				"left",
				"h",
				"ctrl+n",
				"shift+tab",
				"right",
				"l",
				"ctrl+p",
				"tab",
			),
			key.WithHelp("←→", "toggle"),
		),
		Submit: key.NewBinding(
			key.WithKeys("enter"),
			key.WithHelp("enter", "submit"),
		),
	}
}

type keymap struct {
	Abort       key.Binding
	Quit        key.Binding
	Negative    key.Binding
	Affirmative key.Binding
	Toggle      key.Binding
	Submit      key.Binding
}

// FullHelp implements help.KeyMap.
func (k keymap) FullHelp() [][]key.Binding { return nil }

// ShortHelp implements help.KeyMap.
func (k keymap) ShortHelp() []key.Binding {
	return []key.Binding{k.Toggle, k.Submit, k.Affirmative, k.Negative}
}

type model struct {
	prompt      string
	affirmative string
	negative    string
	quitting    bool
	showHelp    bool
	help        help.Model
	keys        keymap

	showOutput   bool
	confirmation bool

	defaultSelection bool

	// styles
	promptStyle     lipgloss.Style
	selectedStyle   lipgloss.Style
	unselectedStyle lipgloss.Style
	padding         []int

	mouse bool
}

func (m model) Init() tea.Cmd { return nil }

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		return m, nil
	case tea.MouseClickMsg:
		confirmation, ok := m.buttonAt(msg.X, msg.Y)
		if ok && msg.Button == tea.MouseLeft {
			m.confirmation = confirmation
			m.quitting = true
			return m, tea.Quit
		}
	case tea.KeyPressMsg:
		switch {
		case key.Matches(msg, m.keys.Abort):
			m.confirmation = false
			return m, tea.Interrupt
		case key.Matches(msg, m.keys.Quit):
			m.confirmation = false
			m.quitting = true
			return m, tea.Quit
		case key.Matches(msg, m.keys.Negative):
			m.confirmation = false
			m.quitting = true
			return m, tea.Quit
		case key.Matches(msg, m.keys.Toggle):
			if m.negative == "" {
				break
			}
			m.confirmation = !m.confirmation
		case key.Matches(msg, m.keys.Submit):
			m.quitting = true
			return m, tea.Quit
		case key.Matches(msg, m.keys.Affirmative):
			m.quitting = true
			m.confirmation = true
			return m, tea.Quit
		}
	}
	return m, nil
}

// buttonStyles returns the styles of the affirmative and negative buttons.
func (m model) buttonStyles() (aff, neg lipgloss.Style) {
	if m.confirmation {
		return m.selectedStyle, m.unselectedStyle
	}
	return m.unselectedStyle, m.selectedStyle
}

func (m model) promptView() string { return m.promptStyle.Render(m.prompt) + "\n" }

// buttonAt returns the answer of the button at a position on the screen, and
// whether there is one. The margins around a button are not part of it.
func (m model) buttonAt(x, y int) (confirmation, ok bool) {
	x -= m.padding[3]
	y -= m.padding[0] + lipgloss.Height(m.promptView())

	affStyle, negStyle := m.buttonStyles()
	aff := affStyle.Render(m.affirmative)
	if inside(affStyle, aff, x, y) {
		return true, true
	}
	if m.negative == "" {
		return false, false
	}
	return false, inside(negStyle, negStyle.Render(m.negative), x-lipgloss.Width(aff), y)
}

// inside returns whether a position in a rendered block is within its margins.
func inside(s lipgloss.Style, block string, x, y int) bool {
	top, right, bottom, left := s.GetMargin()
	return x >= left && x < lipgloss.Width(block)-right &&
		y >= top && y < lipgloss.Height(block)-bottom
}

func (m model) View() tea.View {
	if m.quitting {
		return mouse.Closed(m.mouse)
	}

	affStyle, negStyle := m.buttonStyles()
	aff, neg := affStyle.Render(m.affirmative), negStyle.Render(m.negative)

	// If the option is intentionally empty, do not show it.
	if m.negative == "" {
		neg = ""
	}

	parts := []string{
		m.promptView(),
		lipgloss.JoinHorizontal(lipgloss.Left, aff, neg),
	}

	if m.showHelp {
		parts = append(parts, "", m.help.View(m.keys))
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
