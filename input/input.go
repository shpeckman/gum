// Package input provides a shell script interface for the text input bubble.
// https://github.com/charmbracelet/bubbles/tree/master/textinput
//
// It can be used to prompt the user for some input. The text the user entered
// will be sent to stdout.
//
// $ gum input --placeholder "What's your favorite gum?" > answer.text
package input

import (
	"strings"
	"unicode/utf8"

	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/gum/v2/mouse"
	"charm.land/lipgloss/v2"
)

type keymap textinput.KeyMap

func defaultKeymap() keymap {
	k := textinput.DefaultKeyMap()
	return keymap(k)
}

// FullHelp implements help.KeyMap.
func (k keymap) FullHelp() [][]key.Binding { return nil }

// ShortHelp implements help.KeyMap.
func (k keymap) ShortHelp() []key.Binding {
	return []key.Binding{
		key.NewBinding(
			key.WithKeys("enter"),
			key.WithHelp("enter", "submit"),
		),
	}
}

type model struct {
	autoWidth   bool
	header      string
	padding     []int
	headerStyle lipgloss.Style
	textinput   textinput.Model
	quitting    bool
	submitted   bool
	showHelp    bool
	help        help.Model
	keymap      keymap
	mouse       bool
}

func (m model) Init() tea.Cmd { return textinput.Blink }

func (m model) View() tea.View {
	if m.quitting {
		return mouse.Closed(m.mouse)
	}
	var parts []string
	if m.header != "" {
		parts = append(parts, m.headerStyle.Render(m.header))
	}

	parts = append(parts, m.textinput.View())
	if m.showHelp {
		parts = append(parts, "", m.help.View(m.keymap))
	}
	v := tea.NewView(lipgloss.NewStyle().
		Padding(m.padding...).
		Render(lipgloss.JoinVertical(
			lipgloss.Top,
			parts...,
		)))
	v.ReportFocus = true
	if m.mouse {
		mouse.Enable(&v)
	}
	return v
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		if m.autoWidth {
			m.textinput.SetWidth(msg.Width - 1 -
				lipgloss.Width(m.textinput.Prompt) -
				m.padding[1] - m.padding[3])
		}
	case tea.MouseClickMsg:
		return m.click(tea.Mouse(msg))
	case tea.KeyPressMsg:
		switch msg.String() {
		case "ctrl+c":
			m.quitting = true
			return m, tea.Interrupt
		case "esc":
			m.quitting = true
			return m, tea.Quit
		case "enter":
			m.quitting = true
			m.submitted = true
			return m, tea.Quit
		}
	}

	var cmd tea.Cmd
	m.textinput, cmd = m.textinput.Update(msg)
	return m, cmd
}

// click moves the cursor to the clicked character.
func (m model) click(at tea.Mouse) (tea.Model, tea.Cmd) {
	y := m.padding[0]
	if m.header != "" {
		y += lipgloss.Height(m.headerStyle.Render(m.header))
	}
	if at.Button != tea.MouseLeft || at.Y != y {
		return m, nil
	}

	prompt := m.textinput.Styles().Focused.Prompt.Render(m.textinput.Prompt)
	x := at.X - m.padding[3] - lipgloss.Width(prompt)
	first := firstVisible(m.textinput)
	text := string([]rune(m.textinput.Value())[first:])
	m.textinput.SetCursor(first + mouse.RuneAt(text, x))
	// Show the cursor right away, even if it was blinking.
	return m, m.textinput.Focus()
}

// firstVisible returns the index of the first rune that is not scrolled out of
// view. The input does not expose it, so this draws a copy in which only the
// cursor is styled, and counts the runes in front of the cursor.
func firstVisible(i textinput.Model) int {
	i.Prompt = ""
	i.Placeholder = ""
	i.EchoMode = textinput.EchoNormal
	i.SetStyles(textinput.Styles{Cursor: textinput.CursorStyle{Color: lipgloss.NoColor{}}})
	i.SetVirtualCursor(true)
	i.Focus()
	before, _, _ := strings.Cut(i.View(), "\x1b")
	return i.Position() - utf8.RuneCountInString(before)
}
