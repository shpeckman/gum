package chat

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// Types of steps.
const (
	typeText     = "text"
	typePassword = "password"
	typeChoose   = "choose"
	typeConfirm  = "confirm"
	typeFile     = "file"
	typeNote     = "note"
)

// step is something the user is asked for. Handlers of wizards print one as
// JSON.
type step struct {
	ID          string   `json:"id"`
	Type        string   `json:"type"`
	Message     string   `json:"message"`
	Description string   `json:"description"`
	Error       string   `json:"error"` // why the last answer is rejected
	Placeholder string   `json:"placeholder"`
	Value       any      `json:"value"` // initial answer
	Options     []string `json:"options"`
	Limit       *int     `json:"limit"` // choose: 1 if missing, no limit if 0
	Affirmative string   `json:"affirmative"`
	Negative    string   `json:"negative"`
	Path        string   `json:"path"`      // file: directory to start in
	Directory   bool     `json:"directory"` // file: pick a directory
	Done        bool     `json:"done"`
}

// parseStep reads the step a handler printed.
func parseStep(output string) (step, error) {
	var s step
	if strings.TrimSpace(output) == "" {
		return s, errors.New("the command printed no step")
	}
	decoder := json.NewDecoder(strings.NewReader(output))
	if err := decoder.Decode(&s); err != nil {
		return s, fmt.Errorf("the command printed an invalid step: %w", err)
	}
	if _, err := decoder.Token(); !errors.Is(err, io.EOF) {
		return s, errors.New("the command printed more than one step")
	}

	s.Message = strings.TrimSpace(clean(s.Message))
	s.Description = strings.TrimSpace(clean(s.Description))
	s.Error = strings.TrimSpace(clean(s.Error))
	if s.Done {
		return s, nil
	}
	if s.ID == "" {
		return s, errors.New(`the step has no "id"`)
	}
	if s.Type == "" {
		s.Type = typeText
	}
	if s.Affirmative == "" {
		s.Affirmative = "Yes"
	}
	if s.Negative == "" {
		s.Negative = "No"
	}
	switch s.Type {
	case typeText, typePassword, typeConfirm:
	case typeChoose:
		if len(s.Options) == 0 {
			return s, fmt.Errorf(`step %q has no "options"`, s.ID)
		}
	case typeNote:
		if s.Message == "" && s.Description == "" {
			return s, fmt.Errorf(`step %q has no "message"`, s.ID)
		}
	case typeFile:
		path, err := filepath.Abs(s.Path)
		if err != nil {
			return s, fmt.Errorf("step %q has an invalid path: %w", s.ID, err)
		}
		if info, err := os.Stat(path); err != nil || !info.IsDir() {
			return s, fmt.Errorf("step %q starts in %q, which is not a directory", s.ID, clean(s.Path))
		}
		s.Path = path
	default:
		return s, fmt.Errorf("step %q has an unknown type: %q", s.ID, s.Type)
	}
	return s, nil
}

// limit returns how many options can be chosen.
func (s step) limit() int {
	switch {
	case s.Limit == nil:
		return 1
	case *s.Limit < 1:
		return len(s.Options)
	default:
		return *s.Limit
	}
}

// multiple returns whether the answer is a list.
func (s step) multiple() bool { return s.Limit != nil && *s.Limit != 1 }

// accepts returns whether an answer to another step can be the initial one here.
func (s step) accepts(other step) bool {
	return s.Type == other.Type && s.multiple() == other.multiple()
}

// display returns an answer to the step the way the conversation shows it.
func (s step) display(answer any) string {
	switch answer := answer.(type) {
	case bool:
		if answer {
			return oneLine(s.Affirmative)
		}
		return oneLine(s.Negative)
	case []string:
		if len(answer) == 0 {
			return "none"
		}
		return oneLine(strings.Join(answer, ", "))
	case draft:
		return clean(answer.text)
	case string:
		if s.Type == typePassword {
			return strings.Repeat("•", len([]rune(answer)))
		}
		return clean(answer)
	default:
		return ""
	}
}

// oneLine returns the text without line breaks.
func oneLine(s string) string {
	return strings.Join(strings.Fields(clean(s)), " ")
}

// exchange is a step the user answered. In a chat, the handler replied to it.
type exchange struct {
	step     step
	answer   any // a string, a draft, a []string or a bool, depending on the step
	to       *target
	reply    string
	complete bool // the reply is not being streamed

	// lines caches the exchange as it is displayed at the given width.
	lines   []string
	answers [2]int // range of the lines that show the answer
	width   int
}

// encode returns a value as JSON on a single line.
func encode(value any) string {
	var b bytes.Buffer
	encoder := json.NewEncoder(&b)
	encoder.SetEscapeHTML(false)
	_ = encoder.Encode(value) // strings, lists of them and bools always encode
	return strings.TrimSuffix(b.String(), "\n")
}

// encodeAnswers returns the answers as a JSON object, in the order they were
// given.
func encodeAnswers(history []*exchange) string {
	fields := make([]string, 0, len(history))
	for _, e := range history {
		fields = append(fields, encode(e.step.ID)+":"+encode(e.answer))
	}
	return "{" + strings.Join(fields, ",") + "}"
}

// message is a part of a chat.
type message struct {
	Role    string `json:"role"`
	Name    string `json:"name,omitempty"` // of the role that replied
	Content string `json:"content"`
}

// text returns the message of the user, without the name it starts with in some
// modes.
func (e *exchange) text() string {
	if d, ok := e.answer.(draft); ok {
		_, text := d.split()
		return text
	}
	text, _ := e.answer.(string)
	return text
}

// messages returns the parts of a chat, leaving out local commands.
func messages(history []*exchange) []message {
	list := make([]message, 0, 2*len(history)) //nolint:mnd
	for _, e := range history {
		if e.to.local {
			continue
		}
		list = append(list, message{Role: "user", Content: e.text()})
		if e.reply != "" {
			list = append(list, message{Role: "assistant", Name: e.to.name, Content: e.reply})
		}
	}
	return list
}

// transcript returns a chat as text.
func transcript(history []*exchange) string {
	labels := map[string]string{"user": "User", "assistant": "Assistant"}
	var parts []string
	for _, m := range messages(history) {
		label := labels[m.Role]
		if m.Name != "" {
			label = m.Name
		}
		parts = append(parts, label+": "+m.Content)
	}
	return strings.Join(parts, "\n\n")
}

// chatInput returns what the handler of a chat reads. A first message is passed
// as is, so that any command that reads a prompt works.
func chatInput(history []*exchange) string {
	if list := messages(history); len(list) == 1 && !history[len(history)-1].to.local {
		return list[0].Content + "\n"
	}
	return transcript(history) + "\n"
}

// wizardInput returns what the handler of a wizard reads.
func wizardInput(history []*exchange) string {
	return `{"answers":` + encodeAnswers(history) + "}\n"
}
