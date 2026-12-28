package filter

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/textinput"
	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"charm.land/gum/v2/mouse"
	"github.com/charmbracelet/x/ansi"
)

func newModel(items, limit int, reverse bool) model {
	choices := map[string]string{}
	names := make([]string, 0, items)
	for i := range items {
		name := fmt.Sprintf("item%d.", i)
		names = append(names, name)
		choices[name] = name
	}
	v := viewport.New()
	m := model{
		textinput: textinput.New(), viewport: &v, choices: choices, filteringChoices: names,
		matches: matchAll(names), header: "Pick:", indicator: ">", limit: limit,
		selected: map[string]struct{}{}, selectedPrefix: " x ", unselectedPrefix: " o ",
		padding: []int{1, 0, 0, 2}, reverse: reverse, keymap: defaultKeymap(), help: help.New(),
		mouse: true,
		mouseBindings: mouse.Options{
			Left: mouse.Focus, LeftDouble: mouse.Submit,
			Middle: mouse.ToggleAll, MiddleDouble: mouse.None,
			Right: mouse.Toggle, RightDouble: mouse.None,
		},
	}
	m.View()
	return update(m, tea.WindowSizeMsg{Width: 40, Height: 9})
}

func update(m model, msg tea.Msg) model {
	tm, _ := m.Update(msg)
	m = tm.(model)
	m.View() // fills the viewport
	return m
}

func screen(m model) []string {
	return strings.Split(ansi.Strip(m.View().Content), "\n")
}

// Clicking any line has to focus the match shown on it.
func TestClick(t *testing.T) {
	now := time.Unix(1, 0)
	for _, reverse := range []bool{false, true} {
		for _, items := range []int{2, 6, 30} {
			for wheel := range 12 {
				m := newModel(items, 9, reverse)
				button := tea.MouseButton(tea.MouseWheelDown)
				if reverse {
					button = tea.MouseWheelUp
				}
				for range wheel {
					m = update(m, tea.MouseWheelMsg{Button: button})
				}
				cursor := m.matches[m.cursor].Str
				if !strings.Contains(strings.Join(screen(m), "\n"), "> o "+cursor) {
					t.Fatalf("reverse %v, %d items, wheel %d: %q is not on screen", reverse, items, wheel, cursor)
				}

				for y, line := range screen(m) {
					c := m
					c.click(tea.Mouse{X: 8, Y: y, Button: tea.MouseLeft}, now)
					expect := cursor
					if i := strings.Index(line, "item"); i >= 0 {
						expect = strings.TrimSpace(line[i:])
					}
					if got := c.matches[c.cursor].Str; got != expect {
						t.Fatalf("reverse %v, %d items, wheel %d: click on %q at %d moved to %q", reverse, items, wheel, line, y, got)
					}
					if focused := strings.Contains(line, "> ") && !strings.Contains(line, "item"); c.textinput.Focused() != focused {
						t.Fatalf("reverse %v: click on %q focused the search: %v", reverse, line, !focused)
					}
				}
			}
		}
	}
}

func TestClickActions(t *testing.T) {
	now := time.Unix(1, 0)
	// The first match is below the padding, the header and the search field.
	at := func(button tea.MouseButton, x, row int) tea.Mouse { return tea.Mouse{X: x, Y: 3 + row, Button: button} }
	const prefix, label = 4, 8

	m := newModel(3, 9, false)
	m.click(at(tea.MouseRight, label, 1), now)
	m.click(at(tea.MouseLeft, prefix, 2), now)
	m.click(at(tea.MouseLeft, prefix, 2), now)
	if _, ok := m.selected["item1."]; !ok || len(m.selected) != 1 || m.submitted {
		t.Errorf("expected only item1. to be selected, got %v", m.selected)
	}
	m.click(at(tea.MouseMiddle, label, 0), now)
	if len(m.selected) != 3 {
		t.Errorf("expected everything to be selected, got %v", m.selected)
	}

	m = newModel(3, 1, false)
	m.click(at(tea.MouseRight, label, 1), now)
	if len(m.selected) != 0 || m.cursor != 1 {
		t.Errorf("expected only the cursor to move, got %d and %v", m.cursor, m.selected)
	}
	m.click(at(tea.MouseLeft, label, 1), now)
	m.click(at(tea.MouseLeft, label, 1), now)
	if !m.submitted {
		t.Error("expected a double click to submit")
	}

	m.matches = nil
	m.click(at(tea.MouseLeft, label, 0), now)
	m.scroll(3)
}
