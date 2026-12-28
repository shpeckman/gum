package tree

import (
	"reflect"
	"strings"
	"testing"

	"charm.land/bubbles/v2/help"
	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

// outline renders nodes as "depth:value" to compare structure and output.
func outline(nodes []node) []string {
	out := make([]string, 0, len(nodes))
	for _, n := range nodes {
		out = append(out, strings.Repeat(">", n.depth)+n.value)
	}
	return out
}

func TestParse(t *testing.T) {
	for name, tt := range map[string]struct {
		in    string
		delim string
		out   []string
	}{
		"indented": {
			in:  "a\n  b\n    c\n  d\ne",
			out: []string{"a", ">a/b", ">>a/b/c", ">a/d", "e"},
		},
		"indented first line": {
			in:  "  a\n  b\n    c",
			out: []string{"a", "b", ">b/c"},
		},
		"uneven dedent": {
			in:  "a\n    b\n  c",
			out: []string{"a", ">a/b", ">a/c"},
		},
		"tabs, blank lines and carriage returns": {
			in:  "a\r\n\r\n\tb\r\n\t\tc\r\n",
			out: []string{"a", ">a/b", ">>a/b/c"},
		},
		"duplicate labels stay distinct": {
			in:  "a\n  x\na\n  x",
			out: []string{"a", ">a/x", "a", ">a/x"},
		},
		"blank": {
			in:  "\n  \n",
			out: []string{},
		},
		"unsorted paths": {
			in:    "a/x\nb\na/y/z\na/x",
			delim: "/",
			out:   []string{"a", ">a/x", ">a/y", ">>a/y/z", "b"},
		},
		"absolute and relative paths": {
			in:    "/usr/bin\nusr/bin\n./a\ndir/",
			delim: "/",
			out:   []string{"/usr", ">/usr/bin", "usr", ">usr/bin", ".", ">./a", "dir"},
		},
		"long delimiter": {
			in:    "a::b\r\na::c",
			delim: "::",
			out:   []string{"a", ">a::b", ">a::c"},
		},
	} {
		t.Run(name, func(t *testing.T) {
			lines := strings.Split(tt.in, "\n")
			var nodes []node
			if tt.delim == "" {
				nodes = parseIndented(lines, "/")
			} else {
				nodes = parseDelimited(lines, tt.delim)
			}
			if got := outline(nodes); !reflect.DeepEqual(got, tt.out) {
				t.Errorf("expected %q, got %q", tt.out, got)
			}
			for i, n := range nodes {
				if n.parent != noParent && (n.parent >= i || nodes[n.parent].end < n.end) {
					t.Errorf("node %d is outside of its parent %d", i, n.parent)
				}
			}
		})
	}
}

func newModel(in string, height int, expanded bool) model {
	m := model{
		nodes:           parseIndented(strings.Split(in, "\n"), "/"),
		maxHeight:       height,
		indent:          2,
		padding:         []int{0, 0, 0, 0},
		cursor:          "> ",
		expandedPrefix:  "- ",
		collapsedPrefix: "+ ",
		leafPrefix:      "  ",
		help:            help.New(),
		keymap:          defaultKeymap(),
	}
	m.setAllExpanded(expanded)
	m.refresh(0)
	return m
}

func press(m model, keys ...rune) model {
	for _, k := range keys {
		msg := tea.KeyPressMsg{Code: k}
		if k > ' ' && k < tea.KeyExtended {
			msg.Text = string(k)
		}
		tm, _ := m.Update(msg)
		m = tm.(model)
	}
	return m
}

const sample = "a\n  b\n    c\n    d\n  e\nf"

func TestKeys(t *testing.T) {
	for name, tt := range map[string]struct {
		expanded bool
		keys     []rune
		current  string
		visible  int
	}{
		"starts collapsed":               {current: "a", visible: 2},
		"right expands":                  {keys: []rune{tea.KeyRight}, current: "a", visible: 4},
		"right enters expanded":          {keys: []rune{tea.KeyRight, tea.KeyRight}, current: "a/b", visible: 4},
		"right ignores leaves":           {keys: []rune{'G', tea.KeyRight}, current: "f", visible: 2},
		"space toggles":                  {keys: []rune{tea.KeySpace}, current: "a", visible: 4},
		"space toggles back":             {keys: []rune{tea.KeySpace, tea.KeySpace}, current: "a", visible: 2},
		"left moves to parent":           {expanded: true, keys: []rune{'j', 'j', tea.KeyLeft}, current: "a/b", visible: 6},
		"left collapses":                 {expanded: true, keys: []rune{'j', tea.KeyLeft}, current: "a/b", visible: 4},
		"left ignores collapsed roots":   {keys: []rune{tea.KeyLeft}, current: "a", visible: 2},
		"nested expansion is remembered": {expanded: true, keys: []rune{tea.KeyLeft, tea.KeyRight}, current: "a", visible: 6},
		"expand all":                     {keys: []rune{'a'}, current: "a", visible: 6},
		"collapse all moves to ancestor": {expanded: true, keys: []rune{'j', 'j', 'a'}, current: "a", visible: 2},
		"up wraps":                       {keys: []rune{tea.KeyUp}, current: "f", visible: 2},
		"down wraps":                     {keys: []rune{'j', 'j'}, current: "a", visible: 2},
	} {
		t.Run(name, func(t *testing.T) {
			m := press(newModel(sample, 10, tt.expanded), tt.keys...)
			if got := m.nodes[m.current()].value; got != tt.current {
				t.Errorf("expected cursor on %q, got %q", tt.current, got)
			}
			if got := len(m.visible); got != tt.visible {
				t.Errorf("expected %d visible nodes, got %d", tt.visible, got)
			}
		})
	}
}

func TestScroll(t *testing.T) {
	for _, height := range []int{-1, 0, 1, 2, 3, 10} {
		m := newModel(sample, height, true)
		for _, k := range []rune{'G', tea.KeyLeft, 'k', tea.KeyLeft, tea.KeyLeft, 'a', 'a', tea.KeyPgDown, tea.KeyPgUp} {
			m = press(m, k)
			if m.index < m.offset || m.index >= m.offset+m.rows() {
				t.Errorf("height %d: cursor %d is outside of the window at %d", height, m.index, m.offset)
			}
			if m.offset > 0 && m.offset+m.rows() > len(m.visible) {
				t.Errorf("height %d: blank rows below the tree at offset %d", height, m.offset)
			}
		}
	}
}

// screen returns the rendered view without styles and trailing spaces.
func screen(m tea.Model) string {
	lines := strings.Split(ansi.Strip(m.View().Content), "\n")
	for i, line := range lines {
		lines[i] = strings.TrimRight(line, " ")
	}
	return strings.Join(lines, "\n")
}

func TestView(t *testing.T) {
	m := press(newModel(sample, 3, true), 'j', 'j', 'j')
	expect := "    - b\n        c\n>       d"
	if got := screen(m); got != expect {
		t.Errorf("expected:\n%s\ngot:\n%s", expect, got)
	}

	tm, _ := m.Update(tea.WindowSizeMsg{Width: 7, Height: 2})
	expect = "      …\n>     …"
	if got := screen(tm); got != expect {
		t.Errorf("expected:\n%s\ngot:\n%s", expect, got)
	}
}
