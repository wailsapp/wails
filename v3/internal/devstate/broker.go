package devstate

import (
	"bufio"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net"
	"sort"
	"sync"
	"time"
)

// collectWait bounds how long a build that is running has to hand over its state.
// One that is paused in a debugger, or stuck, is skipped and the next build starts fresh.
const collectWait = 1500 * time.Millisecond

// Broker is wails3 dev's side: it holds the connections of the builds it started, and
// passes state from the one being replaced to the one replacing it.
type Broker struct {
	listener net.Listener
	token    string
	notify   func(string)

	mu        sync.Mutex
	apps      map[int]*brokerConn // by launch
	launch    int                 // the last launch handed out
	nextID    int
	pending   *Snapshot // taken before a build that must stop first was stopped
	freshOnce bool      // the next request gets nothing
	freshAll  bool      // every request gets nothing
	closed    bool
	reported  map[string]bool // what could not be kept, said once a session
	answered  map[int]bool    // launches that have been given their state
}

type brokerConn struct {
	conn    net.Conn
	launch  int
	mu      sync.Mutex // writes
	waiting map[int]chan *Snapshot
}

// NewBroker listens on a loopback port. notify receives lines for the developer: what
// was kept and what was not.
func NewBroker(notify func(string)) (*Broker, error) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	secret := make([]byte, 16)
	if _, err := rand.Read(secret); err != nil {
		listener.Close()
		return nil, err
	}
	if notify == nil {
		notify = func(string) {}
	}
	b := &Broker{listener: listener, token: hex.EncodeToString(secret), notify: notify, apps: map[int]*brokerConn{}}
	go b.accept()
	return b, nil
}

// Env is the value of Env for the applications this broker serves.
func (b *Broker) Env() string { return b.token + "@" + b.listener.Addr().String() }

// Launch numbers the next start of the application, for LaunchEnv.
func (b *Broker) Launch() int {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.launch++
	return b.launch
}

// Fresh makes the next build start with nothing, or, with always, every build.
func (b *Broker) Fresh(always bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if always {
		b.freshAll = true
	} else {
		b.freshOnce = true
	}
	b.pending = nil
}

// Prepare takes the running build's state now, for a build that must stop before the
// next one starts. It is kept until a build that is running can be asked instead, so a
// build restored after a failed replacement gets it too.
func (b *Broker) Prepare() {
	app := b.newest(int(^uint(0) >> 1))
	if app == nil {
		return
	}
	if state := b.collect(app); state != nil {
		b.mu.Lock()
		b.pending = state
		b.mu.Unlock()
	}
}

// Retire runs before the build a new one replaced is stopped. A new build asks for
// its state once its window is being made, which a large interface can take longer to
// reach than wails3 dev takes to see the build is up; so if the newest build has not
// asked yet, the one about to stop is asked now, and what it hands over is kept for it.
func (b *Broker) Retire() {
	b.mu.Lock()
	latest, asked := b.launch, b.answered[b.launch]
	b.mu.Unlock()
	if asked {
		return
	}
	older := b.newest(latest)
	if older == nil {
		return
	}
	if state := b.collect(older); state != nil {
		b.mu.Lock()
		b.pending = state
		b.mu.Unlock()
	}
}

// Close stops listening and drops every connection.
func (b *Broker) Close() {
	b.mu.Lock()
	b.closed = true
	apps := b.apps
	b.apps = map[int]*brokerConn{}
	b.mu.Unlock()
	b.listener.Close()
	for _, app := range apps {
		app.conn.Close()
	}
}

func (b *Broker) accept() {
	for {
		conn, err := b.listener.Accept()
		if err != nil {
			return
		}
		go b.serve(conn)
	}
}

func (b *Broker) serve(conn net.Conn) {
	defer conn.Close()
	reader := bufio.NewReader(conn)
	first, err := readMessage(reader, 5*time.Second, conn)
	if err != nil || first.Type != msgHello || first.Token != b.token || first.Launch <= 0 {
		return
	}
	app := &brokerConn{conn: conn, launch: first.Launch, waiting: map[int]chan *Snapshot{}}
	b.mu.Lock()
	if b.closed {
		b.mu.Unlock()
		return
	}
	b.apps[app.launch] = app
	b.mu.Unlock()
	defer func() {
		b.mu.Lock()
		if b.apps[app.launch] == app {
			delete(b.apps, app.launch)
		}
		b.mu.Unlock()
		app.mu.Lock()
		for id, wait := range app.waiting {
			close(wait)
			delete(app.waiting, id)
		}
		app.mu.Unlock()
	}()
	for {
		m, err := readMessage(reader, 0, conn)
		if err != nil {
			return
		}
		switch m.Type {
		case msgWant:
			go b.answer(app)
		case msgSnapshot:
			app.mu.Lock()
			wait := app.waiting[m.ID]
			delete(app.waiting, m.ID)
			app.mu.Unlock()
			if wait != nil {
				wait <- m.State
				close(wait)
			}
		case msgNote:
			if m.Text != "" {
				b.notify(m.Text)
			}
		}
	}
}

// answer gives a starting build its state: from the newest build before it that is
// still running, or what Prepare took, or nothing.
func (b *Broker) answer(app *brokerConn) {
	b.mu.Lock()
	if b.answered == nil {
		b.answered = map[int]bool{}
	}
	b.answered[app.launch] = true
	fresh := b.freshAll || b.freshOnce
	b.freshOnce = false
	nothingBefore := b.pending == nil
	b.mu.Unlock()
	nothingBefore = nothingBefore && b.newest(app.launch) == nil
	if fresh {
		// On a first run there was nothing to keep, so there is nothing to say.
		reason := "started fresh, as asked"
		if nothingBefore {
			reason = ""
		}
		// The developer is told before the build is answered, as describe does,
		// so the note is never behind what the build does with the answer.
		if reason != "" {
			b.notify(reason)
		}
		app.send(message{Type: msgState, Reason: reason})
		return
	}
	var state *Snapshot
	reason := ""
	if older := b.newest(app.launch); older != nil {
		state = b.collect(older)
		if state == nil {
			reason = "the build that was running did not answer in time (paused in a debugger?), so this one started fresh"
		} else {
			b.mu.Lock()
			b.pending = nil
			b.mu.Unlock()
		}
	} else {
		b.mu.Lock()
		state = b.pending
		b.mu.Unlock()
	}
	if state != nil {
		b.describe(state)
	}
	if reason != "" {
		b.notify(reason)
	}
	app.send(message{Type: msgState, State: state, Reason: reason})
}

// describe tells the developer what is being handed over, and what could not be.
func (b *Broker) describe(state *Snapshot) {
	widgets := 0
	for _, window := range state.Windows {
		widgets += len(window.Widgets)
		if window.Focused != "" {
			widgets++
		}
	}
	if n := len(state.Properties); n > 0 || widgets > 0 {
		b.notify(fmt.Sprintf("Kept %s and %s across the rebuild", plural(n, "value"), plural(widgets, "widget state")))
	}
	dropped := append([]string(nil), state.Dropped...)
	sort.Strings(dropped)
	// What cannot be kept is the same on every save, so it is said once.
	b.mu.Lock()
	if b.reported == nil {
		b.reported = map[string]bool{}
	}
	fresh := dropped[:0]
	for _, line := range dropped {
		if !b.reported[line] {
			b.reported[line] = true
			fresh = append(fresh, line)
		}
	}
	b.mu.Unlock()
	for _, line := range fresh {
		b.notify(line)
	}
}

func plural(n int, word string) string {
	if n == 1 {
		return "1 " + word
	}
	return fmt.Sprintf("%d %ss", n, word)
}

// newest returns the running build with the highest launch below before.
func (b *Broker) newest(before int) *brokerConn {
	b.mu.Lock()
	defer b.mu.Unlock()
	var found *brokerConn
	for launch, app := range b.apps {
		if launch < before && (found == nil || launch > found.launch) {
			found = app
		}
	}
	return found
}

// collect asks a running build for its state, and waits a little for it.
func (b *Broker) collect(app *brokerConn) *Snapshot {
	b.mu.Lock()
	b.nextID++
	id := b.nextID
	b.mu.Unlock()
	wait := make(chan *Snapshot, 1)
	app.mu.Lock()
	app.waiting[id] = wait
	app.mu.Unlock()
	if err := app.send(message{Type: msgSnapshot, ID: id}); err != nil {
		return nil
	}
	select {
	case state := <-wait:
		if state == nil {
			return nil
		}
		return state
	case <-time.After(collectWait):
		app.mu.Lock()
		delete(app.waiting, id)
		app.mu.Unlock()
		return nil
	}
}

func (c *brokerConn) send(m message) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	return writeMessage(c.conn, m)
}

func writeMessage(conn net.Conn, m message) error {
	data, err := json.Marshal(m)
	if err != nil {
		return err
	}
	_ = conn.SetWriteDeadline(time.Now().Add(5 * time.Second))
	_, err = conn.Write(append(data, '\n'))
	return err
}

func readMessage(reader *bufio.Reader, wait time.Duration, conn net.Conn) (message, error) {
	if wait > 0 {
		_ = conn.SetReadDeadline(time.Now().Add(wait))
		defer conn.SetReadDeadline(time.Time{})
	}
	line, err := reader.ReadBytes('\n')
	if err != nil {
		return message{}, err
	}
	var m message
	err = json.Unmarshal(line, &m)
	return m, err
}
