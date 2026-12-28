package chat

import (
	"time"

	"charm.land/gum/v2/style"
)

// Options is the customization options for the chat command.
type Options struct {
	Command []string `arg:"" optional:"" help:"Command to run for every reply, or for every step with --json"`

	Role  []string `help:"Role to chat with, addressed by @name (first is the default, unless there is a command)" placeholder:"NAME=COMMAND" sep:"none"`
	Slash []string `help:"Command to run with /name, reads the chat from stdin and what follows the name as $$1" placeholder:"NAME=COMMAND" sep:"none"`

	JSON        bool          `name:"json" help:"Run a wizard: the command reads the answers as JSON and prints the next step as JSON" default:"false" env:"GUM_CHAT_JSON"`
	Output      string        `help:"Format to print the conversation in (${enum}), wizards always print JSON" enum:"text,json" default:"text" env:"GUM_CHAT_OUTPUT"`
	Header      string        `help:"Header value" default:"" env:"GUM_CHAT_HEADER"`
	Prompt      string        `help:"Prompt to display before messages and answers" default:"> " env:"GUM_CHAT_PROMPT"`
	Placeholder string        `help:"Placeholder of messages, tells the current role if empty" default:"" env:"GUM_CHAT_PLACEHOLDER"`
	Markdown    bool          `help:"Format replies as Markdown once they are complete" default:"true" negatable:"" env:"GUM_CHAT_MARKDOWN"`
	Theme       string        `help:"Glamour theme to use for Markdown" default:"pink" env:"GUM_CHAT_THEME"`
	ShowHelp    bool          `help:"Show help keybinds" default:"true" negatable:"" env:"GUM_CHAT_SHOW_HELP"`
	Timeout     time.Duration `help:"Timeout until command aborts" default:"0s" env:"GUM_CHAT_TIMEOUT"`
	Padding     string        `help:"Padding" default:"${defaultPadding}" group:"Style Flags" env:"GUM_CHAT_PADDING"`
	Mouse       bool          `help:"Enable the mouse" default:"false" negatable:"" group:"Mouse Flags" env:"GUM_CHAT_MOUSE,GUM_MOUSE"`

	CursorMode    string       `prefix:"cursor." name:"mode" help:"Cursor mode" default:"blink" enum:"blink,hide,static" env:"GUM_CHAT_CURSOR_MODE"`
	CursorStyle   style.Styles `embed:"" prefix:"cursor." set:"defaultForeground=212" envprefix:"GUM_CHAT_CURSOR_"`
	HeaderStyle   style.Styles `embed:"" prefix:"header." set:"defaultForeground=99" envprefix:"GUM_CHAT_HEADER_"`
	PromptStyle   style.Styles `embed:"" prefix:"prompt." set:"defaultForeground=212" envprefix:"GUM_CHAT_PROMPT_"`
	AnswerStyle   style.Styles `embed:"" prefix:"answer." set:"defaultForeground=212" envprefix:"GUM_CHAT_ANSWER_"`
	QuestionStyle style.Styles `embed:"" prefix:"question." set:"defaultBold=true" envprefix:"GUM_CHAT_QUESTION_"`
	SelectedStyle style.Styles `embed:"" prefix:"selected." set:"defaultForeground=212" envprefix:"GUM_CHAT_SELECTED_"`
	ErrorStyle    style.Styles `embed:"" prefix:"error." set:"defaultForeground=203" envprefix:"GUM_CHAT_ERROR_"`
}
