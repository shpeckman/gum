package graph

import (
	"time"

	"charm.land/gum/v2/mouse"
	"charm.land/gum/v2/style"
)

// Options is the customization options for the graph command.
type Options struct {
	Revisions []string `arg:"" optional:"" help:"JSON nodes, Git revisions, revision ranges, Git log options, or paths after --"`

	All       bool   `help:"Show commits reachable from every ref" default:"false" env:"GUM_GRAPH_ALL"`
	MaxCount  int    `help:"Maximum number of commits to load (0 means unlimited)" default:"0" env:"GUM_GRAPH_MAX_COUNT"`
	Order     string `help:"Commit ordering (${enum})" enum:"topo,date,author-date,default" default:"topo" env:"GUM_GRAPH_ORDER"`
	Directory string `short:"C" help:"Run in this directory" default:"" env:"GUM_GRAPH_DIRECTORY"`
	Fields    string `help:"Git-only comma-separated fields: hash, timestamp, author, refs, message" default:"hash,timestamp,author,refs,message" env:"GUM_GRAPH_FIELDS"`
	Timestamp string `help:"Git-only date format used for the timestamp field" default:"%Y-%m-%d %H:%M" env:"GUM_GRAPH_TIMESTAMP"`
	Color     bool   `help:"Color graph lanes" default:"true" negatable:"" env:"GUM_GRAPH_COLOR"`

	Height     int           `help:"Maximum number of rows to display (0 fits the terminal)" default:"0" env:"GUM_GRAPH_HEIGHT"`
	Cursor     string        `help:"Prefix shown on the selected commit" default:"> " env:"GUM_GRAPH_CURSOR"`
	Header     string        `help:"Header value" default:"Select:" env:"GUM_GRAPH_HEADER"`
	ShowHelp   bool          `help:"Show help keybinds" default:"true" negatable:"" env:"GUM_GRAPH_SHOW_HELP"`
	Timeout    time.Duration `help:"Timeout until command aborts without a selection" default:"0s" env:"GUM_GRAPH_TIMEOUT"`
	Padding    string        `help:"Padding" default:"${defaultPadding}" group:"Style Flags" env:"GUM_GRAPH_PADDING"`
	QuietEmpty bool          `help:"Do not print diagnostics if no commit is selected" default:"false" negatable:"" env:"GUM_GRAPH_QUIET_EMPTY"`
	Mouse      bool          `help:"Enable the mouse, using the full screen" default:"false" negatable:"" group:"Mouse Flags" env:"GUM_GRAPH_MOUSE,GUM_MOUSE"`

	MouseBindings mouse.Options `embed:"" prefix:"mouse." set:"mouseActions=none,focus,submit,quit" set:"defaultMouseLeft=focus" set:"defaultMouseLeftDouble=submit" envprefix:"GUM_GRAPH_MOUSE_"` //nolint:staticcheck

	CursorStyle    style.Styles `embed:"" prefix:"cursor." set:"defaultForeground=212" envprefix:"GUM_GRAPH_CURSOR_"`
	HeaderStyle    style.Styles `embed:"" prefix:"header." set:"defaultForeground=99" envprefix:"GUM_GRAPH_HEADER_"`
	HashStyle      style.Styles `embed:"" prefix:"hash." set:"defaultForeground=214" envprefix:"GUM_GRAPH_HASH_"`
	TimestampStyle style.Styles `embed:"" prefix:"timestamp." set:"defaultForeground=240" envprefix:"GUM_GRAPH_TIMESTAMP_"`
	AuthorStyle    style.Styles `embed:"" prefix:"author." set:"defaultForeground=39" envprefix:"GUM_GRAPH_AUTHOR_"`
	RefsStyle      style.Styles `embed:"" prefix:"refs." set:"defaultForeground=135" envprefix:"GUM_GRAPH_REFS_"` //nolint:staticcheck
	MessageStyle   style.Styles `embed:"" prefix:"message." envprefix:"GUM_GRAPH_MESSAGE_"`
}
