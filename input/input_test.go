package input

import (
	"testing"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

func TestClick(t *testing.T) {
	// The input is drawn from column 5 of row 3, after its prompt.
	const x, y = 5, 3
	for name, tt := range map[string]struct {
		value    string
		cursor   int
		x, y     int
		button   tea.MouseButton
		password bool
		hidden   bool
		expected int
	}{
		"first":         {value: "hello", cursor: 5, x: x, y: y, expected: 0},
		"middle":        {value: "hello", cursor: 5, x: x + 2, y: y, expected: 2},
		"after":         {value: "hello", cursor: 0, x: x + 9, y: y, expected: 5},
		"prompt":        {value: "hello", cursor: 5, x: x - 1, y: y, expected: 0},
		"header":        {value: "hello", cursor: 5, x: x, y: y - 1, expected: 5},
		"below":         {value: "hello", cursor: 5, x: x, y: y + 1, expected: 5},
		"right button":  {value: "hello", cursor: 5, x: x, y: y, button: tea.MouseRight, expected: 5},
		"empty":         {x: x + 3, y: y},
		"wide":          {value: "你好abc", cursor: 5, x: x + 3, y: y, expected: 1},
		"after wide":    {value: "你好abc", cursor: 5, x: x + 4, y: y, expected: 2},
		"combining":     {value: "e\u0301xy", cursor: 4, x: x + 1, y: y, expected: 2},
		"password":      {value: "hello", cursor: 5, x: x + 2, y: y, password: true, expected: 2},
		"hidden cursor": {value: "hello", cursor: 5, x: x + 2, y: y, hidden: true, expected: 2},
		// Ten columns show "qrstuvwxyz" when the cursor is at the end.
		"scrolled":          {value: "abcdefghijklmnopqrstuvwxyz", cursor: 26, x: x + 1, y: y, expected: 17},
		"scrolled password": {value: "abcdefghijklmnopqrstuvwxyz", cursor: 26, x: x + 1, y: y, password: true, expected: 17},
		"scrolled repeats":  {value: "aaaaaaaaaaaaaaaaaaaaaaaaaa", cursor: 26, x: x + 1, y: y, expected: 17},
	} {
		t.Run(name, func(t *testing.T) {
			i := textinput.New()
			i.Prompt = "> "
			i.Placeholder = "Type"
			i.SetWidth(10)
			i.SetValue(tt.value)
			i.SetCursor(tt.cursor)
			i.SetVirtualCursor(!tt.hidden)
			if tt.password {
				i.EchoMode = textinput.EchoPassword
			}
			i.Focus()
			if tt.button == tea.MouseNone {
				tt.button = tea.MouseLeft
			}
			m := model{
				textinput: i, header: "two\nlines", padding: []int{1, 0, 0, 3},
				headerStyle: lipgloss.NewStyle(),
			}
			tm, _ := m.Update(tea.MouseClickMsg{X: tt.x, Y: tt.y, Button: tt.button})
			m = tm.(model)
			if got := m.textinput.Position(); got != tt.expected {
				t.Errorf("expected cursor at %d, got %d", tt.expected, got)
			}
			if m.textinput.EchoMode != i.EchoMode || m.textinput.Prompt != i.Prompt {
				t.Error("click changed the input")
			}
		})
	}
}

func TestView(t *testing.T) {
	for _, enabled := range []bool{false, true} {
		m := model{textinput: textinput.New(), padding: []int{0, 0, 0, 0}, mouse: enabled}
		if v := m.View(); v.AltScreen != enabled || (v.MouseMode != tea.MouseModeNone) != enabled {
			t.Errorf("mouse %v: got full screen %v, mode %v", enabled, v.AltScreen, v.MouseMode)
		}
	}
}
