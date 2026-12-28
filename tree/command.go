package tree

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"charm.land/bubbles/v2/help"
	tea "charm.land/bubbletea/v2"
	"charm.land/gum/v2/internal/exit"
	"charm.land/gum/v2/internal/stdin"
	"charm.land/gum/v2/internal/timeout"
	"charm.land/gum/v2/internal/tty"
	"charm.land/gum/v2/style"
)

// Run provides a shell script interface for picking an item from a tree.
func (o Options) Run() error {
	input := strings.Join(o.Items, "\n")
	if len(o.Items) == 0 {
		input, _ = stdin.Read(stdin.StripANSI(o.StripANSI), stdin.KeepIndent(true))
	}

	lines := strings.Split(input, "\n")
	var nodes []node
	if o.Delimiter == "" {
		nodes = parseIndented(lines, o.OutputDelimiter)
	} else {
		nodes = parseDelimited(lines, o.Delimiter)
	}
	if len(nodes) == 0 {
		return errors.New("no items provided, see `gum tree --help`")
	}

	top, right, bottom, left := style.ParsePadding(o.Padding)
	m := model{
		nodes:           nodes,
		maxHeight:       o.Height,
		indent:          max(o.Indent, 0),
		padding:         []int{top, right, bottom, left},
		cursor:          o.Cursor,
		expandedPrefix:  o.ExpandedPrefix,
		collapsedPrefix: o.CollapsedPrefix,
		leafPrefix:      o.LeafPrefix,
		guides:          style.Border[o.Guides],
		header:          o.Header,
		showHelp:        o.ShowHelp,
		help:            help.New(),
		keymap:          defaultKeymap(),
		mouse:           o.Mouse,
		mouseBindings:   o.MouseBindings,
		cursorStyle:     o.CursorStyle.ToLipgloss(),
		headerStyle:     o.HeaderStyle.ToLipgloss(),
		prefixStyle:     o.PrefixStyle.ToLipgloss(),
		guideStyle:      o.GuideStyle.ToLipgloss(),
		itemStyle:       o.ItemStyle.ToLipgloss(),
	}
	m.setAllExpanded(o.Expanded)
	m.refresh(0)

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

	tty.Println(m.nodes[m.current()].value)
	return nil
}
