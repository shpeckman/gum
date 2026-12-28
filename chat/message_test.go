package chat

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

func startRoles(t *testing.T) *driver {
	t.Helper()
	return start(t, `printf 'one(%s)' "$(cat)"`, "--no-markdown",
		"--role", `two=printf 'two(%s)' "$(cat)"`, "--role", `three=cat, really`,
		"--slash", `save=printf 'saved %s: ' "$1"; cat`, "--slash", "quiet=true")
}

func TestRoles(t *testing.T) {
	d := startRoles(t)
	d.want(asking, "Message sh...")
	d.typing("@")
	d.want(asking, "@", "> sh", "two", "cat, really", "cancel")
	d.typing("tw")
	d.key(tea.KeyTab)
	d.typing("hi")
	d.enter()
	d.want(asking, "@two hi", "two(hi)", "Message sh...")

	// Later messages go to the default role again, which reads who said what.
	d.typing("more")
	d.enter()
	d.want(asking, "one(User: hi", "two: two(hi)", "User: more)")
	if got := messages(d.m.history)[1]; got != (message{"assistant", "two", "two(hi)"}) {
		t.Fatalf("message is %q", got)
	}

	// A name alone selects the role, going back selects that of the message.
	d.typing("@two")
	d.key(tea.KeyEnter)
	d.want(asking, "Message two...")
	d.back()
	if d.m.role != d.m.roles[0] || d.m.field.answer() != "more" {
		t.Fatalf("not back at the message:\n%s", d.screen())
	}
	d.key(tea.KeyEnter)
	d.settle()
	d.back()
	d.back()
	if got := d.m.field.answer(); got != (draft{"@", "two hi"}) {
		t.Fatalf("answer is %q", got)
	}
}

func TestCommands(t *testing.T) {
	d := startRoles(t)
	d.typing("hi")
	d.enter()
	d.typing("/save a b")
	d.enter()
	d.want(asking, "/save a b", "saved a b: User: hi", "sh: one(hi)")
	d.typing("/quiet")
	d.enter()
	d.want(asking, "/quiet")
	if got := len(messages(d.m.history)); got != 2 {
		t.Fatalf("commands are in the chat: %d messages", got)
	}

	d.typing("/nope x")
	d.key(tea.KeyEnter)
	d.want(asking, "/nope x", `no command "nope"`)
	for range 5 {
		d.key(tea.KeyBackspace)
	}
	d.want(asking, "/n")
	d.key(tea.KeyBackspace)
	d.typing("clear now")
	d.key(tea.KeyEnter)
	d.want(asking, "takes no arguments")
	d.key(tea.KeyEscape)
	d.want(asking, "> clear now", "quit")

	d.m.ask(d.m.message(), nil)
	d.typing("/ba")
	d.key(tea.KeyEnter)
	if got := d.m.field.answer(); got != (draft{"/", "quiet"}) {
		t.Fatalf("answer is %q", got)
	}
	d.m.ask(d.m.message(), nil)
	d.typing("/retry")
	d.enter()
	d.want(asking, "saved a b")
	d.typing("/clear")
	d.key(tea.KeyEnter)
	if len(d.m.history) != 0 || d.m.field.answer() != "" {
		t.Fatalf("not cleared:\n%s", d.screen())
	}
	d.typing("/")
	d.key(tea.KeyEnter)
	d.want(asking, "clear")
	d.typing("quit")
	d.key(tea.KeyEnter)
	if !d.m.quitting {
		t.Fatal("did not quit")
	}
}

func TestModeKeys(t *testing.T) {
	d := startRoles(t)
	d.typing("//x")
	if got := d.m.field.answer(); got != "/x" {
		t.Fatalf("answer is %q", got)
	}
	d.typing(" @a/b")
	if got := d.m.field.answer(); got != "/x @a/b" {
		t.Fatalf("answer is %q", got)
	}

	d.m.ask(d.m.message(), nil)
	d.typing("@")
	d.key(tea.KeyBackspace)
	if got := d.m.field.answer(); got != "" {
		t.Fatalf("answer is %q", got)
	}

	// More suggestions than there is room for follow the selected one.
	d.typing("/")
	d.key(tea.KeyUp)
	d.want(asking, "> quit")
	if strings.Contains(d.screen(), "save") {
		t.Fatalf("too many suggestions:\n%s", d.screen())
	}
	for y, line := range strings.Split(d.screen(), "\n") {
		if strings.Contains(line, "retry") {
			d.send(tea.MouseClickMsg{Button: tea.MouseLeft, X: 3, Y: y})
			break
		}
	}
	if got := d.m.field.answer(); got != (draft{"/", "retry "}) {
		t.Fatalf("answer is %q", got)
	}

	// An at sign is only special if there is a choice.
	d = start(t, "cat")
	d.typing("@you")
	if got := d.m.field.answer(); got != "@you" {
		t.Fatalf("answer is %q", got)
	}
}

func TestInvalidTargets(t *testing.T) {
	for want, o := range map[string]Options{
		"no command":            {},
		"name=command":          {Role: []string{"claude"}},
		"use name=command":      {Role: []string{"a b=cat"}},
		"more than one role":    {Command: []string{"/bin/cat"}, Role: []string{"cat=cat"}},
		"already a command":     {Command: []string{"cat"}, Slash: []string{"clear=true"}},
		"can't be used with --": {Command: []string{"cat"}, JSON: true, Slash: []string{"x=true"}},
	} {
		if _, _, err := o.targets(); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("error is %v, want %q", err, want)
		}
	}
}
