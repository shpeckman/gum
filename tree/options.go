package tree

import (
	"time"

	"charm.land/gum/v2/mouse"
	"charm.land/gum/v2/style"
)

// Options is the customization options for the tree command.
type Options struct {
	Items           []string      `arg:"" optional:"" help:"Lines of the tree, nested by indentation or by --delimiter"`
	Delimiter       string        `short:"d" help:"Nest lines by splitting them on this delimiter instead of by indentation" default:"" env:"GUM_TREE_DELIMITER"`
	OutputDelimiter string        `help:"Delimiter joining the path of the selected item when nesting by indentation" default:"/" env:"GUM_TREE_OUTPUT_DELIMITER"`
	Expanded        bool          `help:"Start with every item expanded" default:"false" env:"GUM_TREE_EXPANDED"`
	Height          int           `help:"Maximum number of rows to display (0 fits the terminal)" default:"10" env:"GUM_TREE_HEIGHT"`
	Indent          int           `help:"Number of columns to indent each level by" default:"2" env:"GUM_TREE_INDENT"`
	Cursor          string        `help:"Prefix to show on item that corresponds to the cursor position" default:"> " env:"GUM_TREE_CURSOR"`
	ExpandedPrefix  string        `help:"Prefix to show on expanded items" default:"▾ " env:"GUM_TREE_EXPANDED_PREFIX"`
	CollapsedPrefix string        `help:"Prefix to show on collapsed items" default:"▸ " env:"GUM_TREE_COLLAPSED_PREFIX"`
	LeafPrefix      string        `help:"Prefix to show on items without children" default:"  " env:"GUM_TREE_LEAF_PREFIX"`
	Guides          string        `help:"Lines connecting items to their parent (${enum})" enum:"none,normal,rounded,thick,double" default:"none" env:"GUM_TREE_GUIDES"`
	Header          string        `help:"Header value" default:"Choose:" env:"GUM_TREE_HEADER"`
	ShowHelp        bool          `help:"Show help keybinds" default:"true" negatable:"" env:"GUM_TREE_SHOW_HELP"`
	Timeout         time.Duration `help:"Timeout until command aborts without a selection" default:"0s" env:"GUM_TREE_TIMEOUT"`
	StripANSI       bool          `help:"Strip ANSI sequences when reading from STDIN" default:"true" negatable:"" env:"GUM_TREE_STRIP_ANSI"`
	Padding         string        `help:"Padding" default:"${defaultPadding}" group:"Style Flags" env:"GUM_TREE_PADDING"`
	QuietEmpty      bool          `help:"Do not print diagnostics if no item is selected" default:"false" negatable:"" env:"GUM_TREE_QUIET_EMPTY"`
	Mouse           bool          `help:"Enable the mouse, using the full screen" default:"false" negatable:"" group:"Mouse Flags" env:"GUM_TREE_MOUSE,GUM_MOUSE"`

	MouseBindings mouse.Options `embed:"" prefix:"mouse." set:"mouseActions=none,focus,toggle,toggle-all,submit,quit" set:"defaultMouseLeft=focus" set:"defaultMouseLeftDouble=submit" set:"defaultMouseRight=toggle" envprefix:"GUM_TREE_MOUSE_"` //nolint:staticcheck

	CursorStyle style.Styles `embed:"" prefix:"cursor." set:"defaultForeground=212" envprefix:"GUM_TREE_CURSOR_"`
	HeaderStyle style.Styles `embed:"" prefix:"header." set:"defaultForeground=99" envprefix:"GUM_TREE_HEADER_"`
	PrefixStyle style.Styles `embed:"" prefix:"prefix." set:"defaultForeground=240" envprefix:"GUM_TREE_PREFIX_"`
	GuideStyle  style.Styles `embed:"" prefix:"guide." set:"defaultForeground=240" set:"defaultFaint=true" envprefix:"GUM_TREE_GUIDE_"` //nolint:staticcheck
	ItemStyle   style.Styles `embed:"" prefix:"item." hidden:"" envprefix:"GUM_TREE_ITEM_"`
}
