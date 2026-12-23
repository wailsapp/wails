// Package devrun lets wails3 dev be found and stopped by another process, so that
// Constructor's Run does not open a second copy of an application already running
// from a terminal, or the reverse.
//
// A run listens on a loopback port and records it in a file. The port is the proof
// of life: a run that died took its listener with it, so a file left behind blocks
// nothing, and no process IDs need checking, which differs on every platform. The
// same connection carries a request to stop, which a signal cannot do on Windows.
package devrun

import (
	"bufio"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	// answerWait bounds a question to a run. Both ends are on this computer, so a
	// slow answer means nobody is there.
	answerWait = 500 * time.Millisecond
	// stopWait is how long a run has to end: the application's own grace, and more.
	stopWait = 8 * time.Second
)

// Run is a wails3 dev that was found running.
type Run struct {
	PID     int    `json:"pid"`
	Address string `json:"address"`
	Token   string `json:"token"`
}

// Claim is this process's hold on a project.
type Claim struct {
	listener net.Listener
	file     string
	stopped  chan struct{}
	once     sync.Once
	// keepWindows leaves the window state for the next run.
	keepWindows bool
}

// WindowStateEnv names the file where a run's application keeps its windows' places,
// so that a restart can put them back. It lasts as long as the claim.
const WindowStateEnv = "WAILS_DEV_WINDOW_STATE"

// StayBehindEnv leaves a run's windows behind what the person is doing. Constructor's Run
// sets it: the person is still working there.
const StayBehindEnv = "WAILS_DEV_STAY_BEHIND"

// WindowState is that file, which a project's first run does not have.
func (c *Claim) WindowState() string { return c.file + ".window" }

// KeepWindows keeps the file past this run. The last run's windows go back where they
// were. The focus they had when they closed says nothing about now, so the caller says
// whether they take it.
func (c *Claim) KeepWindows(focused bool) {
	c.keepWindows = true
	data, err := os.ReadFile(c.WindowState())
	if err != nil {
		return
	}
	var places map[string]map[string]any
	if json.Unmarshal(data, &places) != nil {
		return
	}
	for _, place := range places {
		place["focused"] = focused
	}
	if data, err = json.Marshal(places); err == nil {
		_ = os.WriteFile(c.WindowState(), data, 0o600)
	}
}

// RunningError is why a project cannot be claimed.
type RunningError struct{ Run Run }

func (e *RunningError) Error() string {
	return fmt.Sprintf("wails3 dev is already running this project (process %d). Stop it first, so that you do not get two windows", e.Run.PID)
}

// file is where a project's run is recorded. It is outside the project so that it
// never reaches Git or the file watcher.
func file(project string) (string, error) {
	absolute, err := filepath.Abs(project)
	if err != nil {
		return "", err
	}
	if real, err := filepath.EvalSymlinks(absolute); err == nil {
		absolute = real
	}
	cache, err := os.UserCacheDir()
	if err != nil {
		cache = os.TempDir()
	}
	name := sha256.Sum256([]byte(absolute))
	return filepath.Join(cache, "Wails", "dev", hex.EncodeToString(name[:16])+".json"), nil
}

// Find reports the run holding a project. A record nothing answers for is removed.
func Find(project string) (Run, bool) {
	path, err := file(project)
	if err != nil {
		return Run{}, false
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return Run{}, false
	}
	var run Run
	if json.Unmarshal(data, &run) != nil || !run.alive() {
		os.Remove(path)
		return Run{}, false
	}
	return run, true
}

// alive asks the port who it is, as another program may have it by now.
func (r Run) alive() bool {
	connection, err := r.connect()
	if err != nil {
		return false
	}
	connection.Close()
	return true
}

func (r Run) connect() (net.Conn, error) {
	connection, err := net.DialTimeout("tcp", r.Address, answerWait)
	if err != nil {
		return nil, err
	}
	connection.SetDeadline(time.Now().Add(answerWait))
	greeting, err := bufio.NewReader(connection).ReadString('\n')
	if err != nil || strings.TrimSpace(greeting) != strconv.Itoa(r.PID) {
		connection.Close()
		return nil, errors.New("that port is not this run")
	}
	return connection, nil
}

// Stop asks the run to end and waits for it to.
func (r Run) Stop() error {
	connection, err := r.connect()
	if err != nil {
		return nil // it has already gone
	}
	_, err = fmt.Fprintln(connection, r.Token)
	connection.Close()
	if err != nil {
		return err
	}
	for deadline := time.Now().Add(stopWait); time.Now().Before(deadline); time.Sleep(50 * time.Millisecond) {
		if !r.alive() {
			return nil
		}
	}
	return fmt.Errorf("wails3 dev (process %d) did not stop", r.PID)
}

// Take claims a project for this process, or returns a *RunningError naming the run
// that has it. A run nobody can find later is no worse than before this existed, so
// failing to record one is not an error: the claim is then nil, which is usable.
func Take(project string) (*Claim, error) {
	if run, ok := Find(project); ok {
		return nil, &RunningError{Run: run}
	}
	path, err := file(project)
	if err != nil {
		return nil, nil
	}
	secret := make([]byte, 16)
	if _, err := rand.Read(secret); err != nil {
		return nil, nil
	}
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, nil
	}
	run := Run{PID: os.Getpid(), Address: listener.Addr().String(), Token: hex.EncodeToString(secret)}
	data, err := json.Marshal(run)
	if err == nil {
		err = os.MkdirAll(filepath.Dir(path), 0o700)
	}
	if err == nil {
		err = os.WriteFile(path, data, 0o600)
	}
	if err != nil {
		listener.Close()
		return nil, nil
	}
	claim := &Claim{listener: listener, file: path, stopped: make(chan struct{})}
	go claim.serve(run)
	return claim, nil
}

func (c *Claim) serve(run Run) {
	for {
		connection, err := c.listener.Accept()
		if err != nil {
			return
		}
		go func() {
			defer connection.Close()
			connection.SetDeadline(time.Now().Add(answerWait))
			fmt.Fprintln(connection, run.PID)
			token, err := bufio.NewReader(connection).ReadString('\n')
			if err == nil && strings.TrimSpace(token) == run.Token {
				c.once.Do(func() { close(c.stopped) })
			}
		}()
	}
}

// Stopped is closed when another process asks this run to end.
func (c *Claim) Stopped() <-chan struct{} {
	if c == nil {
		return nil
	}
	return c.stopped
}

// Release gives the project up.
func (c *Claim) Release() {
	if c == nil {
		return
	}
	c.listener.Close()
	os.Remove(c.file)
	if !c.keepWindows {
		os.Remove(c.WindowState())
	}
}
