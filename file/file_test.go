package file

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"charm.land/bubbles/v2/filepicker"
	"charm.land/bubbles/v2/help"
	tea "charm.land/bubbletea/v2"
	"charm.land/gum/v2/mouse"
	"github.com/charmbracelet/x/ansi"
)

func newModel(t *testing.T) model {
	t.Helper()
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "a"), 0o755); err != nil {
		t.Fatal(err)
	}
	for i := range 9 {
		if err := os.WriteFile(filepath.Join(dir, fmt.Sprintf("f%d", i)), nil, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	fp := filepicker.New()
	fp.CurrentDirectory, fp.Path = dir, dir
	fp.AutoHeight, fp.FileAllowed = false, true
	m := model{
		filepicker: fp, header: "Pick:", padding: []int{1, 0, 0, 2},
		showHelp: true, help: help.New(), keymap: defaultKeymap(), mouse: true,
		mouseBindings: mouse.Options{
			Left: mouse.Focus, LeftDouble: mouse.Submit,
			Middle: mouse.None, MiddleDouble: mouse.None,
			Right: actionBack, RightDouble: mouse.None,
		},
	}
	return run(update(m, tea.WindowSizeMsg{Width: 80, Height: 9}), m.Init())
}

func update(m model, msg tea.Msg) model {
	tm, cmd := m.Update(msg)
	return run(tm.(model), cmd)
}

// run applies the message of a command, such as a directory that was read.
func run(m model, cmd tea.Cmd) model {
	if cmd == nil {
		return m
	}
	msg := cmd()
	if _, ok := msg.(tea.QuitMsg); ok {
		return m
	}
	tm, _ := m.Update(msg)
	return tm.(model)
}

func click(m model, button tea.MouseButton, y int) model {
	tm, cmd := m.click(tea.Mouse{X: 5, Y: y, Button: button}, time.Unix(1, 0))
	return run(tm.(model), cmd)
}

func screen(m model) []string {
	return strings.Split(ansi.Strip(m.View().Content), "\n")
}

// focused returns the last word of the line with the cursor.
func focused(m model) string {
	for _, line := range screen(m) {
		if strings.HasPrefix(strings.TrimSpace(line), ">") {
			fields := strings.Fields(line)
			return fields[len(fields)-1]
		}
	}
	return ""
}

func TestClick(t *testing.T) {
	m := newModel(t)
	root := m.filepicker.CurrentDirectory
	if got := len(screen(m)); got > 9 {
		t.Errorf("expected the view to fit 9 rows, got %d", got)
	}

	// The first file is below the padding and the header.
	if got := focused(click(m, tea.MouseLeft, 4)); got != "f1" {
		t.Errorf("expected f1, got %q", got)
	}
	if got := focused(click(m, tea.MouseLeft, 1)); got != "a" {
		t.Errorf("expected the header to be ignored, got %q", got)
	}

	scrolled := update(update(m, tea.MouseWheelMsg{Button: tea.MouseWheelDown}), tea.MouseWheelMsg{Button: tea.MouseWheelDown})
	if got := focused(scrolled); got != "f5" {
		t.Errorf("expected f5 after scrolling, got %q", got)
	}
	line := strings.Fields(screen(scrolled)[2])
	scrolled = click(click(scrolled, tea.MouseLeft, 2), tea.MouseLeft, 2)
	if got, expect := scrolled.selectedPath, filepath.Join(root, line[len(line)-1]); got != expect {
		t.Errorf("expected %q to be picked, got %q", expect, got)
	}

	inside := click(click(m, tea.MouseLeft, 2), tea.MouseLeft, 2)
	if got := inside.filepicker.CurrentDirectory; got != filepath.Join(root, "a") {
		t.Errorf("expected a double click to open the directory, got %q", got)
	}
	inside = click(click(inside, tea.MouseLeft, 3), tea.MouseLeft, 3)
	if inside.selectedPath != "" {
		t.Errorf("expected nothing to pick in an empty directory, got %q", inside.selectedPath)
	}
	if got := click(inside, tea.MouseRight, 3).filepicker.CurrentDirectory; got != root {
		t.Errorf("expected a right click to go back, got %q", got)
	}
}
