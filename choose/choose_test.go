package choose

import (
	"strings"
	"testing"
	"time"

	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/paginator"
	tea "charm.land/bubbletea/v2"
	"charm.land/gum/v2/mouse"
	"github.com/charmbracelet/x/ansi"
)

func newModel(limit, height int, items ...string) model {
	m := model{
		height: height, maxHeight: height, limit: limit,
		padding: []int{1, 0, 0, 2}, header: "Pick:", cursor: "> ",
		selectedPrefix: "x ", unselectedPrefix: "o ", cursorPrefix: "o ",
		paginator: paginator.New(), help: help.New(), keymap: defaultKeymap(),
		mouse: true,
		mouseBindings: mouse.Options{
			Left: mouse.Focus, LeftDouble: mouse.Submit,
			Middle: mouse.ToggleAll, MiddleDouble: mouse.None,
			Right: mouse.Toggle, RightDouble: mouse.None,
		},
	}
	for _, text := range items {
		m.items = append(m.items, item{text: text})
	}
	m.paginator.PerPage = height
	m.paginator.SetTotalPages(len(items))
	m.paginator.KeyMap = paginator.KeyMap{}
	if limit > 1 {
		m.keymap.Toggle.SetEnabled(true)
		m.keymap.ToggleAll.SetEnabled(true)
	}
	return m
}

func (m model) selection() string {
	var out []string
	for _, item := range m.items {
		if item.selected {
			out = append(out, item.text)
		}
	}
	return strings.Join(out, ",")
}

func TestClick(t *testing.T) {
	// Rows start below the padding and the header, prefixes after the padding
	// and the cursor.
	at := func(button tea.MouseButton, x, row int) tea.Mouse {
		return tea.Mouse{X: x, Y: 2 + row, Button: button}
	}
	const prefix, label = 4, 6
	left, middle, right := tea.MouseLeft, tea.MouseMiddle, tea.MouseRight

	for name, tt := range map[string]struct {
		limit     int
		items     string
		wheel     tea.MouseButton
		clicks    []tea.Mouse
		index     int
		selection string
		submitted bool
	}{
		"focus":               {limit: 1, clicks: []tea.Mouse{at(left, label, 2)}, index: 2},
		"double submits":      {limit: 1, clicks: []tea.Mouse{at(left, label, 1), at(left, label, 1)}, index: 1, selection: "b", submitted: true},
		"two items":           {limit: 1, clicks: []tea.Mouse{at(left, label, 1), at(left, label, 2)}, index: 2},
		"toggle without room": {limit: 1, clicks: []tea.Mouse{at(right, label, 1)}, index: 1},
		"right toggles":       {limit: 9, clicks: []tea.Mouse{at(right, label, 1), at(right, label, 2)}, index: 2, selection: "b,c"},
		"prefix toggles":      {limit: 9, clicks: []tea.Mouse{at(left, prefix, 0), at(left, prefix, 1), at(left, prefix, 1)}, index: 1, selection: "a"},
		"toggle all":          {limit: 9, clicks: []tea.Mouse{at(middle, label, 0)}, selection: "a,b,c,d,e"},
		"header":              {limit: 1, clicks: []tea.Mouse{at(left, label, -1)}},
		"pagination":          {limit: 1, clicks: []tea.Mouse{at(left, label, 3)}},
		"second page":         {limit: 1, wheel: tea.MouseWheelDown, clicks: []tea.Mouse{at(left, label, 1)}, index: 4},
		"blank on last page":  {limit: 1, wheel: tea.MouseWheelDown, clicks: []tea.Mouse{at(left, label, 2)}, index: 3},
		"several rows":        {limit: 1, items: "a\n2|b|c", clicks: []tea.Mouse{at(left, label, 2)}, index: 1},
	} {
		t.Run(name, func(t *testing.T) {
			if tt.items == "" {
				tt.items = "a|b|c|d|e"
			}
			var tm tea.Model = newModel(tt.limit, 3, strings.Split(tt.items, "|")...)
			tm, _ = tm.Update(tea.MouseWheelMsg{Button: tt.wheel})
			for _, c := range tt.clicks {
				tm, _ = tm.(model).click(c, time.Unix(1, 0))
			}
			m := tm.(model)
			if m.index != tt.index || m.paginator.Page != tt.index/3 {
				t.Errorf("expected item %d, got %d on page %d", tt.index, m.index, m.paginator.Page)
			}
			if got := m.selection(); got != tt.selection {
				t.Errorf("expected %q to be selected, got %q", tt.selection, got)
			}
			if m.submitted != tt.submitted {
				t.Errorf("expected submitted to be %v", tt.submitted)
			}
		})
	}
}

func TestFit(t *testing.T) {
	m := newModel(1, 10, "a", "b", "c", "d", "e", "f")
	for _, tt := range []struct{ screen, height, pages int }{{7, 3, 2}, {1, 1, 6}, {40, 10, 1}} {
		tm, _ := m.Update(tea.WindowSizeMsg{Width: 40, Height: tt.screen})
		m = tm.(model)
		if m.height != tt.height || m.paginator.TotalPages != tt.pages {
			t.Errorf("screen of %d: expected height %d and %d pages, got %d and %d", tt.screen, tt.height, tt.pages, m.height, m.paginator.TotalPages)
		}
	}
}

func TestView(t *testing.T) {
	m := newModel(9, 3, "a", "b", "c")
	m.items[1].selected = true
	got := strings.Split(ansi.Strip(m.View().Content), "\n")
	for i, expect := range []string{"", "  Pick:", "  > o a", "    x b", "    o c"} {
		if strings.TrimRight(got[i], " ") != expect {
			t.Errorf("line %d: expected %q, got %q", i, expect, got[i])
		}
	}
	m.mouse = false
	if v := m.View(); v.AltScreen || v.MouseMode != tea.MouseModeNone {
		t.Error("expected an inline view without the mouse")
	}
}
