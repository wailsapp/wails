//go:build !production

package fluidui

import (
	"fmt"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewtrace"
)

// redactedText stands in for an error that a secret argument may have reached.
const redactedText = "redacted"

// recordProperty starts recording a property, if this run is recording.
func recordProperty(name string, secret bool) propertyTrace {
	session := viewtrace.Current()
	if session == nil {
		return nil
	}
	return session.Property(name, secret)
}

// uiTrace records one UI, however it was built. Every hook starts by checking
// that this run is recording.
type uiTrace struct {
	source string
	name   func(Event) (EventName, bool)
	event  uint64 // the event being delivered
}

func (t *uiTrace) nameEvents(source string, name func(Event) (EventName, bool)) {
	t.source, t.name = source, name
}

// attached runs when a binding connects. Its property's secrecy is settled by
// then, so the recording can start reaching its file.
func (t *uiTrace) attached() {
	if session := viewtrace.Current(); session != nil {
		session.Follow()
	}
}

// tracedEvent lists what a control does, as opposed to what happens to it. These
// are all the types Event.Reported can report.
func tracedEvent(kind EventType) bool {
	return kind == Click || kind == Change || kind == Commit || kind == OpenChange
}

// begin records an event about to reach its handlers, and returns what end needs.
func (t *uiTrace) begin(view *UI, event Event) (previous uint64) {
	previous = t.event
	session := viewtrace.Current()
	if session == nil || !tracedEvent(event.Type) {
		return previous
	}
	recorder := session.Recorder
	defer recorder.Guard()
	owner, entries := view.boundTo(event.ID)
	if owner == "" {
		owner = event.ID
	}
	named := EventName{Node: owner}
	if t.name != nil {
		var ok bool
		if named, ok = t.name(event); !ok {
			return previous
		}
	}
	secret := func() bool {
		widget := view.byID[event.ID]
		if named.Secret || widget != nil && widget.Password {
			return true
		}
		for _, entry := range entries {
			if entry.isSecret() {
				return true
			}
		}
		return false
	}
	session.Follow()
	record := viewtrace.Record{Kind: viewtrace.KindEvent, View: t.source, Node: named.Node, Event: string(event.Type)}
	if secret() {
		record.Redacted = event.Value != nil
	} else if named.Value != nil {
		record.Value = recorder.Capture(named.Value)
	} else if value, reported := event.Reported(); reported {
		record.Value = recorder.Capture(value)
	} else {
		record.Value = recorder.Capture(event.Value)
	}
	seq := recorder.Add(record)
	if record.Value != nil && secret() { // It may have turned secret meanwhile.
		recorder.Scrub(func(held *viewtrace.Record) bool { return held.Seq == seq })
	}
	t.event = seq
	recorder.Delivering(seq)
	return previous
}

func (t *uiTrace) end(previous uint64) {
	if session := viewtrace.Current(); session != nil {
		t.event = previous
		session.Recorder.Delivering(previous)
	}
}

// current is the event being delivered.
func (t *uiTrace) current() uint64 { return t.event }

func (t *uiTrace) sourceName() string { return t.source }

// runRecorded runs an action between its start and end records, on the queue's
// goroutine. A panic carries on to the caller, which owns reporting it.
func runRecorded(item queuedAction, run func() error) error {
	session := viewtrace.Current()
	if session == nil || item.Name == "" {
		return run()
	}
	recorder := session.Recorder
	start := recordStart(recorder, item)
	began := time.Now()
	ended := false
	defer func() {
		if ended {
			return
		}
		recovered := recover()
		failure := "runtime.Goexit"
		if recovered != nil {
			failure = fmt.Sprint(recovered)
		}
		recordEnd(recorder, item, start, time.Since(began), "", recorder.Clip(failure))
		if recovered != nil {
			panic(recovered)
		}
	}()
	err := run()
	ended = true
	failure := ""
	if err != nil {
		failure = recorder.Clip(fmt.Sprint(err))
	}
	recordEnd(recorder, item, start, time.Since(began), failure, "")
	return err
}

func recordStart(recorder *viewtrace.Recorder, item queuedAction) uint64 {
	defer recorder.Guard()
	record := viewtrace.Record{Kind: viewtrace.KindAction, Phase: viewtrace.PhaseStart, View: item.source, Name: item.Name, Cause: item.cause, Arg: item.captured.arg}
	if item.captured.secret {
		record.Redacted = item.captured.in != nil
	} else {
		record.In = recorder.Capture(item.captured.in)
	}
	return recorder.Add(record)
}

// recordEnd keeps what a secret argument may have put in an error out of the record.
func recordEnd(recorder *viewtrace.Recorder, item queuedAction, start uint64, took time.Duration, failure, panicked string) {
	defer recorder.Guard()
	record := viewtrace.Record{Kind: viewtrace.KindAction, Phase: viewtrace.PhaseEnd, View: item.source, Name: item.Name, Cause: start,
		Arg: item.captured.arg, Duration: int64(took), Error: failure, Panic: panicked}
	switch {
	case item.captured.secret && (failure != "" || panicked != ""):
		record.Redacted = true
		if failure != "" {
			record.Error = redactedText
		}
		if panicked != "" {
			record.Panic = redactedText
		}
	case failure != "":
		record.Out = recorder.Capture(failure)
	}
	recorder.Add(record)
}

// applied records a changed property reaching a control. A focused text control
// keeps what the user is typing, and takes the value on blur.
func (t *uiTrace) applied(name, node, target string, cause uint64, held bool) {
	session := viewtrace.Current()
	if session == nil || cause == 0 {
		return
	}
	defer session.Recorder.Guard()
	phase := viewtrace.PhaseApplied
	if held {
		phase = viewtrace.PhaseDeferred
	}
	session.Recorder.Add(viewtrace.Record{Kind: viewtrace.KindControl, View: t.source, Cause: cause, Name: name, Node: node, Target: target, Phase: phase})
}
