package chat

import (
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"unicode"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
)

// target is a command that replies to messages.
type target struct {
	name    string // empty for the only role of a chat
	command []string
	help    string
	// local replies are only shown, and are not a part of the chat.
	local bool
}

// builtin is a command of the chat itself.
type builtin struct {
	name, help string
	run        func(m *model) tea.Cmd
}

func builtins() []builtin {
	return []builtin{
		{"clear", "start over", func(m *model) tea.Cmd {
			m.history = nil
			return nil
		}},
		{"back", "edit the last message", func(m *model) tea.Cmd { return m.back(len(m.history) - 1) }},
		{"retry", "reply to the last message again", func(m *model) tea.Cmd {
			if len(m.history) == 0 {
				return nil
			}
			return m.run()
		}},
		{"quit", "end the chat", func(m *model) tea.Cmd {
			m.quitting = true
			return tea.Quit
		}},
	}
}

// parseTargets reads targets in the form of name=command.
func parseTargets(flag string, values []string, local bool) ([]*target, error) {
	var list []*target
	for _, value := range values {
		name, command, ok := strings.Cut(value, "=")
		if !ok || name == "" || strings.TrimSpace(command) == "" || strings.ContainsFunc(name, unicode.IsSpace) {
			return nil, fmt.Errorf("invalid %s %q, use name=command", flag, value)
		}
		// The shell gets the name as $0, and what follows it in a message as $1.
		list = append(list, &target{name: name, command: []string{"sh", "-c", command, name}, help: oneLine(command), local: local})
	}
	return list, nil
}

// targets returns the roles, starting with the default one, and the commands of
// the user.
func (o Options) targets() (roles, commands []*target, err error) {
	if o.JSON && len(o.Role)+len(o.Slash) > 0 {
		return nil, nil, errors.New("--role and --slash can't be used with --json")
	}
	if roles, err = parseTargets("--role", o.Role, false); err != nil {
		return nil, nil, err
	}
	if commands, err = parseTargets("--slash", o.Slash, true); err != nil {
		return nil, nil, err
	}
	if len(o.Command) > 0 {
		role := &target{command: o.Command, help: oneLine(strings.Join(o.Command, " "))}
		if len(roles) > 0 {
			role.name = filepath.Base(o.Command[0])
		}
		roles = append([]*target{role}, roles...)
	}
	if len(roles) == 0 {
		return nil, nil, errors.New("no command or --role provided, see `gum chat --help`")
	}

	names := map[string]bool{}
	for _, role := range roles {
		if names[prefixRole+role.name] {
			return nil, nil, fmt.Errorf("there is more than one role called %q", role.name)
		}
		names[prefixRole+role.name] = true
	}
	for _, b := range builtins() {
		names[prefixCommand+b.name] = true
	}
	for _, command := range commands {
		if names[prefixCommand+command.name] {
			return nil, nil, fmt.Errorf("there is already a command called %q", command.name)
		}
		names[prefixCommand+command.name] = true
	}
	return roles, commands, nil
}

// modes returns the modes messages can be written in.
func modes(roles, commands []*target) []mode {
	command := mode{
		prefix: prefixCommand,
		key:    key.NewBinding(key.WithKeys(prefixCommand), key.WithHelp(prefixCommand, "command")),
	}
	for _, c := range commands {
		command.suggestions = append(command.suggestions, suggestion{c.name, c.help})
	}
	for _, b := range builtins() {
		command.suggestions = append(command.suggestions, suggestion{b.name, b.help})
	}
	if len(roles) < 2 { //nolint:mnd
		return []mode{command}
	}

	role := mode{
		prefix: prefixRole,
		key:    key.NewBinding(key.WithKeys(prefixRole), key.WithHelp(prefixRole, "role")),
	}
	for _, r := range roles {
		role.suggestions = append(role.suggestions, suggestion{r.name, r.help})
	}
	return []mode{command, role}
}

// find returns the target with the given name, or nil.
func find(list []*target, name string) *target {
	if i := slices.IndexFunc(list, func(t *target) bool { return t.name == name }); i >= 0 {
		return list[i]
	}
	return nil
}

// send handles a message the user submitted in a chat.
func (m *model) send(answer any) tea.Cmd {
	d, ok := answer.(draft)
	if !ok {
		if text, _ := answer.(string); strings.TrimSpace(text) == "" {
			return nil
		}
		return m.sendTo(m.role, answer)
	}

	name, text := d.split()
	if d.prefix == prefixRole {
		role := find(m.roles, name)
		switch {
		case role == nil:
			return m.reject("there is no role %q", name)
		case text == "":
			m.role = role
			return m.ask(m.message(), nil)
		}
		return m.sendTo(role, answer)
	}

	if command := find(m.commands, name); command != nil {
		run := *command
		if text != "" {
			run.command = append(slices.Clone(command.command), text)
		}
		return m.sendTo(&run, answer)
	}
	for _, b := range builtins() {
		if b.name != name {
			continue
		}
		if text != "" {
			return m.reject("/%s takes no arguments", name)
		}
		// Commands that do not ask or run anything leave an empty message.
		return tea.Batch(m.ask(m.message(), nil), b.run(m))
	}
	return m.reject("there is no command %q, type // to start a message with a slash", name)
}

// sendTo adds a message to the conversation and runs its target.
func (m *model) sendTo(to *target, answer any) tea.Cmd {
	m.history = append(m.history, &exchange{step: m.step, answer: answer, to: to})
	return m.run()
}

// reject keeps the message in the field, telling why it can't be sent.
func (m *model) reject(format string, args ...any) tea.Cmd {
	if f, ok := m.field.(*messageField); ok {
		f.fail(fmt.Sprintf(format, args...))
	}
	return nil
}
