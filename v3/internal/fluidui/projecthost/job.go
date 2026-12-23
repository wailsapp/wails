// Package projecthost runs the wails3 commands behind Constructor's project
// features, so that each has one implementation: the CLI. Only cmd/constructor
// may import it, which keeps process code out of any application binary.
package projecthost

import (
	"bufio"
	"context"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"time"

	"github.com/wailsapp/wails/v3/internal/features"
	"github.com/wailsapp/wails/v3/internal/wake/events"
)

const (
	maxLines = 2000
	// stopGrace is how long a command has to stop before it is killed.
	stopGrace = 5 * time.Second
)

// Command locates the wails3 that started Constructor. Children must use the
// same one, because Taskfiles call wails3 by name and another may be on PATH.
type Command struct {
	// Path is the wails3 executable.
	Path string
	// Env is added to each child's environment.
	Env []string
	// Events runs a Wake project: wails3 reports the build as typed events, and is
	// stopped by the end of its stdin rather than by a signal.
	Events bool
}

// Job is a running command. Output arrives through Drain, which suits a UI that
// polls on its own goroutine.
type Job struct {
	cmd    *exec.Cmd
	cancel context.CancelFunc
	done   chan struct{}
	stdin  io.Closer // set for a Wake build, whose end it is

	mu      sync.Mutex
	lines   []string
	events  []events.Event
	dropped int
	err     error
}

// Start runs wails3 with args in dir.
func (c Command) Start(dir string, args ...string) (*Job, error) {
	ctx, cancel := context.WithCancel(context.Background())
	cmd := exec.CommandContext(ctx, c.Path, args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "NO_COLOR=1", "WAILS_MCP_CHILD=1", "PATH="+filepath.Dir(c.Path)+string(os.PathListSeparator)+os.Getenv("PATH"))
	cmd.Env = append(cmd.Env, c.Env...)
	cmd.Cancel = func() error { return interrupt(cmd) }
	cmd.WaitDelay = stopGrace
	output, writer := io.Pipe()
	cmd.Stdout, cmd.Stderr = writer, writer
	job := &Job{cmd: cmd, cancel: cancel, done: make(chan struct{})}
	if c.Events {
		// A project can have been migrated by hand, with no project.native to say so.
		cmd.Env = append(cmd.Env, events.WireEnv+"=1", features.WakeEnv+"=1")
		stdin, err := cmd.StdinPipe()
		if err != nil {
			cancel()
			return nil, err
		}
		job.stdin = stdin
	}
	if err := cmd.Start(); err != nil {
		cancel()
		return nil, err
	}
	reading := make(chan struct{})
	go func() {
		defer close(reading)
		job.read(output)
	}()
	go func() {
		err := cmd.Wait()
		writer.Close()
		<-reading
		job.mu.Lock()
		job.err = err
		job.mu.Unlock()
		cancel()
		close(job.done)
	}()
	return job, nil
}

func (j *Job) read(output io.Reader) {
	lines := bufio.NewScanner(output)
	lines.Buffer(make([]byte, 64<<10), 1<<20)
	for lines.Scan() {
		line := lines.Text()
		event, before, isEvent := events.Decode(line)
		j.mu.Lock()
		if isEvent {
			j.events = append(j.events, event)
			line = before // what an application left unfinished in front of it
		}
		if !isEvent || before != "" {
			j.lines = append(j.lines, line)
			if extra := len(j.lines) - maxLines; extra > 0 {
				j.lines = j.lines[extra:]
				j.dropped += extra
			}
		}
		j.mu.Unlock()
	}
	// A line too long to keep ends the scan, and the command must not block on it.
	io.Copy(io.Discard, output)
}

// Drain returns the lines received since the last call, and how many were lost
// because the reader fell behind.
func (j *Job) Drain() (lines []string, dropped int) {
	j.mu.Lock()
	defer j.mu.Unlock()
	lines, j.lines = j.lines, nil
	dropped, j.dropped = j.dropped, 0
	return lines, dropped
}

// DrainEvents returns the Wake events received since the last call. A build makes few
// of them, and each output line is one a Console would have kept, so none are dropped.
func (j *Job) DrainEvents() []events.Event {
	j.mu.Lock()
	defer j.mu.Unlock()
	list := j.events
	j.events = nil
	return list
}

// Done is closed when the command has exited.
func (j *Job) Done() <-chan struct{} { return j.done }

// Running reports whether the command is still going.
func (j *Job) Running() bool {
	select {
	case <-j.done:
		return false
	default:
		return true
	}
}

// Err returns how the command ended, after Done is closed.
func (j *Job) Err() error {
	j.mu.Lock()
	defer j.mu.Unlock()
	return j.err
}

// Stop asks the command to end, and its children with it. A Wake build is told by the
// end of its stdin, which cancels its context. Should it not have stopped after the
// grace period, it is interrupted as any other command is.
func (j *Job) Stop() {
	if j.stdin == nil {
		j.cancel()
		return
	}
	j.stdin.Close()
	go func() {
		select {
		case <-j.done:
		case <-time.After(stopGrace):
			j.cancel()
		}
	}()
}
