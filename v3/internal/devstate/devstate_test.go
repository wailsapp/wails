package devstate

import (
	"encoding/json"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

func newBroker(t *testing.T) (*Broker, *notes) {
	t.Helper()
	n := &notes{}
	b, err := NewBroker(n.add)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(b.Close)
	return b, n
}

type notes struct {
	mu    sync.Mutex
	lines []string
}

func (n *notes) add(line string) {
	n.mu.Lock()
	defer n.mu.Unlock()
	n.lines = append(n.lines, line)
}

func (n *notes) all() string {
	n.mu.Lock()
	defer n.mu.Unlock()
	return strings.Join(n.lines, "\n")
}

func start(t *testing.T, b *Broker) *Client {
	t.Helper()
	launch := b.Launch()
	c := dial(b.Env(), strconv.Itoa(launch))
	if c == nil {
		t.Fatal("could not connect to the broker")
	}
	t.Cleanup(func() { c.conn.Close() })
	// A build has been connected for as long as it has run by the time a rebuild asks it.
	deadline := time.Now().Add(2 * time.Second)
	for {
		b.mu.Lock()
		_, ok := b.apps[launch]
		b.mu.Unlock()
		if ok {
			return c
		}
		if time.Now().After(deadline) {
			t.Fatal("the broker did not take the connection")
		}
		time.Sleep(5 * time.Millisecond)
	}
}

func counter(n int) *Snapshot {
	return &Snapshot{Properties: map[string]Value{"count": {Type: "int", JSON: json.RawMessage(strconv.Itoa(n))}}}
}

func TestTheRunningBuildHandsItsStateToTheNext(t *testing.T) {
	b, notes := newBroker(t)
	first := start(t, b)
	if state, _ := first.State(); state != nil || notes.all() != "" {
		t.Fatalf("a first run got %v (%q)", state, notes.all())
	}
	first.Serve(func() *Snapshot { return counter(177) })
	next := start(t, b)
	state, _ := next.State()
	if state == nil || string(state.Properties["count"].JSON) != "177" {
		t.Fatalf("the next build got %+v", state)
	}
	if !strings.Contains(notes.all(), "Kept 1 value") {
		t.Fatalf("the developer was not told: %q", notes.all())
	}
}

func TestAFreshRestartHandsNothingOver(t *testing.T) {
	b, notes := newBroker(t)
	first := start(t, b)
	first.Serve(func() *Snapshot { return counter(3) })
	b.Fresh(false)
	if state, _ := start(t, b).State(); state != nil || !strings.Contains(notes.all(), "started fresh") {
		t.Fatalf("a fresh restart got %+v (%q)", state, notes.all())
	}
	if state, _ := start(t, b).State(); state == nil {
		t.Fatal("only the next build was to start fresh")
	}
	b.Fresh(true)
	if state, _ := start(t, b).State(); state != nil {
		t.Fatal("--fresh still handed state over")
	}
}

func TestABuildThatStopsFirstHandsOverWhatPrepareTook(t *testing.T) {
	b, _ := newBroker(t)
	first := start(t, b)
	first.Serve(func() *Snapshot { return counter(9) })
	b.Prepare()
	first.conn.Close()
	waitGone(t, b)
	// The replacement fails and is stopped; the build restored in its place gets the
	// same state.
	for range 2 {
		c := start(t, b)
		state, _ := c.State()
		if state == nil || string(state.Properties["count"].JSON) != "9" {
			t.Fatalf("got %+v", state)
		}
		c.conn.Close()
		waitGone(t, b)
	}
}

func TestABuildThatDoesNotAnswerIsSkipped(t *testing.T) {
	b, notes := newBroker(t)
	first := start(t, b)
	first.Serve(func() *Snapshot { time.Sleep(10 * time.Second); return nil })
	began := time.Now()
	state, _ := start(t, b).State()
	if state != nil {
		t.Fatalf("got %+v", state)
	}
	if took := time.Since(began); took > stateWait {
		t.Fatalf("waited %v", took)
	}
	if !strings.Contains(notes.all(), "did not answer") {
		t.Fatalf("the developer was not told: %q", notes.all())
	}
}

func TestNoBrokerNoConnection(t *testing.T) {
	for _, env := range []string{"", "nonsense", "token@127.0.0.1:1"} {
		if c := dial(env, "1"); c != nil {
			t.Fatalf("connected with %q", env)
		}
	}
	var c *Client
	c.Serve(nil)
	c.Note("x")
	if state, reason := c.State(); state != nil || reason != "" {
		t.Fatal("a nil client returned state")
	}
}

func TestAWrongTokenIsRefused(t *testing.T) {
	b, _ := newBroker(t)
	_, address, _ := strings.Cut(b.Env(), "@")
	c := dial("wrong@"+address, strconv.Itoa(b.Launch()))
	if c == nil {
		t.Skip("the dial itself is not refused, only the hello")
	}
	defer c.conn.Close()
	if state, _ := c.State(); state != nil {
		t.Fatal("a stranger got state")
	}
}

func waitGone(t *testing.T, b *Broker) { t.Helper(); waitApps(t, b, 0) }

// waitApps waits for the broker to hold want connections.
func waitApps(t *testing.T, b *Broker, want int) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		b.mu.Lock()
		n := len(b.apps)
		b.mu.Unlock()
		if n == want {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("the closed connection was not dropped")
}

func TestWhatCannotBeKeptIsSaidOnce(t *testing.T) {
	b, notes := newBroker(t)
	for range 3 {
		c := start(t, b)
		c.State()
		c.Serve(func() *Snapshot {
			s := counter(1)
			s.Dropped = []string{"pointer: a *T does not come back the same"}
			return s
		})
	}
	start(t, b).State()
	if n := strings.Count(notes.all(), "pointer:"); n != 1 {
		t.Fatalf("said %d times:\n%s", n, notes.all())
	}
}

func TestABuildThatAsksLateGetsWhatTheRetiredBuildHeld(t *testing.T) {
	b, _ := newBroker(t)
	first := start(t, b)
	first.State()
	first.Serve(func() *Snapshot { return counter(42) })
	// The next build is up, and wails3 dev stops the first before the new window asks.
	next := start(t, b)
	b.Retire()
	first.conn.Close()
	waitApps(t, b, 1)
	if state, _ := next.State(); state == nil || string(state.Properties["count"].JSON) != "42" {
		t.Fatalf("got %+v", state)
	}
	// A build that has already asked is not asked for again.
	b.Retire()
}
