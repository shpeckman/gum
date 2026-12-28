package chat

import (
	"bytes"
	"context"
	"errors"
	"os/exec"
	"strings"
	"sync"
	"time"
	"unicode"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

const (
	// stopDelay is how long a stopped handler has to clean up.
	stopDelay = time.Second
	// frame is the shortest time between two updates of a streamed reply.
	frame = 30 * time.Millisecond
)

// outputMsg tells that a handler printed something.
type outputMsg struct{ handler *handler }

// exitMsg tells that a handler ended.
type exitMsg struct{ handler *handler }

// handler is a single run of the command of the user.
type handler struct {
	stop    context.CancelFunc
	printed chan struct{} // holds a value when there is new output
	done    chan struct{} // closed once the handler ended
	err     error         // valid once done
	stderr  bytes.Buffer  // valid once done

	mu     sync.Mutex
	stdout bytes.Buffer
}

// startHandler runs the command with the given input. The group is done when
// neither the command nor, if it was stopped, any process it started is left.
// Cancelling the context stops the command.
func startHandler(ctx context.Context, command []string, input string, group *sync.WaitGroup) *handler {
	ctx, stop := context.WithCancel(ctx)
	h := &handler{
		stop:    stop,
		printed: make(chan struct{}, 1),
		done:    make(chan struct{}),
	}

	cmd := exec.CommandContext(ctx, command[0], command[1:]...) //nolint:gosec
	cmd.Stdin = strings.NewReader(input)
	cmd.Stdout = h
	cmd.Stderr = &h.stderr
	cmd.Cancel = func() error { return terminate(cmd) }
	cmd.WaitDelay = stopDelay
	isolate(cmd)

	if h.err = cmd.Start(); h.err != nil {
		stop()
		close(h.done)
		return h
	}

	group.Go(func() {
		defer close(h.done)
		defer stop()
		h.err = cmd.Wait()
		if ctx.Err() != nil {
			kill(cmd)
		}
		// The handler itself succeeded, but left a process behind that still
		// has its output open.
		if errors.Is(h.err, exec.ErrWaitDelay) {
			h.err = nil
		}
	})
	return h
}

// Write implements io.Writer for the output of the command.
func (h *handler) Write(p []byte) (int, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	select {
	case h.printed <- struct{}{}:
	default:
	}
	return h.stdout.Write(p) //nolint:wrapcheck
}

// output returns what the handler printed so far.
func (h *handler) output() string {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.stdout.String()
}

// wait is a command that waits for new output or the end of the handler.
func (h *handler) wait() tea.Msg {
	select {
	case <-h.done:
		return exitMsg{h}
	case <-h.printed:
	}
	select {
	case <-h.done:
		return exitMsg{h}
	case <-time.After(frame):
		return outputMsg{h}
	}
}

// clean makes text from a handler safe to display: only printable characters,
// newlines and tabs are left.
func clean(s string) string {
	s = ansi.Strip(strings.ToValidUTF8(s, ""))
	return strings.Map(func(r rune) rune {
		if r != '\n' && r != '\t' && unicode.IsControl(r) {
			return -1
		}
		return r
	}, s)
}
