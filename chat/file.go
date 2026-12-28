package chat

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"charm.land/gum/v2/mouse"
	"github.com/charmbracelet/x/ansi"
)

var (
	openKey  = key.NewBinding(key.WithKeys("right", "l"), key.WithHelp("→", "open"))
	upDirKey = key.NewBinding(
		key.WithKeys("left", "h", "backspace"),
		key.WithHelp("←", "parent"),
	)
	hiddenKey = key.NewBinding(key.WithKeys("."), key.WithHelp(".", "hidden files"))
)

// currentDir is the entry that stands for the directory being shown.
const currentDir = "."

// file is an entry of a directory.
type file struct {
	name string
	dir  bool
}

// fileField asks to pick a file, or a directory.
type fileField struct {
	directories bool // pick a directory
	path        string
	files       []file
	err         error // of reading the directory
	hidden      bool  // show hidden files
	list        list
	width       int
	clicks      mouse.Clicks
	look        fieldStyle
}

// newFileField returns a field that starts at the initial file, or else in the
// directory of the step.
func newFileField(s step, initial string, look fieldStyle) *fileField {
	f := &fileField{directories: s.Directory, look: look}
	if initial != "" {
		if !filepath.IsAbs(initial) {
			initial = filepath.Join(s.Path, initial)
		}
		if _, err := os.Stat(initial); err == nil {
			name := filepath.Base(initial)
			f.hidden = strings.HasPrefix(name, ".")
			f.open(filepath.Dir(initial), name)
			return f
		}
	}
	f.open(s.Path, "")
	return f
}

// open shows a directory, with the cursor on the file of the given name if
// there is one.
func (f *fileField) open(path, name string) {
	f.path = path
	f.files = nil
	if f.directories {
		f.files = append(f.files, file{currentDir, true})
	}
	var entries []os.DirEntry
	entries, f.err = os.ReadDir(path)
	for _, entry := range entries {
		if !f.hidden && strings.HasPrefix(entry.Name(), ".") {
			continue
		}
		dir := entry.IsDir()
		if entry.Type()&os.ModeSymlink != 0 {
			info, err := os.Stat(filepath.Join(path, entry.Name()))
			dir = err == nil && info.IsDir()
		}
		if dir || !f.directories {
			f.files = append(f.files, file{entry.Name(), dir})
		}
	}
	slices.SortStableFunc(f.files, func(a, b file) int {
		switch {
		case a.dir == b.dir:
			return 0
		case a.dir:
			return -1
		default:
			return 1
		}
	})

	f.list.count = len(f.files)
	f.list.offset = 0
	f.list.move(slices.IndexFunc(f.files, func(e file) bool { return e.name == name }))
	f.clicks.Reset()
}

// enter opens the directory with the cursor, if it is on one.
func (f *fileField) enter() {
	if e, ok := f.current(); ok && e.dir && e.name != currentDir {
		f.open(filepath.Join(f.path, e.name), "")
	}
}

// parent opens the directory that has the one being shown.
func (f *fileField) parent() { f.open(filepath.Dir(f.path), filepath.Base(f.path)) }

// current returns the file with the cursor, if there is any.
func (f *fileField) current() (file, bool) {
	if len(f.files) == 0 {
		return file{}, false
	}
	return f.files[f.list.index], true
}

// pick submits the file with the cursor, or opens it if it is a directory and
// those cannot be picked.
func (f *fileField) pick() bool {
	e, ok := f.current()
	if ok && e.dir && !f.directories {
		f.enter()
		return false
	}
	return ok
}

func (f *fileField) focus() tea.Cmd { return nil }

func (f *fileField) scroll(rows int) { f.list.move(f.list.index + rows) }

func (f *fileField) update(msg tea.Msg) (bool, tea.Cmd) {
	press, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return false, nil
	}
	switch {
	case key.Matches(press, submitKey):
		return f.pick(), nil
	case key.Matches(press, openKey):
		f.enter()
	case key.Matches(press, upDirKey):
		f.parent()
	case key.Matches(press, hiddenKey):
		e, _ := f.current()
		f.hidden = !f.hidden
		f.open(f.path, e.name)
	default:
		f.list.press(press)
	}
	return false, nil
}

// click moves the cursor, a double click picks or opens. The line with the path
// opens the parent.
func (f *fileField) click(_, y int, now time.Time) bool {
	if y == 0 {
		f.parent()
		return false
	}
	row, ok := f.list.at(y - 1)
	if !ok {
		return false
	}
	f.list.move(row)
	bindings := mouse.Options{Left: mouse.Focus, LeftDouble: mouse.Submit}
	action, _ := f.clicks.Resolve(bindings, tea.MouseLeft, row, now)
	if action != mouse.Submit {
		return false
	}
	// Directories can only be looked into with a double click if they open.
	if e, _ := f.current(); e.dir && e.name != currentDir {
		f.enter()
		return false
	}
	return f.pick()
}

func (f *fileField) resize(width, height int) {
	f.width = width
	f.list.resize(height - 1)
}

func (f *fileField) view() string {
	path := clean(f.path)
	if over := ansi.StringWidth(path) - f.width; over > 0 {
		path = ansi.TruncateLeft(path, over+1, "…")
	}
	lines := []string{f.look.subdued.Render(path)}
	lines = append(lines, f.list.view(f.look, f.width, func(i int) (string, bool) {
		e := f.files[i]
		name := oneLine(e.name)
		if e.dir {
			name += "/"
		}
		return name, false
	})...)

	// Without permission, the current directory can still be picked.
	switch {
	case f.err != nil:
		lines = append(lines, f.look.problem.Render(ansi.Truncate("this directory cannot be read", f.width, "…")))
	case len(f.files) == 0:
		lines = append(lines, f.look.subdued.Render(ansi.Truncate("no files", f.width, "…")))
	}
	return strings.Join(lines, "\n")
}

func (f *fileField) answer() any {
	e, ok := f.current()
	if !ok {
		return ""
	}
	return filepath.Join(f.path, e.name)
}

func (f *fileField) bindings() []key.Binding {
	return []key.Binding{submitKey, moveKey, openKey, upDirKey, hiddenKey}
}
