package events

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"sync"
)

// WireEnv asks wails3 to speak this protocol: events on stdout, and the end of stdin
// cancels the build. It is how a tool uses a wails3 as its build engine.
const WireEnv = "WAILS_WAKE_EVENTS"

// sentinel marks a line as an event. ASCII Unit Separator does not occur in ordinary
// output, so an event cannot be mistaken for what a command printed, or the reverse.
const sentinel = "\x1fwake-event\x1f"

// Encode renders an event as a line, with no ending.
func Encode(event Event) (string, error) {
	data, err := json.Marshal(event)
	if err != nil {
		return "", fmt.Errorf("encode %s event: %w", event.Kind, err)
	}
	return sentinel + string(data), nil
}

// Decode reads a line. ok is false for a line that is not an event. An application's
// output can leave an unfinished line in front of an event, which is handed back as
// before, for the Console.
func Decode(line string) (event Event, before string, ok bool) {
	at := strings.Index(line, sentinel)
	if at < 0 {
		return Event{}, "", false
	}
	if err := json.Unmarshal([]byte(line[at+len(sentinel):]), &event); err != nil {
		return Event{}, "", false
	}
	return event, line[:at], true
}

// Emitter is a Hook that writes events to w, each as one write.
func Emitter(w io.Writer) Hook {
	var mu sync.Mutex
	return func(event Event) {
		line, err := Encode(event)
		if err != nil {
			return
		}
		mu.Lock()
		defer mu.Unlock()
		_, _ = io.WriteString(w, line+"\n")
	}
}
