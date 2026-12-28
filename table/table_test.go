package table

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/table"
	tea "charm.land/bubbletea/v2"
	"charm.land/gum/v2/mouse"
	"github.com/charmbracelet/x/ansi"
)

func newModel(rows, height int) model {
	data := make([]table.Row, 0, rows)
	for i := range rows {
		data = append(data, table.Row{fmt.Sprintf("row%d.", i)})
	}
	styles := table.DefaultStyles()
	tb := table.New(
		table.WithColumns([]table.Column{{Title: "Name", Width: 10}}),
		table.WithRows(data), table.WithFocused(true),
		table.WithStyles(styles), table.WithHeight(height),
	)
	return model{
		table: tb, styles: styles, maxHeight: tb.Height(),
		padding: []int{1, 0, 0, 2}, help: help.New(), keymap: defaultKeymap(), mouse: true,
		mouseBindings: mouse.Options{
			Left: mouse.Focus, LeftDouble: mouse.Submit,
			Middle: mouse.None, MiddleDouble: mouse.None,
			Right: mouse.None, RightDouble: mouse.None,
		},
	}
}

func screen(m model) []string {
	return strings.Split(ansi.Strip(m.View().Content), "\n")
}

// Clicking any line has to focus the row shown on it, wherever the table is
// scrolled to, and leave it under the pointer for a double click.
func TestClick(t *testing.T) {
	left := func(y int) tea.Mouse { return tea.Mouse{X: 3, Y: y, Button: tea.MouseLeft} }
	for _, size := range []struct{ rows, height int }{{3, 8}, {7, 8}, {8, 8}, {30, 8}, {30, 3}, {9, 6}} {
		for wheel := range 2*size.rows + 2 {
			for y := range size.height + 3 {
				m := newModel(size.rows, size.height)
				m.move(min(wheel, size.rows))
				m.move(-max(wheel-size.rows, 0))
				line := strings.TrimSpace(screen(m)[min(y, len(screen(m))-1)])
				before := m.table.Cursor()

				tm, _ := m.click(left(y), time.Unix(1, 0))
				m = tm.(model)
				got := m.table.SelectedRow()[0]
				if !strings.HasPrefix(line, "row") || y >= len(screen(m)) {
					if m.table.Cursor() != before {
						t.Fatalf("%v wheel %d: click on %q at %d moved to %q", size, wheel, line, y, got)
					}
					continue
				}
				if got != line {
					t.Fatalf("%v wheel %d: click on %q at %d moved to %q", size, wheel, line, y, got)
				}
				if after := strings.TrimSpace(screen(m)[y]); after != line {
					t.Fatalf("%v wheel %d: %q at %d was replaced by %q", size, wheel, line, y, after)
				}
				tm, _ = m.click(left(y), time.Unix(1, 0))
				if s := tm.(model).selected; len(s) == 0 || s[0] != line {
					t.Fatalf("%v wheel %d: double click on %q selected %q", size, wheel, line, s)
				}
			}
		}
	}
}

func TestFit(t *testing.T) {
	m := newModel(30, 20)
	for _, tt := range []struct{ screen, height int }{{10, 8}, {1, 1}, {50, 19}} {
		tm, _ := m.Update(tea.WindowSizeMsg{Width: 40, Height: tt.screen})
		m = tm.(model)
		if got := m.table.Height(); got != tt.height {
			t.Errorf("screen of %d: expected %d rows, got %d", tt.screen, tt.height, got)
		}
	}
}
