package chat

import (
	"context"
	"errors"
	"fmt"
	"os"
	"sync"

	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/spinner"
	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"charm.land/gum/v2/internal/timeout"
	"charm.land/gum/v2/internal/tty"
	"charm.land/gum/v2/style"
	"charm.land/lipgloss/v2"
)

// Run provides a shell script interface for conversations with a command.
func (o Options) Run() error {
	ctx, cancel := timeout.Context(o.Timeout)
	defer cancel()

	// Handlers are stopped however the program ends, and before gum exits.
	handlers, stop := context.WithCancel(context.Background())
	var group sync.WaitGroup
	defer group.Wait()
	defer stop()

	initial, err := o.model(runner{ctx: handlers, group: &group})
	if err != nil {
		return err
	}
	tm, err := tea.NewProgram(
		initial,
		tea.WithOutput(os.Stderr),
		tea.WithContext(ctx),
	).Run()
	if err != nil {
		return fmt.Errorf("unable to run chat: %w", err)
	}
	m := tm.(model)

	switch {
	case o.JSON && !m.submitted:
		return errors.New("not submitted")
	case o.JSON:
		tty.Println(encodeAnswers(m.history))
	case o.Output == "json":
		tty.Println(encode(messages(m.history)))
	case len(m.history) > 0:
		tty.Println(transcript(m.history))
	}
	return nil
}

// model returns the conversation before it starts.
func (o Options) model(r runner) (model, error) {
	roles, commands, err := o.targets()
	if err != nil {
		return model{}, err
	}
	top, right, bottom, left := style.ParsePadding(o.Padding)
	return model{
		runner:      r,
		roles:       roles,
		role:        roles[0],
		commands:    commands,
		modes:       modes(roles, commands),
		wizard:      o.JSON,
		markdown:    o.Markdown,
		theme:       o.Theme,
		phase:       waiting,
		padding:     []int{top, right, bottom, left},
		header:      o.Header,
		prompt:      o.Prompt,
		placeholder: o.Placeholder,
		view:        viewport.New(),
		spinner: spinner.New(
			spinner.WithSpinner(spinner.MiniDot),
			spinner.WithStyle(o.PromptStyle.ToLipgloss()),
		),
		showHelp: o.ShowHelp,
		help:     help.New(),
		keymap:   defaultKeymap(),
		mouse:    o.Mouse,
		look: fieldStyle{
			prompt:      o.Prompt,
			cursorMode:  o.CursorMode,
			cursorStyle: o.CursorStyle,
			promptStyle: o.PromptStyle.ToLipgloss(),
			selected:    o.SelectedStyle.ToLipgloss(),
			subdued:     lipgloss.NewStyle().Foreground(lipgloss.Color("240")),
			problem:     o.ErrorStyle.ToLipgloss(),
		},
		headerStyle:   o.HeaderStyle.ToLipgloss(),
		answerStyle:   o.AnswerStyle.ToLipgloss(),
		questionStyle: o.QuestionStyle.ToLipgloss(),
		errorStyle:    o.ErrorStyle.ToLipgloss(),
	}, nil
}
