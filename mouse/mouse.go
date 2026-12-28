// Package mouse provides configurable mouse bindings for commands.
package mouse

import (
	"time"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"
	"github.com/rivo/uniseg"
)

const (
	// None is the action of a click that is not bound to anything.
	None = "none"

	// Actions that several commands share. Clicking an item focuses it whatever
	// the action is.
	Focus     = "focus"
	Toggle    = "toggle"
	ToggleAll = "toggle-all"
	Submit    = "submit"
	Quit      = "quit"

	// WheelRows is the number of rows to scroll by for each step of the wheel.
	WheelRows = 3

	doubleClickInterval = 400 * time.Millisecond
)

// Enable turns on the mouse for a view. Clicks are positioned on the screen, so
// this also makes the view start at its top left corner, using the full screen.
func Enable(v *tea.View) {
	v.AltScreen = true
	v.MouseMode = tea.MouseModeCellMotion
}

// Closed returns the empty view of a program that is ending, given whether it
// uses the full screen. The program leaves that by itself when it ends. If the
// view did, the terminal would be asked for its keyboard mode again, and the
// answer could end up in the shell.
func Closed(fullScreen bool) tea.View {
	v := tea.NewView("")
	v.AltScreen = fullScreen
	return v
}

// WheelDelta returns the number of rows to scroll down by for a step of the
// wheel, negative to scroll up.
func WheelDelta(msg tea.MouseWheelMsg) int {
	switch msg.Button {
	case tea.MouseWheelUp:
		return -WheelRows
	case tea.MouseWheelDown:
		return WheelRows
	default:
		return 0
	}
}

// RuneAt returns the index of the rune of a line of text that is drawn at column
// x, or the number of runes if the text ends before it.
func RuneAt(text string, x int) int {
	index, state := 0, -1
	for text != "" {
		var cluster string
		var width int
		cluster, text, width, state = uniseg.FirstGraphemeClusterInString(text, state)
		if x -= width; x < 0 {
			break
		}
		index += utf8.RuneCountInString(cluster)
	}
	return index
}

// Options is a flag set binding clicks to the actions of a command.
//
// A command embeds it with a prefix, sets the actions it supports with
// `set:"mouseActions=…"`, and binds clicks by default with
// `set:"defaultMouseLeft=…"` and the like.
type Options struct {
	Left         string `help:"Action of a left click (${enum})" enum:"${mouseActions}" default:"${defaultMouseLeft}" group:"Mouse Flags" env:"LEFT"`
	LeftDouble   string `help:"Action of a left double click" enum:"${mouseActions}" default:"${defaultMouseLeftDouble}" group:"Mouse Flags" env:"LEFT_DOUBLE"`
	Middle       string `help:"Action of a middle click" enum:"${mouseActions}" default:"${defaultMouseMiddle}" group:"Mouse Flags" env:"MIDDLE"`
	MiddleDouble string `help:"Action of a middle double click" enum:"${mouseActions}" default:"${defaultMouseMiddleDouble}" group:"Mouse Flags" env:"MIDDLE_DOUBLE"`
	Right        string `help:"Action of a right click" enum:"${mouseActions}" default:"${defaultMouseRight}" group:"Mouse Flags" env:"RIGHT"`
	RightDouble  string `help:"Action of a right double click" enum:"${mouseActions}" default:"${defaultMouseRightDouble}" group:"Mouse Flags" env:"RIGHT_DOUBLE"`
}

// actions returns the actions of a single and a double click of a button.
func (o Options) actions(button tea.MouseButton) (single, double string) {
	switch button {
	case tea.MouseLeft:
		return o.Left, o.LeftDouble
	case tea.MouseMiddle:
		return o.Middle, o.MiddleDouble
	case tea.MouseRight:
		return o.Right, o.RightDouble
	default:
		return None, None
	}
}

// Clicks resolves clicks to actions, telling single from double clicks. The
// zero value is ready to use.
type Clicks struct {
	button tea.MouseButton
	target int
	at     time.Time
}

// Resolve returns the action bound to a click of button on target at the given
// time, and whether it is that of a double click. The first click of a double
// click resolves to the single action. If no double action is bound, every click
// resolves to the single one.
func (c *Clicks) Resolve(o Options, button tea.MouseButton, target int, now time.Time) (action string, isDouble bool) {
	single, double := o.actions(button)
	isDouble = double != None &&
		!c.at.IsZero() &&
		c.button == button &&
		c.target == target &&
		now.Sub(c.at) <= doubleClickInterval
	if isDouble {
		c.Reset()
		return double, true
	}
	*c = Clicks{button: button, target: target, at: now}
	return single, false
}

// Reset forgets the last click, so the next one is a single click.
func (c *Clicks) Reset() { *c = Clicks{} }
