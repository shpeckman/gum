package chat

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

func TestRejectedAnswer(t *testing.T) {
	d := start(t, `case $(cat) in
*taken*) echo '{"id": "name", "message": "Name?", "error": "Already exists"}' ;;
*name*) echo '{"done": true}' ;;
*) echo '{"id": "name", "message": "Name?"}' ;;
esac`, "--json")
	d.settle()
	d.typing("taken")
	d.enter()
	d.want(asking, "Name?", "taken", "Already exists")
	if got := d.m.field.answer(); got != "taken" {
		t.Errorf("prefilled with %v", got)
	}
	if len(d.m.history) != 0 {
		t.Errorf("the rejected answer is still in the history")
	}
	// Rejecting it again works too.
	d.enter()
	d.want(asking, "Already exists")
	for range 5 {
		d.key(tea.KeyBackspace)
	}
	d.typing("free")
	d.enter()
	d.answers(`{"name":"free"}`)
}

func TestNote(t *testing.T) {
	d := start(t, `case $(cat) in
*name*) echo '{"done": true}' ;;
*intro*) echo '{"id": "name", "message": "Name?", "description": "Any will do"}' ;;
*) echo '{"id": "intro", "type": "note", "message": "Welcome", "description": "Some text"}' ;;
esac`, "--json")
	d.settle()
	d.want(asking, "Welcome", "Some text", "continue")
	d.enter()
	d.want(asking, "Welcome", "Name?", "Any will do")
	d.back()
	d.want(asking, "Welcome", "continue")
	d.enter()
	d.typing("gum")
	d.enter()
	d.answers(`{"intro":true,"name":"gum"}`)
}

func TestSearch(t *testing.T) {
	d := start(t, `case $(cat) in
*fruit*) echo '{"done": true}' ;;
*) echo '{"id": "fruit", "type": "choose", "limit": 0, "options": ["Apple", "Banana", "Cherry", "Blueberry"]}' ;;
esac`, "--json")
	d.settle()
	d.typing("x") // selects Apple
	d.typing("/")
	d.typing("BERRY")
	if s := d.screen(); strings.Contains(s, "Apple") || !strings.Contains(s, "Blueberry") {
		t.Errorf("wrong matches:\n%s", s)
	}
	d.key(tea.KeyTab)
	d.typing("zz")
	d.want(asking, "no matches")
	d.enter()
	d.want(asking, "no matches")
	d.key(tea.KeyEscape)
	d.want(asking, "Apple", "Banana", "Blueberry")
	d.enter()
	d.answers(`{"fruit":["Apple","Blueberry"]}`)
}

func TestFile(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "sub", "deep"), 0o750); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"a.txt", ".hidden", "sub/b.txt"} {
		if err := os.WriteFile(filepath.Join(dir, name), nil, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	script := func(fields string) string {
		return `case $(cat) in
*file*) echo '{"done": true}' ;;
*) echo '{"id": "file", "type": "file", "path": "` + dir + `"` + fields + `}' ;;
esac`
	}

	d := start(t, script(""), "--json")
	d.settle()
	d.want(asking, "sub/", "a.txt")
	if strings.Contains(d.screen(), ".hidden") {
		t.Error("shows hidden files")
	}
	d.typing(".")
	d.want(asking, ".hidden")
	d.enter() // opens sub
	d.want(asking, "deep/", "b.txt")
	d.key(tea.KeyLeft)
	d.want(asking, "a.txt")
	d.key(tea.KeyRight)
	d.key(tea.KeyDown)
	d.enter()
	d.answers(`{"file":"` + filepath.Join(dir, "sub", "b.txt") + `"}`)

	d = start(t, script(`, "directory": true`), "--json")
	d.settle()
	if strings.Contains(d.screen(), "a.txt") {
		t.Error("shows files when asking for a directory")
	}
	d.key(tea.KeyDown)
	d.enter()
	d.answers(`{"file":"` + filepath.Join(dir, "sub") + `"}`)

	d = start(t, script(`, "value": "sub/b.txt"`), "--json")
	d.settle()
	if got := d.m.field.answer(); got != filepath.Join(dir, "sub", "b.txt") {
		t.Errorf("prefilled with %v", got)
	}
}
