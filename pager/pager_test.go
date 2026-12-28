package pager

import (
	"strings"
	"testing"

	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
)

func TestWheel(t *testing.T) {
	var tm tea.Model = model{
		content: strings.Repeat("line\n", 50), viewport: viewport.New(),
		help: help.New(), keymap: defaultKeymap(), mouse: true,
	}
	tm, _ = tm.Update(tea.WindowSizeMsg{Width: 40, Height: 10})
	for _, tt := range []struct {
		button tea.MouseButton
		offset int
	}{{tea.MouseWheelDown, 3}, {tea.MouseWheelDown, 6}, {tea.MouseWheelUp, 3}} {
		tm, _ = tm.Update(tea.MouseWheelMsg{Button: tt.button})
		m := tm.(model)
		if got := m.viewport.YOffset(); got != tt.offset {
			t.Errorf("expected offset %d, got %d", tt.offset, got)
		}
	}
	if tm.View().MouseMode != tea.MouseModeCellMotion {
		t.Error("expected the mouse to be enabled")
	}
}
