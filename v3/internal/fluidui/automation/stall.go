package automation

import (
	"encoding/json"
	"fmt"
	"math"
	"time"

	"github.com/wailsapp/wails/v3/internal/devstate"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// A window that is covered or minimised may get no frame callbacks (Wayland sends
// none), so Update stops and a request waits for nothing. After stallAfter without
// an Update, the tools that only read answer from a snapshot taken at the end of an
// Update, and the others fail at once, instead of both waiting 30 seconds.
const (
	stallAfter    = 2 * time.Second
	stallCheck    = 250 * time.Millisecond
	snapshotEvery = 250 * time.Millisecond
)

// raiseReply is what raise_window says: the window system decides.
const raiseReply = "Asked the window system to raise and focus the window. It may refuse: GNOME on Wayland ignores a program's request for focus. If the window did not come forward, bring it forward by hand, then retry."

// frameSnapshot is what the read-only tools answer from while the window is not
// drawing. The UI is not safe to read from a transport goroutine, so the render
// thread copies what is wanted.
type frameSnapshot struct {
	at         time.Time
	inspect    map[string]any
	properties []devstate.Property
	propsErr   error
}

func (s *Session) clock() time.Time {
	if s.now != nil {
		return s.now()
	}
	return time.Now()
}

// frameStarted notes that the UI loop is alive.
func (s *Session) frameStarted() {
	now := s.clock()
	s.frameMu.Lock()
	s.lastUpdate = now
	s.frameMu.Unlock()
}

// refreshSnapshot runs at the end of Update, on the UI goroutine. It is limited to a
// few a second: each costs a walk of the tree.
func (s *Session) refreshSnapshot(app *fluidui.UI) {
	now := s.clock()
	s.frameMu.Lock()
	fresh := s.snapshot != nil && now.Sub(s.snapshot.at) < snapshotEvery
	s.frameMu.Unlock()
	if fresh {
		return
	}
	snap := &frameSnapshot{at: now, inspect: inspectData(app, app.Inspect())}
	snap.properties, snap.propsErr = devstate.Properties()
	s.frameMu.Lock()
	s.snapshot = snap
	s.frameMu.Unlock()
}

// stallAge reports how long since the UI loop last ran Update, and whether that is
// long enough that the window isn't drawing. Before the first Update nothing is
// stalled: a window still starting waits as it always did.
func (s *Session) stallAge() (time.Duration, bool) {
	s.frameMu.Lock()
	last := s.lastUpdate
	s.frameMu.Unlock()
	if last.IsZero() {
		return 0, false
	}
	age := s.clock().Sub(last)
	return age, age > stallAfter
}

func stalledError(method string, age time.Duration) error {
	return fmt.Errorf("the window isn't drawing (covered or minimised?): no frame for %.1fs, and %s needs one. Bring the window forward (raise_window may be ignored by the window system) and retry. inspect, list_properties, get_property and frame_timing still answer from the last drawn frame", age.Seconds(), method)
}

// answerStalled runs on a transport goroutine and touches no UI state.
func (s *Session) answerStalled(method string, args json.RawMessage, age time.Duration) (Reply, error) {
	s.frameMu.Lock()
	snap := s.snapshot
	s.frameMu.Unlock()
	var data any
	switch method {
	case "inspect":
		if err := decode(args, &struct{}{}); err != nil {
			return Reply{}, err
		}
		if snap == nil {
			return Reply{}, noFrameError(age)
		}
		data = snap.inspect
	case "list_properties", "get_property":
		if snap == nil {
			return Reply{}, noFrameError(age)
		}
		if snap.propsErr != nil {
			return Reply{}, snap.propsErr
		}
		if method == "list_properties" {
			if err := decode(args, &struct{}{}); err != nil {
				return Reply{}, err
			}
			data = map[string]any{"properties": snap.properties}
			break
		}
		var query struct {
			Name string `json:"name"`
		}
		if err := decode(args, &query); err != nil {
			return Reply{}, err
		}
		found := false
		for _, p := range snap.properties {
			if p.Name == query.Name {
				data, found = p, true
			}
		}
		if !found {
			return Reply{}, fmt.Errorf("no property is named %s", query.Name)
		}
	case frameTimingTool:
		var query struct {
			Reset bool `json:"reset"`
		}
		if err := decode(args, &query); err != nil {
			return Reply{}, err
		}
		if query.Reset {
			return Reply{}, stalledError("frame_timing with reset", age)
		}
		s.frameMu.Lock()
		data = s.frames.timing()
		s.frameMu.Unlock()
	default:
		return Reply{}, stalledError(method, age)
	}
	return markStale(data, age)
}

func noFrameError(age time.Duration) error {
	return fmt.Errorf("the window isn't drawing (covered or minimised?): no frame has been drawn in %.1fs, so there is nothing to read yet. Bring the window forward and retry", age.Seconds())
}

// markStale adds to a reply that it is from the last drawn frame, not the live UI.
func markStale(data any, age time.Duration) (Reply, error) {
	raw, err := json.Marshal(data)
	if err != nil {
		return Reply{}, err
	}
	var fields map[string]any
	if err := json.Unmarshal(raw, &fields); err != nil {
		return Reply{}, err
	}
	fields["stale"] = true
	fields["last_frame_age_ms"] = math.Round(float64(age) / float64(time.Millisecond))
	fields["stale_note"] = "The window isn't drawing (covered or minimised?). This is from the last drawn frame, not the live UI."
	return Reply{Data: fields}, nil
}
