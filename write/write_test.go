package write

import (
	"fmt"
	"strings"
	"testing"

	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/textarea"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

func newModel(value string, numbers bool) model {
	a := textarea.New()
	a.Prompt = "| "
	a.ShowLineNumbers = numbers
	a.CharLimit, a.MaxHeight = 0, 0
	a.Focus()
	styles := a.Styles()
	styles.Focused = textarea.StyleState{Base: lipgloss.NewStyle().Border(lipgloss.NormalBorder())}
	a.SetStyles(styles)
	a.SetWidth(24)
	a.SetHeight(5)
	a.SetValue(value)
	m := model{
		textarea: a, header: "Header", padding: []int{1, 0, 0, 3},
		mouse: true, height: 5, help: help.New(), keymap: defaultKeymap(),
	}
	return update(m, tea.WindowSizeMsg{Width: 80, Height: 24})
}

func update(m model, msg tea.Msg) model {
	tm, _ := m.Update(msg)
	return tm.(model)
}

func lines(n int) string {
	out := make([]string, n)
	for i := range out {
		out[i] = fmt.Sprintf("line%d", i)
	}
	return strings.Join(out, "\n")
}

// TestClickEveryCell clicks each cell that shows a letter, and expects the
// cursor in front of that letter.
func TestClickEveryCell(t *testing.T) {
	for name, value := range map[string]string{
		"short":    "abc\n\ndef",
		"long":     lines(30),
		"wrapped":  "the quick brown fox jumps over the lazy dog and runs\nfar away from here",
		"unbroken": strings.Repeat("abcdefghij", 9) + "\nend",
		"wide":     "你好 world 你好 again 你好\n好x",
	} {
		for _, numbers := range []bool{false, true} {
			for _, up := range []int{0, 2, 100} {
				m := newModel(value, numbers)
				for range up {
					m = update(m, tea.KeyPressMsg{Code: tea.KeyUp})
				}
				clicked := 0
				for y, row := range strings.Split(ansi.Strip(m.View().Content), "\n")[3:8] {
					for i, r := range row {
						if (r < 'a' || r > 'z') && r < '一' {
							continue
						}
						x := lipgloss.Width(row[:i])
						got := update(m, tea.MouseClickMsg{X: x, Y: y + 3, Button: tea.MouseLeft})
						line := []rune(strings.Split(value, "\n")[got.textarea.Line()])
						column := got.textarea.Column()
						if column >= len(line) || line[column] != r {
							t.Fatalf("%s, numbers %v, up %d: click on %q at %d,%d moved to line %d column %d",
								name, numbers, up, r, x, y+3, got.textarea.Line(), column)
						}
						if cx, cy := got.cursorAt(); cy != y+1 {
							t.Fatalf("%s: click on row %d moved to %d,%d", name, y+1, cx, cy)
						}
						clicked++
					}
				}
				if clicked == 0 {
					t.Fatalf("%s: nothing to click", name)
				}
			}
		}
	}
}

func TestClickOutside(t *testing.T) {
	value := "abc\ndefgh"
	for name, tt := range map[string]struct {
		x, y         int
		button       tea.MouseButton
		line, column int
	}{
		"after line":   {x: 20, y: 3, button: tea.MouseLeft, line: 0, column: 3},
		"prompt":       {x: 4, y: 4, button: tea.MouseLeft, line: 1, column: 0},
		"below text":   {x: 8, y: 6, button: tea.MouseLeft, line: 1, column: 2},
		"header":       {x: 6, y: 1, button: tea.MouseLeft, line: 1, column: 5},
		"border":       {x: 6, y: 2, button: tea.MouseLeft, line: 1, column: 5},
		"below":        {x: 6, y: 8, button: tea.MouseLeft, line: 1, column: 5},
		"right button": {x: 6, y: 3, button: tea.MouseRight, line: 1, column: 5},
	} {
		m := update(newModel(value, false), tea.MouseClickMsg{X: tt.x, Y: tt.y, Button: tt.button})
		if m.textarea.Line() != tt.line || m.textarea.Column() != tt.column {
			t.Errorf("%s: expected %d,%d, got %d,%d", name, tt.line, tt.column, m.textarea.Line(), m.textarea.Column())
		}
	}
	update(newModel("", false), tea.MouseClickMsg{X: 9, Y: 5, Button: tea.MouseLeft})
}

func TestWheel(t *testing.T) {
	up, down := tea.MouseWheelMsg{Button: tea.MouseWheelUp}, tea.MouseWheelMsg{Button: tea.MouseWheelDown}

	// The cursor is at the end of the last of 30 lines, five of which show.
	m := newModel(lines(30), false)
	for i, tt := range []struct {
		msg       tea.Msg
		top, line int
	}{
		{down, 25, 29},
		{up, 22, 26},
		{up, 19, 23},
		{down, 22, 23},
		{down, 25, 25},
		{down, 25, 25},
	} {
		m = update(m, tt.msg)
		if top, line := m.textarea.ScrollYOffset(), m.textarea.Line(); top != tt.top || line != tt.line {
			t.Errorf("step %d: expected top %d, line %d, got %d, %d", i, tt.top, tt.line, top, line)
		}
	}
	for range 20 {
		m = update(m, up)
	}
	if top, line := m.textarea.ScrollYOffset(), m.textarea.Line(); top != 0 || line != 4 {
		t.Errorf("expected to stop at the top with line 4, got %d, %d", top, line)
	}

	// Text that fits does not scroll, and the cursor stays.
	m = newModel("a\nlonger line\nb", false)
	m = update(m, tea.MouseClickMsg{X: 10, Y: 4, Button: tea.MouseLeft})
	line, column := m.textarea.Line(), m.textarea.Column()
	for _, msg := range []tea.Msg{up, down} {
		m = update(m, msg)
		if m.textarea.Line() != line || m.textarea.Column() != column || m.textarea.ScrollYOffset() != 0 {
			t.Errorf("expected %d,%d, got %d,%d", line, column, m.textarea.Line(), m.textarea.Column())
		}
	}
}

func TestFit(t *testing.T) {
	for screen, expected := range map[int]int{24: 5, 7: 3, 2: 1} {
		m := update(newModel(lines(9), false), tea.WindowSizeMsg{Width: 80, Height: screen})
		if got := m.textarea.Height(); got != expected {
			t.Errorf("screen of %d rows: expected height %d, got %d", screen, expected, got)
		}
	}
}
