# Gum

<p>
    <a href="https://stuff.charm.sh/gum/nutritional-information.png" target="_blank"><img src="https://stuff.charm.sh/gum/gum.png" alt="Gum Image" width="450" /></a>
    <br><br>
    <a href="https://github.com/charmbracelet/gum/releases"><img src="https://img.shields.io/github/release/charmbracelet/gum.svg" alt="Latest Release"></a>
    <a href="https://pkg.go.dev/github.com/charmbracelet/gum?tab=doc"><img src="https://godoc.org/github.com/golang/gddo?status.svg" alt="Go Docs"></a>
    <a href="https://github.com/charmbracelet/gum/actions"><img src="https://github.com/charmbracelet/gum/workflows/build/badge.svg" alt="Build Status"></a>
</p>

A tool for glamorous shell scripts. Leverage the power of
[Bubbles](https://github.com/charmbracelet/bubbles) and [Lip
Gloss](https://github.com/charmbracelet/lipgloss) in your scripts and aliases
without writing any Go code!

<img alt="Shell running the ./demo.sh script" width="600" src="https://vhs.charm.sh/vhs-1qY57RrQlXCuydsEgDp68G.gif">

The above example is running from a single shell script ([source](./examples/demo.sh)).

## Tutorial

Gum provides highly configurable, ready-to-use utilities to help you write
useful shell scripts and dotfile aliases with just a few lines of code.
Let's build a simple script to help you write
[Conventional Commits](https://www.conventionalcommits.org/en/v1.0.0/#summary)
for your dotfiles.

Ask for the commit type with gum choose:

```bash
gum choose "fix" "feat" "docs" "style" "refactor" "test" "chore" "revert"
```

> [!NOTE]
> This command itself will print to stdout which is not all that useful. To make use of the command later on you can save the stdout to a `$VARIABLE` or `file.txt`.

Prompt for the scope of these changes:

```bash
gum input --placeholder "scope"
```

Prompt for the summary and description of changes:

```bash
gum input --value "$TYPE$SCOPE: " --placeholder "Summary of this change"
gum write --placeholder "Details of this change"
```

Confirm before committing:

```bash
gum confirm "Commit changes?" && git commit -m "$SUMMARY" -m "$DESCRIPTION"
```

Check out the [complete example](https://github.com/charmbracelet/gum/blob/main/examples/commit.sh) for combining these commands in a single script.

<img alt="Running the ./examples/commit.sh script to commit to git" width="600" src="https://vhs.charm.sh/vhs-7rRq3LsEuJVwhwr0xf6Er7.gif">

## Install

On Linux (x86_64, aarch64 and riscv64), install a precompiled binary to
`~/.local/bin`, with its manual page and shell completions:

```bash
curl -fsSL https://github.com/shpeckman/gum/releases/latest/download/install.sh | sh
```

Run it again to upgrade. On other systems, build it from source.

## Build from source

You need [Git](https://git-scm.com) and [Go](https://go.dev/dl/) 1.26.7 or newer.

```bash
git clone https://github.com/shpeckman/gum.git
cd gum
go build .
./gum --version
```

To install it to `$(go env GOPATH)/bin` (or `$GOBIN`, if set) instead, which has to be
in your `$PATH`:

```bash
go install .
```

## Commands

- [`chat`](#chat): Chat with a command, or let it ask questions step by step
- [`choose`](#choose): Choose an option from a list of choices
- [`confirm`](#confirm): Ask a user to confirm an action
- [`file`](#file): Pick a file from a folder
- [`filter`](#filter): Filter items from a list
- [`format`](#format): Format a string using a template
- [`graph`](#graph): Pick a node from a directed acyclic graph
- [`input`](#input): Prompt for some input
- [`join`](#join): Join text vertically or horizontally
- [`pager`](#pager): Scroll through a file
- [`spin`](#spin): Display spinner while running a command
- [`style`](#style): Apply coloring, borders, spacing to text
- [`table`](#table): Render a table of data
- [`tree`](#tree): Pick an item from a collapsible tree
- [`write`](#write): Prompt for long-form text
- [`log`](#log): Log messages to output

## Customization

You can customize `gum` options and styles with `--flags` and `$ENVIRONMENT_VARIABLES`.
See `gum <command> --help` for a full view of each command's customization and configuration options.

Customize with `--flags`:

```bash

gum input --cursor.foreground "#FF0" \
          --prompt.foreground "#0FF" \
          --placeholder "What's up?" \
          --prompt "* " \
          --width 80 \
          --value "Not much, hby?"
```

Customize with `ENVIRONMENT_VARIABLES`:

```bash
export GUM_INPUT_CURSOR_FOREGROUND="#FF0"
export GUM_INPUT_PROMPT_FOREGROUND="#0FF"
export GUM_INPUT_PLACEHOLDER="What's up?"
export GUM_INPUT_PROMPT="* "
export GUM_INPUT_WIDTH=80

# --flags can override values set with environment
gum input
```

<img alt="Gum input displaying most customization options" width="600" src="https://vhs.charm.sh/vhs-5zb9DlQYA70aL9ZpYLTwKv.gif">

## Mouse

Use `--mouse` to enable the mouse in `chat`, `choose`, `confirm`, `file`,
`filter`, `graph`, `input`, `pager`, `table`, `tree` and `write`. They then use the full screen, and
selecting text, or pasting it with a middle click, usually needs `shift` to be
held.

```bash
gum confirm --mouse && rm file.txt

# Always enable the mouse, except in confirm
export GUM_MOUSE=true
export GUM_CONFIRM_MOUSE=false
```

The wheel scrolls lists, the pager and the text of `write`. Clicking a button of
`confirm` answers it, and clicking text in `input` and `write` moves the cursor
there. In lists, clicks can be bound to actions with `--mouse.left`,
`--mouse.middle`, `--mouse.right`, and `--mouse.left-double` and the like for
double clicks. By default, a left click moves the cursor, a double click submits,
and a right click does what the last column says:

| Command            | Actions                                                   | Right click |
|--------------------|-----------------------------------------------------------|-------------|
| `choose`, `filter` | `none`, `focus`, `toggle`, `toggle-all`, `submit`, `quit` | `toggle`    |
| `file`             | `none`, `focus`, `open`, `back`, `submit`, `quit`         | `back`      |
| `table`            | `none`, `focus`, `submit`, `quit`                         | `none`      |
| `tree`             | `none`, `focus`, `toggle`, `toggle-all`, `submit`, `quit` | `toggle`    |

With `--limit` or `--no-limit`, clicking the marker of an item toggles it too.

In `chat`, the wheel scrolls the conversation, clicks answer the current step, and
double clicking an earlier answer goes back to it. Clicking a suggestion completes
it.

## Input

Prompt for input with a simple command.

```bash
gum input > answer.txt
gum input --password > password.txt
```

<img src="https://vhs.charm.sh/vhs-1nScrStFI3BMlCp5yrLtyg.gif" width="600" alt="Shell running gum input typing Not much, you?" />

## Write

Prompt for some multi-line text (`ctrl+d` to complete text entry).

```bash
gum write > story.txt
```

<img src="https://vhs.charm.sh/vhs-7abdKKrUEukgx9aJj8O5GX.gif" width="600" alt="Shell running gum write typing a story" />

## Filter

Filter a list of values with fuzzy matching:

```bash
echo Strawberry >> flavors.txt
echo Banana >> flavors.txt
echo Cherry >> flavors.txt
gum filter < flavors.txt > selection.txt
```

<img src="https://vhs.charm.sh/vhs-61euOQtKPtQVD7nDpHQhzr.gif" width="600" alt="Shell running gum filter on different bubble gum flavors" />

Select multiple options with the `--limit` flag or `--no-limit` flag. Use `tab` or `ctrl+space` to select, `enter` to confirm.

```bash
cat flavors.txt | gum filter --limit 2
cat flavors.txt | gum filter --no-limit
```

## Choose

Choose an option from a list of choices.

```bash
echo "Pick a card, any card..."
CARD=$(gum choose --height 15 {{A,K,Q,J},{10..2}}" "{♠,♥,♣,♦})
echo "Was your card the $CARD?"
```

You can also select multiple items with the `--limit` or `--no-limit` flag, which determines
the maximum of items that can be chosen.

```bash
cat songs.txt | gum choose --limit 5
cat foods.txt | gum choose --no-limit --header "Grocery Shopping"
```

<img src="https://vhs.charm.sh/vhs-3zV1LvofA6Cbn5vBu1NHHl.gif" width="600" alt="Shell running gum choose with numbers and gum flavors" />

## Confirm

Confirm whether to perform an action. Exits with code `0` (affirmative) or `1`
(negative) depending on selection.

```bash
gum confirm && rm file.txt || echo "File not removed"
```

<img src="https://vhs.charm.sh/vhs-3xRFvbeQ4lqGerbHY7y3q2.gif" width="600" alt="Shell running gum confirm" />

## File

Prompt the user to select a file from the file tree.

```bash
$EDITOR $(gum file $HOME)
```

<img src="https://vhs.charm.sh/vhs-2RMRqmnOPneneIgVJJ3mI1.gif" width="600" alt="Shell running gum file" />

## Pager

Scroll through a long document with line numbers and a fully customizable viewport.

```bash
gum pager < README.md
```

<img src="https://vhs.charm.sh/vhs-3iMDpgOLmbYr0jrYEGbk7p.gif" width="600" alt="Shell running gum pager" />

## Spin

Display a spinner while running a script or command. The spinner will
automatically stop after the given command exits.

To view or pipe the command's output, use the `--show-output` flag.

```bash
gum spin --spinner dot --title "Buying Bubble Gum..." -- sleep 5
```

<img src="https://vhs.charm.sh/vhs-3YFswCmoY4o3Q7MyzWl6sS.gif" width="600" alt="Shell running gum spin while sleeping for 5 seconds" />

Available spinner types include: `line`, `dot`, `minidot`, `jump`, `pulse`, `points`, `globe`, `moon`, `monkey`, `meter`, `hamburger`.

## Table

Select a row from some tabular data.

```bash
gum table < flavors.csv | cut -d ',' -f 1
```

<!-- <img src="https://stuff.charm.sh/gum/table.gif" width="600" alt="Shell running gum table" /> -->

## Graph

Pick a node from any directed acyclic graph. Input is JSON Lines, with one node
per line in top-to-bottom topological order: referenced parents must appear
after their children. Each node needs a unique `id` and can have parent `parents`
and a display `label`. A missing label defaults to the ID.

```bash
gum graph <<'EOF'
{"id":"deploy","parents":["test","package"],"label":"Deploy"}
{"id":"test","parents":["build"],"label":"Run tests"}
{"id":"package","parents":["build"],"label":"Package"}
{"id":"build","label":"Build"}
EOF
# deploy
```

JSON nodes can also be passed as arguments. The widget renders forks, merges,
branch crossings, persistent lanes, and multiple independent roots. Use
`--no-color` for plain graph lines or `--message.foreground` to style labels.

Use `↑` and `↓` to move and `enter` to print the selected ID. Press `v` to anchor
a range, move to another node, then press `enter` to print `FROM..TO`. Press `v`
on the anchor again to cancel the range.

With no piped input or arguments, `gum graph` displays Git history:

```bash
git show "$(gum graph)"

gum graph --all --max-count 500

gum graph main..feature
```

Choose Git commit information with `--fields` and `--timestamp`. Available
fields are `hash`, `timestamp`, `author`, `refs`, and `message`. Timestamps use
compact relative units by default; set a Git date format for absolute times.
Each has matching
style flags, such as `--hash.foreground` and `--author.foreground`.

```bash
gum graph --fields hash,author,message --timestamp "%Y-%m-%d"
```

Additional Git revision ranges, log options, and paths can be passed as
arguments. Use `--` before options intended for Git:

```bash
gum graph -- --since=2.weeks -- src
```

Use `--mouse` for full-screen mouse support. The wheel scrolls, left click
focuses a node, and double click submits it. Click actions can be `none`,
`focus`, `submit`, or `quit`.

Run [`./examples/graph.sh`](./examples/graph.sh) for generic pipelines, service
dependencies, JSON arguments, and Git history examples.

## Tree

Pick an item from a tree. Use `←` and `→` to collapse and expand items, `space`
to toggle one, `a` to toggle all, and `enter` to select. The full path of the
selected item is printed.

Lines are nested by their indentation:

```bash
gum tree "Fruit" "  Strawberry" "  Banana" "Mint" "  Spearmint"
# Fruit/Strawberry
```

Use `--expanded` to start with every item expanded:

```bash
gum tree --expanded --header "Deploy:" \
    staging "  api" "  web" \
    production "  api" "  web"
# production/api
```

<img src="./.github/images/tree-deploy.png" width="600" alt="Gum tree with staging and production expanded and the production api selected" />

Or by a delimiter, with the `--delimiter` flag:

```bash
$EDITOR "$(git ls-files | gum tree --delimiter / --header "Open:" --height 14)"
```

<img src="./.github/images/tree-files.png" width="600" alt="Gum tree showing the files of a repository with two directories expanded" />

Use `--mouse` to enable the mouse. The tree then uses the full screen, and
selecting text usually needs `shift` to be held. The wheel scrolls, and clicking
the prefix of an item toggles it. Other clicks can be bound to `focus`,
`toggle`, `toggle-all`, `submit`, `quit` or `none`:

| Click  | Flag             | Default  | Double click flag       | Default  |
|--------|------------------|----------|-------------------------|----------|
| Left   | `--mouse.left`   | `focus`  | `--mouse.left-double`   | `submit` |
| Middle | `--mouse.middle` | `none`   | `--mouse.middle-double` | `none`   |
| Right  | `--mouse.right`  | `toggle` | `--mouse.right-double`  | `none`   |

```bash
git ls-files | gum tree --delimiter / --mouse --mouse.middle toggle-all

# Always enable the mouse
export GUM_TREE_MOUSE=true
```

Use `--guides` to connect items to their parent with dim lines, either `normal`,
`rounded`, `thick` or `double`. Change their color with `--guide.foreground`:

```bash
git ls-files | gum tree --delimiter / --guides rounded
# ▾ tree
# ├── command.go
# ╰── tree.go

# Always show guides
export GUM_TREE_GUIDES=rounded
```

Customize the prefixes and colors:

```bash
go list -deps . | gum tree --delimiter / --header "Go packages:" --height 12 \
    --cursor "→ " --cursor.foreground 42 --prefix.foreground 214 \
    --expanded-prefix "[-] " --collapsed-prefix "[+] " --leaf-prefix "    "
```

<img src="./.github/images/tree-styled.png" width="600" alt="Gum tree showing Go packages with custom prefixes and colors" />

Run [`./examples/tree.sh`](./examples/tree.sh) to try the examples in
[`examples/tree`](./examples/tree/).

## Chat

Hold a conversation with a command. It runs once for every message, reads the
conversation from stdin, and what it prints is the reply. Any command that reads
a prompt from stdin works:

```bash
gum chat -- claude -p
gum chat -- ollama run phi4-mini
```

<img src="./.github/images/chat-llm.png" width="600" alt="Gum chat with a question about git and the formatted reply of a language model" />

The first message is passed as is, later ones along with the conversation so
far, so leave out options that make the command remember it too. Replies are
formatted as Markdown once they are complete. Quitting prints the conversation,
as JSON with `--output json`.

Press `ctrl+z` to go back to your last message and change it, and again to go
back further. `esc` stops a reply, or quits.

### Roles and commands

Give several commands a name with `--role`, and add commands of your own with
`--slash`:

```bash
gum chat --role "fast=ollama run phi4-mini" --role "smart=claude -p" \
    --slash 'save=cat > "${1:-chat.txt}" && echo Saved'
```

<img src="./.github/images/chat-roles.png" width="600" alt="Gum chat with a reply of the role smart, and an at sign listing the roles fast and smart" />

What a message starts with decides where it goes:

| Message        | Effect                                                  |
|----------------|---------------------------------------------------------|
| `hello`        | is sent to the current role, the first one at the start |
| `@smart hello` | is sent to `smart`, only this time                      |
| `@smart`       | makes `smart` the current role                          |
| `/save a.txt`  | runs your command, with `a.txt` as `$1`                 |

Matching names show up while typing, `tab` completes them. `esc`, or `backspace`
at the start, returns to a plain message, and typing `//` or `@@` starts one with
that character. `/clear`, `/back`, `/retry` and `/quit` are always there.

Roles read the whole chat, including what other roles said. Your commands read it
too, but their output is only shown and does not become a part of it. Both are run
by `sh`.

### Wizards

With `--json`, the command asks the questions. It reads the answers so far, such
as `{"answers":{"name":"gum"}}`, and prints the next step:

```bash
#!/bin/bash
# wizard.sh
INPUT=$(cat)
missing() { jq -e --arg id "$1" '.answers | has($id) | not' <<< "$INPUT" > /dev/null; }

if missing name; then
    echo '{"id": "name", "message": "Project name?"}'
elif missing language; then
    echo '{"id": "language", "type": "choose", "message": "Language?", "options": ["Go", "Rust"]}'
elif missing git; then
    echo '{"id": "git", "type": "confirm", "message": "Create a git repository?"}'
else
    echo '{"done": true, "message": "All set."}'
fi
```

```bash
ANSWERS=$(gum chat --json -- bash wizard.sh) && jq -r .name <<< "$ANSWERS"
```

| Type       | Answer                                   | Fields                              |
|------------|------------------------------------------|-------------------------------------|
| `text`     | text, the default type                   | `placeholder`                       |
| `password` | text, hidden on screen                   | `placeholder`                       |
| `choose`   | an option, or a list if `limit` is not 1 | `options`, `limit` (0 for no limit) |
| `confirm`  | `true` or `false`                        | `affirmative`, `negative`           |
| `file`     | the full path of a file                  | `path` to start in, `directory`     |
| `note`     | `true`, only shows its text              |                                     |

With `directory` set to `true`, `file` asks for a directory instead:

<img src="./.github/images/chat-file.png" width="600" alt="Gum chat asking where a project should go, with a list of directories" />

In `choose`, `/` searches the options:

<img src="./.github/images/chat-search.png" width="600" alt="Gum chat asking for a license, with a search for bsd that leaves two options" />

To reject the last answer, print its step again with an `error`. It is shown below
the question, with the answer still there to change:

```json
{"id": "name", "message": "Project name?", "error": "Already exists"}
```

<img src="./.github/images/chat-error.png" width="600" alt="Gum chat showing a note, and a project name that was rejected because it already exists" />

Every step needs an `id` and can have a `message`, a `description` and an initial
`value`. Going back drops the later answers, so the command can branch on earlier
ones. It should leave any real work until the answers are printed, which only
happens once the wizard is finished. They include passwords as plain text.

See [`examples/chat`](./examples/chat/) for a wizard, and chats with a language
model and with several roles.

<img src="./.github/images/chat-wizard.png" width="600" alt="Gum chat running the example wizard that asked for a name and a language, with a list of extras to select" />

## Style

Pretty print any string with any layout with one command.

```bash
gum style \
	--foreground 212 --border-foreground 212 --border double \
	--align center --width 50 --margin "1 2" --padding "2 4" \
	'Bubble Gum (1¢)' 'So sweet and so fresh!'
```

<img src="https://github.com/charmbracelet/gum/assets/42545625/67468acf-b3e0-4e78-bd89-360739eb44fa" width="600" alt="Bubble Gum, So sweet and so fresh!" />

## Join

Combine text vertically or horizontally. Use this command with `gum style` to
build layouts and pretty output.

Tip: Always wrap the output of `gum style` in quotes to preserve newlines
(`\n`) when using it as an argument in the `join` command.

```bash
I=$(gum style --padding "1 5" --border double --border-foreground 212 "I")
LOVE=$(gum style --padding "1 4" --border double --border-foreground 57 "LOVE")
BUBBLE=$(gum style --padding "1 8" --border double --border-foreground 255 "Bubble")
GUM=$(gum style --padding "1 5" --border double --border-foreground 240 "Gum")

I_LOVE=$(gum join "$I" "$LOVE")
BUBBLE_GUM=$(gum join "$BUBBLE" "$GUM")
gum join --align center --vertical "$I_LOVE" "$BUBBLE_GUM"
```

<img src="https://github.com/charmbracelet/gum/assets/42545625/68f7a25d-b495-48dd-982a-cee0c8ea5786" width="600" alt="I LOVE Bubble Gum written out in four boxes with double borders around them." />

## Format

`format` processes and formats bodies of text. `gum format` can parse markdown,
template strings, and named emojis.

```bash
# Format some markdown
gum format -- "# Gum Formats" "- Markdown" "- Code" "- Template" "- Emoji"
echo "# Gum Formats\n- Markdown\n- Code\n- Template\n- Emoji" | gum format

# Syntax highlight some code
cat main.go | gum format -t code

# Render text any way you want with templates
echo '{{ Bold "Tasty" }} {{ Italic "Bubble" }} {{ Color "99" "0" " Gum " }}' \
    | gum format -t template

# Display your favorite emojis!
echo 'I :heart: Bubble Gum :candy:' | gum format -t emoji
```

For more information on template helpers, see the [Termenv
docs](https://github.com/muesli/termenv#template-helpers). For a full list of
named emojis see the [GitHub API](https://api.github.com/emojis).

<img src="https://github.com/charmbracelet/gum/assets/42545625/5cfbb0c8-0022-460d-841b-fec37527ca66" width="300" alt="Running gum format for different types of formats" />

## Log

`log` logs messages to the terminal using different levels and styling using
the [`charmbracelet/log`](https://github.com/charmbracelet/log) library.

```bash
# Log some debug information.
gum log --structured --level debug "Creating file..." name file.txt
# DEBUG Creating file... name=file.txt

# Log some error.
gum log --structured --level error "Unable to create file." name file.txt
# ERROR Unable to create file. name=temp.txt

# Include a timestamp.
gum log --time rfc822 --level error "Unable to create file."
```

See the Go [`time` package](https://pkg.go.dev/time#pkg-constants) for acceptable `--time` formats.

See [`charmbracelet/log`](https://github.com/charmbracelet/log) for more usage.

<img src="https://vhs.charm.sh/vhs-6jupuFM0s2fXiUrBE0I1vU.gif" width="600" alt="Running gum log with debug and error levels" />

## Examples

How to use `gum` in your daily workflows:

See the [examples](./examples/) directory for more real world use cases.

- Write a commit message:

```bash
git commit -m "$(gum input --width 50 --placeholder "Summary of changes")" \
           -m "$(gum write --width 80 --placeholder "Details of changes")"
```

- Open files in your `$EDITOR`

```bash
$EDITOR $(gum filter)
```

- Connect to a `tmux` session

```bash
SESSION=$(tmux list-sessions -F \#S | gum filter --placeholder "Pick session...")
tmux switch-client -t "$SESSION" || tmux attach -t "$SESSION"
```

- Pick a commit hash from `git` history

```bash
git log --oneline | gum filter | cut -d' ' -f1 # | copy
```

- Simple [`skate`](https://github.com/charmbracelet/skate) password selector.

```
skate list -k | gum filter | xargs skate get
```

- Uninstall packages

```bash
brew list | gum choose --no-limit | xargs brew uninstall
```

- Clean up `git` branches

```bash
git branch | cut -c 3- | gum choose --no-limit | xargs git branch -D
```

- Checkout GitHub pull requests with [`gh`](https://cli.github.com/)

```bash
gh pr list | cut -f1,2 | gum choose | cut -f1 | xargs gh pr checkout
```

- Copy command from shell history

```bash
gum filter < $HISTFILE --height 20
```

- `sudo` replacement

```bash
alias please="gum input --password | sudo -nS"
```

## Contributing

See [contributing][contribute].

[contribute]: https://github.com/charmbracelet/gum/contribute

## Feedback

We’d love to hear your thoughts on this project. Feel free to drop us a note!

- [Twitter](https://twitter.com/charmcli)
- [The Fediverse](https://mastodon.social/@charmcli)
- [Discord](https://charm.sh/chat)

## License

[MIT](https://github.com/charmbracelet/gum/raw/main/LICENSE)

---

Part of [Charm](https://charm.sh).

<a href="https://charm.sh/"><img alt="The Charm logo" src="https://stuff.charm.sh/charm-badge.jpg" width="400" /></a>

Charm热爱开源 • Charm loves open source
