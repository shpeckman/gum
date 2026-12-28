package chat

import (
	"strings"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"charm.land/glamour/v2"
	"charm.land/gum/v2/mouse"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// spinnerTicks is how many ticks a handler has before the spinner shows up, so
// that it does not flash between the steps of a wizard.
const spinnerTicks = 3

// wrap returns the lines of text at the given width.
func wrap(text string, width int) []string {
	return strings.Split(lipgloss.Wrap(strings.ReplaceAll(text, "\t", "    "), width, ""), "\n")
}

// styled returns the lines of text at the given width in a style.
func styled(text string, width int, s lipgloss.Style) []string {
	lines := wrap(text, width)
	for i, line := range lines {
		lines[i] = s.Render(line)
	}
	return lines
}

// question returns the lines that ask a step.
func (m *model) question(s step) []string {
	var lines []string
	if s.Message != "" {
		lines = styled(s.Message, m.width, m.questionStyle)
	}
	if s.Description != "" {
		lines = append(lines, styled(s.Description, m.width, m.look.subdued)...)
	}
	return lines
}

// render updates the lines of an exchange, unless they are up to date.
func (m *model) render(e *exchange) {
	if e.lines != nil && e.width == m.width {
		return
	}
	e.width = m.width
	e.lines = nil

	e.lines = m.question(e.step)
	if e.step.Type == typeNote {
		// There is no answer to show, or to click on to go back.
		e.answers = [2]int{0, len(e.lines)}
		e.lines = append(e.lines, "")
		return
	}
	e.answers[0] = len(e.lines)
	prompt := m.prompt
	if d, ok := e.answer.(draft); ok {
		prompt = d.prefix
	}
	indent := lipgloss.Width(prompt)
	for i, line := range styled(e.step.display(e.answer), max(m.width-indent, 1), m.answerStyle) {
		prefix := strings.Repeat(" ", indent)
		if i == 0 {
			prefix = m.look.promptStyle.Render(prompt)
		}
		e.lines = append(e.lines, prefix+line)
	}
	e.answers[1] = len(e.lines)
	e.lines = append(e.lines, "")

	if e.reply == "" {
		return
	}
	if e.to.name != "" && !e.to.local {
		e.lines = append(e.lines, styled(e.to.name, m.width, m.questionStyle)...)
	}
	reply := wrap(e.reply, m.width)
	if e.complete && m.markdown && !e.to.local {
		if lines, err := renderMarkdown(e.reply, m.theme, m.width); err == nil {
			reply = lines
		}
	}
	e.lines = append(append(e.lines, reply...), "")
}

// renderMarkdown returns the lines of formatted Markdown, without blank ones
// around it.
func renderMarkdown(text, theme string, width int) ([]string, error) {
	renderer, err := glamour.NewTermRenderer(glamour.WithStylePath(theme), glamour.WithWordWrap(width))
	if err != nil {
		return nil, err //nolint:wrapcheck
	}
	output, err := renderer.Render(text)
	if err != nil {
		return nil, err //nolint:wrapcheck
	}
	blank := func(line string) bool { return strings.TrimSpace(ansi.Strip(line)) == "" }
	// Code blocks are not wrapped by the renderer.
	lines := wrap(output, width)
	for len(lines) > 1 && blank(lines[0]) {
		lines = lines[1:]
	}
	for len(lines) > 1 && blank(lines[len(lines)-1]) {
		lines = lines[:len(lines)-1]
	}
	return lines, nil
}

// refresh lays out the conversation, following its end if that was visible.
func (m *model) refresh() {
	if m.width == 0 {
		return
	}
	follow := m.view.AtBottom()

	var lines []string
	for _, e := range m.history {
		m.render(e)
		lines = append(lines, e.lines...)
	}
	switch m.phase {
	case asking, finished:
		lines = append(lines, m.question(m.step)...)
	case failed:
		lines = append(lines, styled(m.err.Error(), m.width, m.errorStyle)...)
	case waiting:
	}
	if m.phase == waiting && len(lines) > 0 && lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}

	available := m.height - m.headerHeight() - height(m.footer()) - height(m.helpView())
	m.view.SetWidth(m.width)
	m.view.SetHeight(max(min(len(lines), available), 0))
	m.view.SetContentLines(lines)
	if follow {
		m.view.GotoBottom()
	} else {
		m.scroll(0)
	}
}

// height returns the number of lines of a part of the view, 0 if it is empty.
func height(part string) int {
	if part == "" {
		return 0
	}
	return lipgloss.Height(part)
}

// fieldHeight returns the most lines the field can use, leaving the rest to the
// conversation.
func (m *model) fieldHeight() int { return max(m.height/2, 1) } //nolint:mnd

// headerView returns what is above the conversation.
func (m *model) headerView() string {
	if m.header == "" {
		return ""
	}
	return lipgloss.Wrap(m.headerStyle.Render(m.header), m.width, "")
}

func (m *model) headerHeight() int { return height(m.headerView()) }

// footer returns what is below the conversation.
func (m *model) footer() string {
	switch {
	case m.phase == asking && m.field != nil:
		view := m.field.view()
		if m.problem == "" {
			return view
		}
		problem := strings.Join(styled(m.problem, m.width, m.errorStyle), "\n")
		if view == "" {
			return problem
		}
		return view + "\n" + problem
	case m.phase == waiting && m.ticks >= spinnerTicks:
		return m.spinner.View()
	case m.phase == waiting:
		return " "
	default:
		return ""
	}
}

// helpView returns the key bindings that apply, below a blank line.
func (m *model) helpView() string {
	if !m.showHelp {
		return ""
	}
	var bindings []key.Binding
	switch m.phase {
	case asking:
		if m.field != nil {
			bindings = m.field.bindings()
		}
	case failed:
		bindings = append(bindings, m.keymap.Retry)
	case finished:
		bindings = append(bindings, m.keymap.Finish)
	case waiting:
	}
	if len(m.history) > 0 {
		bindings = append(bindings, m.keymap.Back)
	}
	if m.phase == waiting && len(m.history) > 0 {
		bindings = append(bindings, m.keymap.Stop)
	} else if f, ok := m.field.(leaver); ok && m.phase == asking && f.canLeave() {
		bindings = append(bindings, m.keymap.Leave)
	} else {
		bindings = append(bindings, m.keymap.Quit)
	}
	return "\n" + ansi.Truncate(m.help.ShortHelpView(bindings), m.width, "…")
}

// inField returns whether a position on the screen is on the field, and the
// line of the field it is on.
func (m *model) inField(x, y int) (line int, ok bool) {
	if m.phase != asking || m.field == nil || x < m.padding[3] {
		return 0, false
	}
	line = y - m.padding[0] - m.headerHeight() - m.view.Height()
	return line, line >= 0 && line < height(m.field.view())
}

// answerAt returns the exchange whose answer is at a row of the screen.
func (m *model) answerAt(y int) (index int, ok bool) {
	row := y - m.padding[0] - m.headerHeight()
	if row < 0 || row >= m.view.Height() {
		return 0, false
	}
	row += m.view.YOffset()
	for i, e := range m.history {
		if row >= e.answers[0] && row < e.answers[1] {
			return i, true
		}
		row -= len(e.lines)
	}
	return 0, false
}

func (m model) View() tea.View {
	if m.quitting {
		return mouse.Closed(true)
	}
	var parts []string
	for _, part := range []string{m.headerView(), m.view.View(), m.footer(), m.helpView()} {
		if part != "" {
			parts = append(parts, part)
		}
	}
	v := tea.NewView(lipgloss.NewStyle().
		Padding(m.padding...).
		Render(lipgloss.JoinVertical(lipgloss.Left, parts...)))
	v.AltScreen = true
	if m.mouse {
		mouse.Enable(&v)
	}
	return v
}
