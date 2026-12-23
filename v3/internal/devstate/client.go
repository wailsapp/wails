package devstate

import (
	"bufio"
	"net"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

// stateWait bounds how long a starting build waits for its state: the broker's own
// wait for the build it replaces, and a little more.
const stateWait = collectWait + 500*time.Millisecond

// Client is an application's side. Its methods are safe on a nil Client, which is
// what an application started without a broker has.
type Client struct {
	conn net.Conn
	mu   sync.Mutex // writes, and collect

	collect func() *Snapshot

	wantOnce sync.Once
	state    chan message
	got      *Snapshot
	reason   string
}

var (
	connectOnce sync.Once
	current     *Client
)

// Connect returns this process's connection to the broker that started it, opening it
// the first time, or nil when there is none.
func Connect() *Client {
	connectOnce.Do(func() { current = dial(os.Getenv(Env), os.Getenv(LaunchEnv)) })
	return current
}

// Dial connects as the given launch, as Connect does from the environment. It is for
// tests that play two builds in one process.
func Dial(env string, launch int) *Client { return dial(env, strconv.Itoa(launch)) }

func dial(env, launch string) *Client {
	token, address, ok := strings.Cut(env, "@")
	n, err := strconv.Atoi(launch)
	if !ok || token == "" || err != nil || n <= 0 {
		return nil
	}
	conn, err := net.DialTimeout("tcp", address, 300*time.Millisecond)
	if err != nil {
		return nil
	}
	c := &Client{conn: conn, state: make(chan message, 1)}
	if writeMessage(conn, message{Type: msgHello, Token: token, Launch: n}) != nil {
		conn.Close()
		return nil
	}
	go c.read()
	return c
}

// Serve sets what collects a snapshot when the broker asks for one, which happens
// when a rebuild is about to replace this build.
func (c *Client) Serve(collect func() *Snapshot) {
	if c == nil {
		return
	}
	c.mu.Lock()
	c.collect = collect
	c.mu.Unlock()
}

// State returns what the build this one replaces handed over, asking the first time
// and waiting a little for it. It is nil on a first run, after a failed or fresh
// rebuild, and when there is no broker. reason is set only when wails3 dev did not
// answer, which this build has to report itself.
func (c *Client) State() (state *Snapshot, reason string) {
	if c == nil {
		return nil, ""
	}
	c.wantOnce.Do(func() {
		c.mu.Lock()
		err := writeMessage(c.conn, message{Type: msgWant})
		c.mu.Unlock()
		if err != nil {
			return
		}
		select {
		case m := <-c.state:
			// wails3 dev has already told the developer why, when there is a reason.
			c.got = m.State
		case <-time.After(stateWait):
			c.reason = "wails3 dev did not answer in time, so this build started fresh"
		}
	})
	return c.got, c.reason
}

// Note shows a line to the developer in wails3 dev's output.
func (c *Client) Note(text string) {
	if c == nil || text == "" {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	_ = writeMessage(c.conn, message{Type: msgNote, Text: text})
}

func (c *Client) read() {
	reader := bufio.NewReader(c.conn)
	for {
		m, err := readMessage(reader, 0, c.conn)
		if err != nil {
			return
		}
		switch m.Type {
		case msgState:
			select {
			case c.state <- m:
			default:
			}
		case msgSnapshot:
			go c.answer(m.ID)
		}
	}
}

func (c *Client) answer(id int) {
	c.mu.Lock()
	collect := c.collect
	c.mu.Unlock()
	var state *Snapshot
	if collect != nil {
		state = collect()
	}
	if state == nil {
		state = &Snapshot{}
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	_ = writeMessage(c.conn, message{Type: msgSnapshot, ID: id, State: state})
}
