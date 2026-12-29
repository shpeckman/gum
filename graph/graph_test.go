package graph

import (
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"charm.land/bubbles/v2/help"
	tea "charm.land/bubbletea/v2"
	"charm.land/gum/v2/mouse"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

const sampleLog = "\x00aaaa\x00bbbb cccc\x00a\x00merge\n" +
	"\x00bbbb\x00cccc\x00b\x00side\n" +
	"\x00cccc\x00\x00c\x00base\n"

func newModel(height int) model {
	commits, err := parseGitLog(sampleLog, []string{"hash", "message"}, false, time.Now())
	if err != nil {
		panic(err)
	}
	rows := buildRows(commits, false)
	m := model{
		commits:     commits,
		rows:        rows,
		maxHeight:   height,
		padding:     []int{0, 0, 0, 0},
		cursor:      "> ",
		help:        help.New(),
		keymap:      defaultKeymap(),
		anchor:      -1,
		fieldStyles: make([]lipgloss.Style, 2),
	}
	m.moveTo(0)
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

func TestParseGitLog(t *testing.T) {
	commits, err := parseGitLog(sampleLog, []string{"hash", "message"}, false, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if got, want := len(commits), 3; got != want {
		t.Fatalf("expected %d commits, got %d", want, got)
	}
	if got, want := commits[1].hash, "bbbb"; got != want {
		t.Errorf("expected hash %q, got %q", want, got)
	}
	if got, want := len(commits[0].parents), 2; got != want {
		t.Errorf("expected %d merge parents, got %d", want, got)
	}
}

func TestParseGitLogMalformedRecords(t *testing.T) {
	for _, input := range []string{
		"not a record",
		"\x00aaaa\x00missing fields\n",
		"\x00\x00\x00a\x00message\n",
	} {
		if _, err := parseGitLog(input, []string{"hash", "message"}, false, time.Now()); err == nil {
			t.Errorf("expected %q to fail", input)
		}
	}
}

func TestLogFormat(t *testing.T) {
	fields, format, err := logFormat("message, hash")
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(fields, []string{"message", "hash"}) {
		t.Errorf("unexpected fields: %q", fields)
	}
	if want := "%x00%H%x00%P%x00%s%x00%h"; format != want {
		t.Errorf("expected %q, got %q", want, format)
	}
	for _, value := range []string{"", "body", "hash,hash", "hash,"} {
		if _, _, err := logFormat(value); err == nil {
			t.Errorf("expected %q to fail", value)
		}
	}
}

func TestKeys(t *testing.T) {
	for name, tt := range map[string]struct {
		keys      []rune
		index     int
		anchor    int
		submitted bool
	}{
		"down":              {keys: []rune{'j'}, index: 1, anchor: -1},
		"up clamps":         {keys: []rune{'k'}, index: 0, anchor: -1},
		"end":               {keys: []rune{'G'}, index: 2, anchor: -1},
		"home":              {keys: []rune{'G', 'g'}, index: 0, anchor: -1},
		"range":             {keys: []rune{'v', 'j'}, index: 1, anchor: 0},
		"range moves start": {keys: []rune{'v', 'j', 'v'}, index: 1, anchor: 1},
		"range toggles off": {keys: []rune{'v', 'j', 'v', 'v'}, index: 1, anchor: -1},
		"submit range":      {keys: []rune{'v', 'j', tea.KeyEnter}, index: 1, anchor: 0, submitted: true},
	} {
		t.Run(name, func(t *testing.T) {
			m := press(newModel(10), tt.keys...)
			if m.index != tt.index || m.anchor != tt.anchor || m.submitted != tt.submitted {
				t.Errorf("expected index %d, anchor %d, submitted %v; got %d, %d, %v", tt.index, tt.anchor, tt.submitted, m.index, m.anchor, m.submitted)
			}
		})
	}
}

func screen(m tea.Model) string {
	lines := strings.Split(ansi.Strip(m.View().Content), "\n")
	for i, line := range lines {
		lines[i] = strings.TrimRight(line, " ")
	}
	return strings.Join(lines, "\n")
}

func TestView(t *testing.T) {
	m := newModel(3)
	m = press(m, 'j')
	want := "  ○    a  merge\n  ├─╮\n> ● │  b  side"
	if got := screen(m); got != want {
		t.Errorf("expected:\n%s\ngot:\n%s", want, got)
	}

	tm, _ := m.Update(tea.WindowSizeMsg{Width: 10, Height: 3})
	want = "  ○    a …\n  ├─╮\n> ● │  b …"
	if got := screen(tm); got != want {
		t.Errorf("expected:\n%s\ngot:\n%s", want, got)
	}
}

func TestScroll(t *testing.T) {
	m := newModel(2)
	for i, tt := range []struct {
		button tea.MouseButton
		offset int
		index  int
	}{
		{tea.MouseWheelUp, 0, 0},
		{tea.MouseWheelDown, 3, 2},
		{tea.MouseWheelDown, 3, 2},
		{tea.MouseWheelUp, 0, 0},
	} {
		tm, _ := m.Update(tea.MouseWheelMsg{Button: tt.button})
		m = tm.(model)
		if m.offset != tt.offset || m.index != tt.index {
			t.Errorf("step %d: expected offset %d and index %d, got %d and %d", i, tt.offset, tt.index, m.offset, m.index)
		}
	}
}

func TestClick(t *testing.T) {
	m := newModel(5)
	m.header = "Pick:"
	m.mouseBindings = mouse.Options{Left: mouse.Focus, LeftDouble: mouse.Submit, Right: mouse.Quit}
	left := func(row int) tea.Mouse { return tea.Mouse{Y: row + 1, Button: tea.MouseLeft} }
	now := time.Now()

	m.click(left(1), now)
	if m.index != 0 {
		t.Error("connector click should not move selection")
	}
	m.click(left(2), now)
	if m.index != 1 {
		t.Errorf("expected commit 1, got %d", m.index)
	}
	m.click(left(2), now)
	if !m.submitted {
		t.Error("expected double click to submit")
	}
}

func TestMouseMode(t *testing.T) {
	m := newModel(10)
	if v := m.View(); v.AltScreen || v.MouseMode != tea.MouseModeNone {
		t.Error("expected inline view without mouse")
	}
	m.mouse = true
	if v := m.View(); !v.AltScreen || v.MouseMode != tea.MouseModeCellMotion {
		t.Error("expected full-screen view with mouse")
	}
}

func TestGitLogMergeRepository(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not installed")
	}
	dir := t.TempDir()
	git := func(args ...string) {
		t.Helper()
		command := exec.Command("git", args...)
		command.Dir = dir
		command.Env = append(os.Environ(),
			"GIT_AUTHOR_NAME=Test", "GIT_AUTHOR_EMAIL=test@example.com",
			"GIT_COMMITTER_NAME=Test", "GIT_COMMITTER_EMAIL=test@example.com",
		)
		if output, err := command.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %s", args, output)
		}
	}
	git("init", "--quiet")
	git("checkout", "--quiet", "-b", "main")
	if err := os.WriteFile(filepath.Join(dir, "file"), []byte("base\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	git("add", "file")
	git("commit", "--quiet", "-m", "base")
	git("checkout", "--quiet", "-b", "side")
	if err := os.WriteFile(filepath.Join(dir, "side"), []byte("side\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	git("add", "side")
	git("commit", "--quiet", "-m", "side")
	git("checkout", "--quiet", "main")
	if err := os.WriteFile(filepath.Join(dir, "main"), []byte("main\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	git("add", "main")
	git("commit", "--quiet", "-m", "main")
	git("merge", "--quiet", "--no-ff", "side", "-m", "merge")

	output, err := (Options{Directory: dir, Order: "topo", Timestamp: "%Y"}).gitLog("%x00%H%x00%P%x00%h%x00%s")
	if err != nil {
		t.Fatal(err)
	}
	commits, err := parseGitLog(output, []string{"hash", "message"}, false, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if commits[0].fields[1] != "merge" {
		t.Errorf("expected newest commit to be merge, got %q", commits[0].fields)
	}
	rows := withSubjects(buildRows(commits, false), commits, []string{"hash", "message"})
	if got, want := len(commits), 4; got != want {
		t.Fatalf("expected %d commits, got %d\n%s", want, got, output)
	}
	if len(rows) <= len(commits) {
		t.Errorf("expected merge connector rows in %q", output)
	}
	if !strings.HasPrefix(rows[0].graph, "○") {
		t.Errorf("expected merge node ○, got %q", rows[0].graph)
	}
	if rows[1].label != "merge" {
		t.Errorf("expected merge subject on connector row, got %+v", rows[1])
	}
}
