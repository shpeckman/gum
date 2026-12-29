// Package graph provides an interface to pick commits from a Git history graph.
package graph

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"

	"charm.land/bubbles/v2/help"
	tea "charm.land/bubbletea/v2"
	"charm.land/gum/v2/internal/exit"
	"charm.land/gum/v2/internal/timeout"
	"charm.land/gum/v2/internal/tty"
	"charm.land/gum/v2/style"
	"charm.land/lipgloss/v2"
)

var fieldFormats = map[string]string{
	"hash":      "%h",
	"timestamp": "%ad",
	"author":    "%an",
	"refs":      "%D",
	"message":   "%s",
}

// Run provides a shell script interface for picking a commit or commit range.
func (o Options) Run() error {
	var commits []commit
	var rows []row
	var fields []string
	if useJSONInput(o.Revisions) {
		var err error
		commits, err = readInput(o.Revisions)
		if err != nil {
			return err
		}
		fields = []string{"message"}
		rows = buildRows(commits, o.Color)
	} else {
		if o.MaxCount < 0 {
			return errors.New("max count cannot be negative")
		}
		var err error
		var format string
		fields, format, err = logFormat(o.Fields)
		if err != nil {
			return err
		}
		output, err := o.gitLog(format)
		if err != nil {
			return err
		}
		commits, err = parseGitLog(output, fields, o.Timestamp == "relative", time.Now())
		if err != nil {
			return err
		}
		rows = buildRows(commits, o.Color)
		rows = withSubjects(rows, commits, fields)
		fields = withoutField(fields, "message")
	}

	top, right, bottom, left := style.ParsePadding(o.Padding)
	m := model{
		commits:       commits,
		rows:          rows,
		maxHeight:     o.Height,
		padding:       []int{top, right, bottom, left},
		cursor:        o.Cursor,
		header:        o.Header,
		showHelp:      o.ShowHelp,
		help:          help.New(),
		keymap:        defaultKeymap(),
		anchor:        -1,
		mouse:         o.Mouse,
		mouseBindings: o.MouseBindings,
		cursorStyle:   o.CursorStyle.ToLipgloss(),
		headerStyle:   o.HeaderStyle.ToLipgloss(),
		messageStyle:  o.MessageStyle.ToLipgloss(),
		fieldStyles:   fieldStyles(o, fields),
	}
	m.moveTo(0)

	ctx, cancel := timeout.Context(o.Timeout)
	defer cancel()

	tm, err := tea.NewProgram(
		m,
		tea.WithOutput(os.Stderr),
		tea.WithContext(ctx),
	).Run()
	if err != nil {
		return fmt.Errorf("unable to pick selection: %w", err)
	}
	m = tm.(model)
	if !m.submitted {
		if o.QuietEmpty {
			return exit.ErrExit(1) //nolint:wrapcheck
		}
		return errors.New("nothing selected")
	}

	hash := m.commits[m.index].hash
	if m.anchor >= 0 {
		hash = m.commits[m.anchor].hash + ".." + hash
	}
	tty.Println(hash)
	return nil
}

func logFormat(value string) ([]string, string, error) {
	parts := strings.Split(value, ",")
	fields := make([]string, 0, len(parts))
	placeholders := []string{"%H", "%P"}
	seen := make(map[string]bool, len(parts))
	for _, part := range parts {
		field := strings.TrimSpace(part)
		format, ok := fieldFormats[field]
		if !ok {
			return nil, "", fmt.Errorf("unknown commit field %q", field)
		}
		if seen[field] {
			return nil, "", fmt.Errorf("duplicate commit field %q", field)
		}
		seen[field] = true
		fields = append(fields, field)
		placeholders = append(placeholders, format)
	}
	if len(fields) == 0 {
		return nil, "", errors.New("at least one commit field is required")
	}
	return fields, "%x00" + strings.Join(placeholders, "%x00"), nil
}

func (o Options) gitLog(format string) (string, error) {
	args := []string{}
	if o.Directory != "" {
		args = append(args, "-C", o.Directory)
	}
	args = append(args, "log")
	if o.Timestamp == "relative" {
		format = strings.Replace(format, "%ad", "%at", 1)
	} else {
		args = append(args, "--date=format:"+o.Timestamp)
	}
	switch o.Order {
	case "topo":
		args = append(args, "--topo-order")
	case "date":
		args = append(args, "--date-order")
	case "author-date":
		args = append(args, "--author-date-order")
	}
	if o.All {
		args = append(args, "--all")
	}
	if o.MaxCount > 0 {
		args = append(args, fmt.Sprintf("--max-count=%d", o.MaxCount))
	}
	args = append(args, "--pretty=format:"+format)
	args = append(args, o.Revisions...)

	command := exec.Command("git", args...) //nolint:gosec
	output, err := command.CombinedOutput()
	if err != nil {
		message := strings.TrimSpace(string(output))
		if message != "" {
			return "", errors.New(message) //nolint:wrapcheck
		}
		return "", fmt.Errorf("git log: %w", err)
	}
	return string(output), nil
}

func withoutField(fields []string, remove string) []string {
	result := make([]string, 0, len(fields))
	for _, field := range fields {
		if field != remove {
			result = append(result, field)
		}
	}
	return result
}

func fieldStyles(o Options, fields []string) []lipgloss.Style {
	styles := make(map[string]lipgloss.Style, len(fields))
	styles["hash"] = o.HashStyle.ToLipgloss()
	styles["timestamp"] = o.TimestampStyle.ToLipgloss()
	styles["author"] = o.AuthorStyle.ToLipgloss()
	styles["refs"] = o.RefsStyle.ToLipgloss()
	styles["message"] = o.MessageStyle.ToLipgloss()
	ordered := make([]lipgloss.Style, len(fields))
	for i, field := range fields {
		ordered[i] = styles[field]
	}
	return ordered
}
