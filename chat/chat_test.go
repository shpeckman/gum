package chat

import (
	"context"
	"os/exec"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/alecthomas/kong"
	"github.com/charmbracelet/x/ansi"
)

// wizard asks for a name, a language, features and git, skipping the features
// for Rust.
const wizard = `
in=$(cat)
has() { case $in in *"\"$1\":"*) ;; *) return 1 ;; esac; }
if ! has name; then echo '{"id":"name","message":"Name?","value":"app"}'
elif ! has lang; then echo '{"id":"lang","type":"choose","message":"Language?","options":["Go","Rust"]}'
elif ! has features && ! has git && case $in in *Go*) ;; *) false ;; esac; then
	echo '{"id":"features","type":"choose","limit":0,"options":["a","b","c"]}'
elif ! has git; then echo '{"id":"git","type":"confirm","message":"Git?"}'
else echo '{"done":true,"message":"All set."}'
fi`

// driver runs a model without a terminal.
type driver struct {
	t *testing.T
	m model
}

func start(t *testing.T, script string, flags ...string) *driver {
	t.Helper()
	if _, err := exec.LookPath("sh"); err != nil {
		t.Skip("needs sh")
	}
	var o Options
	parser, err := kong.New(&o, kong.Vars{
		"defaultHeight": "0", "defaultWidth": "0", "defaultAlign": "left", "defaultBorder": "none",
		"defaultBorderForeground": "", "defaultBorderBackground": "", "defaultBackground": "",
		"defaultForeground": "", "defaultMargin": "0 0", "defaultPadding": "0 0",
		"defaultUnderline": "false", "defaultBold": "false", "defaultFaint": "false",
		"defaultItalic": "false", "defaultStrikethrough": "false",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := parser.Parse(append(flags, "--", "sh", "-c", script)); err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	var group sync.WaitGroup
	t.Cleanup(func() {
		cancel()
		group.Wait()
	})
	m, err := o.model(runner{ctx: ctx, group: &group})
	if err != nil {
		t.Fatal(err)
	}
	d := &driver{t: t, m: m}
	d.send(tea.WindowSizeMsg{Width: 60, Height: 24})
	d.send(startMsg{})
	return d
}

func (d *driver) send(msg tea.Msg) {
	tm, _ := d.m.Update(msg)
	d.m = tm.(model)
}

// settle waits for the handler to end.
func (d *driver) settle() {
	for d.m.handler != nil {
		d.send(d.m.handler.wait())
	}
}

func (d *driver) key(code rune, mod ...tea.KeyMod) {
	k := tea.KeyPressMsg{Code: code}
	if len(mod) > 0 {
		k.Mod = mod[0]
	} else if code >= ' ' && code < 0x7f {
		k.Text = string(code)
	}
	d.send(k)
}

func (d *driver) typing(text string) {
	for _, r := range text {
		d.key(r)
	}
}

// enter submits and waits for the handler.
func (d *driver) enter() {
	d.key(tea.KeyEnter)
	d.settle()
}

func (d *driver) back() { d.key('z', tea.ModCtrl) }

func (d *driver) screen() string { return ansi.Strip(d.m.View().Content) }

func (d *driver) want(phase phase, texts ...string) {
	d.t.Helper()
	if d.m.phase != phase {
		d.t.Fatalf("phase is %d, want %d:\n%s", d.m.phase, phase, d.screen())
	}
	for _, text := range texts {
		if !strings.Contains(d.screen(), text) {
			d.t.Fatalf("%q is missing:\n%s", text, d.screen())
		}
	}
}

func (d *driver) answers(want string) {
	d.t.Helper()
	if got := encodeAnswers(d.m.history); got != want {
		d.t.Fatalf("answers are %s, want %s", got, want)
	}
}

func TestWizard(t *testing.T) {
	d := start(t, wizard, "--json")
	d.settle()
	d.want(asking, "Name?", "app")
	d.typing("<1>")
	d.enter()
	d.want(asking, "> app<1>", "Language?", "> Go")
	d.enter()
	d.want(asking, "• a")
	d.key(tea.KeySpace)
	d.key(tea.KeyDown)
	d.key(tea.KeyDown)
	d.typing("x")
	d.enter()
	d.want(asking, "> a, c", "Git?")
	d.typing("n")
	d.settle()
	d.want(finished, "> No", "All set.")
	d.answers(`{"name":"app<1>","lang":"Go","features":["a","c"],"git":false}`)

	// Every step comes back with its answer.
	d.back()
	d.want(asking, "Git?")
	if d.m.field.answer() != false {
		t.Fatal("the answer to git is lost")
	}
	d.back()
	if got := d.m.field.answer(); !reflect.DeepEqual(got, []string{"a", "c"}) {
		t.Fatalf("features are %v", got)
	}
	d.back()
	d.answers(`{"name":"app<1>"}`)

	// Another answer leads to other steps.
	d.key(tea.KeyDown)
	d.enter()
	d.want(asking, "Git?")
	d.enter()
	d.want(finished)
	d.answers(`{"name":"app<1>","lang":"Rust","git":true}`)
	d.key(tea.KeyEnter)
	if !d.m.submitted || !d.m.quitting {
		t.Fatal("the wizard did not finish")
	}
}

func TestPassword(t *testing.T) {
	d := start(t, `case $(cat) in *pw*) echo '{"done":true,"message":"ok"}';; *) echo '{"id":"pw","type":"password"}';; esac`, "--json")
	d.settle()
	d.typing("secret")
	d.enter()
	d.want(finished, "••••••")
	if strings.Contains(d.screen(), "secret") {
		t.Fatalf("the password is visible:\n%s", d.screen())
	}
	d.answers(`{"pw":"secret"}`)
	d.back()
	if strings.Contains(d.screen(), "secret") || d.m.field.answer() != "secret" {
		t.Fatalf("the password is not filled in and hidden:\n%s", d.screen())
	}
}

func TestInvalidSteps(t *testing.T) {
	for output, want := range map[string]string{
		``:                             "printed no step",
		`hello`:                        "invalid step",
		`{"id":"a"} {"id":"b"}`:        "more than one step",
		`{"type":"text"}`:              `no "id"`,
		`{"id":"a","type":"choose"}`:   `no "options"`,
		`{"id":"a","type":"dropdown"}`: "unknown type",
	} {
		d := start(t, "printf %s '"+output+"'", "--json")
		d.settle()
		d.want(failed, want)
	}

	d := start(t, `echo '{"id":"same"}'`, "--json")
	d.settle()
	d.enter()
	d.want(failed, `asked for "same" again`)
	d.back()
	d.want(asking)
}

func TestChat(t *testing.T) {
	d := start(t, `printf '\033[31m[%s]\033[0m' "$(cat)"`, "--no-markdown")
	d.want(asking, "Write a message...")
	d.enter()
	if len(d.m.history) != 0 {
		t.Fatal("an empty message was sent")
	}

	d.typing("hi")
	d.enter()
	d.want(asking, "> hi", "[hi]")
	d.typing("more")
	d.enter()
	want := []message{
		{"user", "", "hi"},
		{"assistant", "", "[hi]"},
		{"user", "", "more"},
		{"assistant", "", "[User: hi\n\nAssistant: [hi]\n\nUser: more]"},
	}
	if got := messages(d.m.history); !reflect.DeepEqual(got, want) {
		t.Fatalf("messages are %q", got)
	}

	d.back()
	d.back()
	if len(d.m.history) != 0 || d.m.field.answer() != "hi" {
		t.Fatalf("not back at the first message:\n%s", d.screen())
	}
	d.back()
	d.want(asking)
}

func TestFailure(t *testing.T) {
	d := start(t, `echo oops >&2; exit 3`)
	d.typing("hi")
	d.enter()
	d.want(failed, "oops", "retry")
	d.enter()
	d.want(failed, "oops")
	d.back()
	if d.m.field.answer() != "hi" {
		t.Fatal("the message is lost")
	}

	d = start(t, "exit 3")
	d.typing("hi")
	d.enter()
	d.want(failed, "exit status 3")

	d = start(t, "true") // does not read its input either
	d.typing("hi")
	d.enter()
	d.want(failed, "no reply")
}

func TestStop(t *testing.T) {
	d := start(t, `printf 'par\303'; sleep 0.2; printf '\251tial'; sleep 60`)
	d.typing("hi")
	d.key(tea.KeyEnter)
	h := d.m.handler
	for !strings.Contains(d.m.last().reply, "tial") {
		if strings.ContainsRune(d.screen(), '\uFFFD') {
			t.Fatal("a split character is visible")
		}
		d.send(h.wait())
	}
	begin := time.Now()
	d.key(tea.KeyEscape)
	d.want(asking, "paré"+"tial")
	<-h.done
	if took := time.Since(begin); took > stopDelay {
		t.Fatalf("stopping took %s", took)
	}

	// A message without a reply is edited instead. Late output is ignored.
	d = start(t, `trap '' TERM; sleep 60 & sleep 60; sleep 60`)
	d.typing("hi")
	d.key(tea.KeyEnter)
	h = d.m.handler
	time.Sleep(100 * time.Millisecond)
	d.key(tea.KeyEscape)
	if len(d.m.history) != 0 || d.m.field.answer() != "hi" {
		t.Fatalf("not back at the message:\n%s", d.screen())
	}
	<-h.done
	d.send(exitMsg{h})
	d.want(asking)
}

func TestLayout(t *testing.T) {
	d := start(t, `cat; seq 1 50; printf '\n\033]0;title\007%080d' 7`, "--header=Head", "--padding=1 2", "--mouse")
	d.typing("hi")
	d.enter()
	d.typing("again")
	d.enter()
	for _, size := range [][2]int{{60, 24}, {20, 10}, {8, 6}, {60, 24}} {
		d.send(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
		lines := strings.Split(d.screen(), "\n")
		if len(lines) > size[1] && size[1] > 6 {
			t.Errorf("%v: %d lines", size, len(lines))
		}
		for _, line := range lines {
			if size[0] > 8 && ansi.StringWidth(line) > size[0] {
				t.Errorf("%v: too wide: %q", size, line)
			}
		}
	}

	if !d.m.view.AtBottom() {
		t.Fatal("not at the end")
	}
	d.send(tea.MouseWheelMsg{Button: tea.MouseWheelUp, X: 3, Y: 4})
	if d.m.view.AtBottom() {
		t.Fatal("the wheel does not scroll")
	}
	for range 60 {
		d.key(tea.KeyPgUp)
	}
	d.want(asking, "Head", "> hi")
	y := 0
	for i, line := range strings.Split(d.screen(), "\n") {
		if strings.Contains(line, "> hi") {
			y = i
		}
	}
	click := tea.MouseClickMsg{Button: tea.MouseLeft, X: 5, Y: y}
	d.send(click)
	if len(d.m.history) != 2 {
		t.Fatal("a single click went back")
	}
	d.send(click)
	if len(d.m.history) != 0 || d.m.field.answer() != "hi" {
		t.Fatal("a double click did not go back")
	}
}

func TestClickFields(t *testing.T) {
	d := start(t, wizard, "--json", "--mouse")
	d.settle()
	d.enter()
	find := func(text string) tea.MouseClickMsg {
		t.Helper()
		for y, line := range strings.Split(d.screen(), "\n") {
			if x := strings.Index(line, text); x >= 0 {
				return tea.MouseClickMsg{Button: tea.MouseLeft, X: x, Y: y}
			}
		}
		t.Fatalf("%q is missing:\n%s", text, d.screen())
		return tea.MouseClickMsg{}
	}
	d.send(find("Go"))
	d.send(find("Go"))
	d.settle()
	d.send(find("• b"))
	d.enter()
	d.send(find("No"))
	d.settle()
	d.want(finished)
	d.answers(`{"name":"app","lang":"Go","features":["b"],"git":false}`)
}
