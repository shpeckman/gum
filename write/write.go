// Package write provides a shell script interface for the text area bubble.
// https://github.com/charmbracelet/bubbles/tree/master/textarea
//
// It can be used to ask the user to write some long form of text (multi-line)
// input. The text the user entered will be sent to stdout.
// Text entry is completed with CTRL+D and aborted with CTRL+C or Escape.
//
// $ gum write > output.text
package write

import (
	"io"
	"os"
	"strconv"
	"strings"

	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/textarea"
	tea "charm.land/bubbletea/v2"
	"charm.land/gum/v2/mouse"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/editor"
	"github.com/charmbracelet/x/exp/ordered"
)

type keymap struct {
	textarea.KeyMap
	Submit       key.Binding
	Quit         key.Binding
	Abort        key.Binding
	OpenInEditor key.Binding
}

// FullHelp implements help.KeyMap.
func (k keymap) FullHelp() [][]key.Binding { return nil }

// ShortHelp implements help.KeyMap.
func (k keymap) ShortHelp() []key.Binding {
	return []key.Binding{
		k.InsertNewline,
		k.OpenInEditor,
		k.Submit,
	}
}

func defaultKeymap() keymap {
	km := textarea.DefaultKeyMap()
	km.InsertNewline = key.NewBinding(
		key.WithKeys("ctrl+j"),
		key.WithHelp("ctrl+j", "insert newline"),
	)
	return keymap{
		KeyMap: km,
		Quit: key.NewBinding(
			key.WithKeys("esc"),
			key.WithHelp("esc", "quit"),
		),
		Abort: key.NewBinding(
			key.WithKeys("ctrl+c"),
			key.WithHelp("ctrl+c", "cancel"),
		),
		OpenInEditor: key.NewBinding(
			key.WithKeys("ctrl+e"),
			key.WithHelp("ctrl+e", "open editor"),
		),
		Submit: key.NewBinding(
			key.WithKeys("enter"),
			key.WithHelp("enter", "submit"),
		),
	}
}

type model struct {
	autoWidth   bool
	header      string
	headerStyle lipgloss.Style
	quitting    bool
	submitted   bool
	textarea    textarea.Model
	showHelp    bool
	help        help.Model
	keymap      keymap
	padding     []int
	mouse       bool
	height      int // of the text area, if the screen has room for it
}

func (m model) Init() tea.Cmd { return textarea.Blink }

func (m model) View() tea.View {
	if m.quitting {
		return mouse.Closed(m.mouse)
	}

	var parts []string

	// Display the header above the text area if it is not empty.
	if m.header != "" {
		parts = append(parts, m.headerStyle.Render(m.header))
	}
	parts = append(parts, m.textarea.View())
	if m.showHelp {
		parts = append(parts, "", m.help.View(m.keymap))
	}
	v := tea.NewView(lipgloss.NewStyle().
		Padding(m.padding...).
		Render(lipgloss.JoinVertical(
			lipgloss.Left,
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
			m.textarea.SetWidth(msg.Width - m.padding[1] - m.padding[3])
		}
		if m.mouse {
			m.fit(msg.Height)
		}
	case tea.MouseWheelMsg:
		m.scroll(mouse.WheelDelta(msg))
		return m, nil
	case tea.MouseClickMsg:
		return m.click(tea.Mouse(msg))
	case tea.FocusMsg, tea.BlurMsg:
		var cmd tea.Cmd
		m.textarea, cmd = m.textarea.Update(msg)
		return m, cmd
	case startEditorMsg:
		return m, openEditor(msg.path, msg.lineno)
	case editorFinishedMsg:
		if msg.err != nil {
			m.quitting = true
			return m, tea.Interrupt
		}
		m.textarea.SetValue(msg.content)
	case tea.KeyPressMsg:
		km := m.keymap
		switch {
		case key.Matches(msg, km.Abort):
			m.quitting = true
			return m, tea.Interrupt
		case key.Matches(msg, km.Quit):
			m.quitting = true
			return m, tea.Quit
		case key.Matches(msg, km.Submit):
			m.quitting = true
			m.submitted = true
			return m, tea.Quit
		case key.Matches(msg, km.OpenInEditor):
			return m, createTempFile(m.textarea.Value(), m.textarea.Line()+1)
		}
	}

	var cmd tea.Cmd
	m.textarea, cmd = m.textarea.Update(msg)
	return m, cmd
}

// headerHeight returns the number of rows above the text area.
func (m model) headerHeight() int {
	height := m.padding[0]
	if m.header != "" {
		height += lipgloss.Height(m.headerStyle.Render(m.header))
	}
	return height
}

// fit shrinks the text area if the screen is too low to show all of it.
func (m *model) fit(screen int) {
	room := screen - m.headerHeight() - m.padding[2] -
		m.textarea.Styles().Focused.Base.GetVerticalFrameSize()
	if m.showHelp {
		room -= 1 + lipgloss.Height(m.help.View(m.keymap))
	}
	m.textarea.SetHeight(max(1, min(m.height, room)))
}

// textTop returns the number of rows between the top of the text area and its
// first line of text.
func (m model) textTop() int {
	base := m.textarea.Styles().Focused.Base
	return base.GetMarginTop() + base.GetBorderTopSize() + base.GetPaddingTop()
}

// cursorAt returns the position of the cursor within the text area.
func (m model) cursorAt() (x, y int) {
	// Only a real cursor has a position.
	m.textarea.SetVirtualCursor(false)
	c := m.textarea.Cursor()
	if c == nil {
		return 0, 0
	}
	return c.X, c.Y
}

// row returns the row of the text that the cursor is on. Lines that are wrapped
// have several rows.
func (m model) row() int {
	_, y := m.cursorAt()
	return y - m.textTop() + m.textarea.ScrollYOffset()
}

// moveTo moves the cursor to a row of the text, or the closest one there is.
func (m *model) moveTo(row int) {
	for at := m.row(); at != row; {
		if at < row {
			m.textarea.CursorDown()
		} else {
			m.textarea.CursorUp()
		}
		next := m.row()
		if next == at || (at < row) != (next < row) {
			return
		}
		at = next
	}
}

// scroll scrolls the text down by a number of rows, or up if it is negative. The
// text area always shows its cursor, so the cursor moves along if it has to.
func (m *model) scroll(rows int) {
	row, column := m.row(), m.textarea.Column()
	top, last := m.textarea.ScrollYOffset(), m.textarea.Height()-1
	switch {
	case rows > 0:
		m.moveTo(top + last + rows)
	case rows < 0:
		m.moveTo(max(0, top+rows))
	default:
		return
	}

	top = m.textarea.ScrollYOffset()
	visible := ordered.Clamp(row, top, top+last)
	m.moveTo(visible)
	if visible == row {
		m.textarea.SetCursorColumn(column)
	}
}

// click moves the cursor to the clicked character.
func (m model) click(at tea.Mouse) (tea.Model, tea.Cmd) {
	row := at.Y - m.headerHeight() - m.textTop()
	if at.Button != tea.MouseLeft || row < 0 || row >= m.textarea.Height() {
		return m, nil
	}
	m.moveTo(m.textarea.ScrollYOffset() + row)

	info := m.textarea.LineInfo()
	x, _ := m.cursorAt()
	x = at.X - m.padding[3] - (x - info.CharOffset)
	if m.textarea.ShowLineNumbers && info.RowOffset == 0 {
		// Numbers with more digits than the text area reserves shift the line.
		x -= max(0, digits(m.textarea.Line()+1)-digits(m.textarea.MaxHeight))
	}

	line := []rune(strings.Split(m.textarea.Value(), "\n")[m.textarea.Line()])
	start := min(info.StartColumn, len(line))
	end := min(start+info.Width, len(line))
	// The column after the last one of a row belongs to the next row.
	column := min(mouse.RuneAt(string(line[start:end]), x), max(0, info.Width-1))
	m.textarea.SetCursorColumn(start + column)
	// Show the cursor right away, even if it was blinking.
	return m, m.textarea.Focus()
}

func digits(n int) int { return len(strconv.Itoa(n)) }

type startEditorMsg struct {
	path   string
	lineno int
}

type editorFinishedMsg struct {
	content string
	err     error
}

func createTempFile(content string, lineno int) tea.Cmd {
	return func() tea.Msg {
		f, err := os.CreateTemp("", "gum.*.md")
		if err != nil {
			return editorFinishedMsg{err: err}
		}
		_, err = io.WriteString(f, content)
		if err != nil {
			return editorFinishedMsg{err: err}
		}
		_ = f.Close()
		return startEditorMsg{
			path:   f.Name(),
			lineno: lineno,
		}
	}
}

func openEditor(path string, lineno int) tea.Cmd {
	cb := func(err error) tea.Msg {
		if err != nil {
			return editorFinishedMsg{
				err: err,
			}
		}
		bts, err := os.ReadFile(path)
		if err != nil {
			return editorFinishedMsg{err: err}
		}
		return editorFinishedMsg{
			content: string(bts),
		}
	}
	cmd, err := editor.Cmd(
		"Gum",
		path,
		editor.LineNumber(lineno),
		editor.EndOfLine(),
	)
	if err != nil {
		return func() tea.Msg { return cb(err) }
	}
	return tea.ExecProcess(cmd, cb)
}
