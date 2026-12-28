package confirm

import (
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

func TestClick(t *testing.T) {
	// The second button is wider, and the prompt has two lines:
	//
	//	really
	//	sure?
	//
	//	    Yes     Never
	button := lipgloss.NewStyle().Padding(0, 1).Margin(0, 1)
	for name, tt := range map[string]struct {
		x, y     int
		button   tea.MouseButton
		negative string
		answered bool
		answer   bool
	}{
		"yes start":     {x: 4, y: 4, negative: "Never", answered: true, answer: true},
		"yes end":       {x: 8, y: 4, negative: "Never", answered: true, answer: true},
		"before yes":    {x: 3, y: 4, negative: "Never"},
		"between":       {x: 9, y: 4, negative: "Never"},
		"no start":      {x: 11, y: 4, negative: "Never", answered: true},
		"no end":        {x: 17, y: 4, negative: "Never", answered: true},
		"after no":      {x: 18, y: 4, negative: "Never"},
		"above":         {x: 5, y: 3, negative: "Never"},
		"below":         {x: 5, y: 5, negative: "Never"},
		"right button":  {x: 5, y: 4, negative: "Never", button: tea.MouseRight},
		"hidden button": {x: 12, y: 4},
	} {
		t.Run(name, func(t *testing.T) {
			if tt.button == tea.MouseNone {
				tt.button = tea.MouseLeft
			}
			m := model{
				prompt: "really\nsure?", affirmative: "Yes", negative: tt.negative,
				confirmation: !tt.answer, padding: []int{1, 0, 0, 3},
				selectedStyle: button, unselectedStyle: button,
			}
			tm, _ := m.Update(tea.MouseClickMsg{X: tt.x, Y: tt.y, Button: tt.button})
			m = tm.(model)
			if m.quitting != tt.answered || (tt.answered && m.confirmation != tt.answer) {
				t.Errorf("expected answered %v with %v, got %v with %v", tt.answered, tt.answer, m.quitting, m.confirmation)
			}
		})
	}
}
