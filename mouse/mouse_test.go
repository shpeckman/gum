package mouse

import (
	"reflect"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
)

func TestResolve(t *testing.T) {
	type click struct {
		button tea.MouseButton
		target int
		after  time.Duration
	}
	const fast, slow = 100 * time.Millisecond, time.Second

	options := Options{
		Left: "left", LeftDouble: "left-double",
		Middle: None, MiddleDouble: "middle-double",
		Right: "right", RightDouble: None,
	}
	for name, tt := range map[string]struct {
		clicks  []click
		actions []string
	}{
		"double":             {[]click{{tea.MouseLeft, 0, 0}, {tea.MouseLeft, 0, fast}}, []string{"left", "left-double"}},
		"too slow":           {[]click{{tea.MouseLeft, 0, 0}, {tea.MouseLeft, 0, slow}}, []string{"left", "left"}},
		"other target":       {[]click{{tea.MouseLeft, 0, 0}, {tea.MouseLeft, 1, fast}}, []string{"left", "left"}},
		"other button":       {[]click{{tea.MouseLeft, 0, 0}, {tea.MouseRight, 0, fast}}, []string{"left", "right"}},
		"triple":             {[]click{{tea.MouseLeft, 0, 0}, {tea.MouseLeft, 0, fast}, {tea.MouseLeft, 0, fast}}, []string{"left", "left-double", "left"}},
		"unbound double":     {[]click{{tea.MouseRight, 0, 0}, {tea.MouseRight, 0, fast}}, []string{"right", "right"}},
		"unbound single":     {[]click{{tea.MouseMiddle, 0, 0}, {tea.MouseMiddle, 0, fast}}, []string{None, "middle-double"}},
		"unsupported button": {[]click{{tea.MouseBackward, 0, 0}, {tea.MouseBackward, 0, fast}}, []string{None, None}},
	} {
		t.Run(name, func(t *testing.T) {
			var clicks Clicks
			now := time.Now()
			var got []string
			for _, c := range tt.clicks {
				now = now.Add(c.after)
				action, _ := clicks.Resolve(options, c.button, c.target, now)
				got = append(got, action)
			}
			if !reflect.DeepEqual(got, tt.actions) {
				t.Errorf("expected %q, got %q", tt.actions, got)
			}
		})
	}
}

func TestRuneAt(t *testing.T) {
	for _, tt := range []struct {
		text        string
		x, expected int
	}{
		{"", 0, 0},
		{"", 3, 0},
		{"abc", -1, 0},
		{"abc", 0, 0},
		{"abc", 2, 2},
		{"abc", 3, 3},
		{"abc", 9, 3},
		{"你好", 1, 0},
		{"你好", 2, 1},
		{"e\u0301x", 0, 0},
		{"e\u0301x", 1, 2},
	} {
		if got := RuneAt(tt.text, tt.x); got != tt.expected {
			t.Errorf("%q at %d: expected %d, got %d", tt.text, tt.x, tt.expected, got)
		}
	}
}
