package viewtrace

import (
	"log"
	"os"
	"sync"
	"sync/atomic"
)

// AutomationEnv is the variable that also turns recording on: see FileEnv.
const AutomationEnv = "WAILS_FLUIDUI_MCP"

// SessionCapacity is how many records a development run keeps.
const SessionCapacity = 10_000

// Session is one recording. A process has at most one, however many windows it
// opens, so a run has one sequence of numbers and one file.
type Session struct {
	Recorder *Recorder
	// File is where the recording is written, if anywhere.
	File string

	viewLoaded atomic.Bool
	follow     sync.Once
	stop, done chan struct{}
	closing    sync.Once
}

// NewSession returns a recording kept only in memory.
func NewSession(capacity int) *Session { return &Session{Recorder: New(capacity)} }

// FromEnv returns the recording the environment asks for, or nil.
func FromEnv() *Session {
	file := os.Getenv(FileEnv)
	if file == "" && os.Getenv(AutomationEnv) == "" {
		return nil
	}
	return &Session{Recorder: New(SessionCapacity), File: file}
}

var (
	fromEnv  = sync.OnceValue(FromEnv)
	replaced atomic.Pointer[*Session]
)

// Current is this process's recording, or nil when it is not recording.
func Current() *Session {
	if session := replaced.Load(); session != nil {
		return *session
	}
	return fromEnv()
}

// Use makes session the process's recording until the returned function runs. It
// is for tests, and a nil session turns recording off.
func Use(session *Session) (restore func()) {
	previous := replaced.Swap(&session)
	return func() { replaced.Store(previous) }
}

// FirstView reports whether this is the first view to load.
func (s *Session) FirstView() bool { return !s.viewLoaded.Swap(true) }

// Follow writes the recording to its file, from now on. Records already held are
// written first, so call it once whatever must stay out of the file is secret. The
// recorder never waits for it.
func (s *Session) Follow() {
	if s.File == "" {
		return
	}
	s.follow.Do(func() {
		s.stop, s.done = make(chan struct{}), make(chan struct{})
		go func() {
			defer close(s.done)
			defer s.Recorder.Guard()
			file, err := os.OpenFile(s.File, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
			if err == nil {
				defer file.Close()
				err = s.Recorder.Follow(file, s.stop)
			}
			if err != nil {
				log.Printf("view trace: %v", err)
			}
		}()
	})
}

// Close stops writing to the file, once what has been recorded is in it, and lets
// the file go, which Windows needs before anything can remove it. The recording
// itself goes on in memory. A session that never followed has nothing to close.
func (s *Session) Close() {
	if s == nil {
		return
	}
	s.follow.Do(func() {}) // a Follow after Close starts nothing
	s.closing.Do(func() {
		if s.stop != nil {
			close(s.stop)
			<-s.done
		}
	})
}

// Property records one property, under the name it was first given.
type Property struct {
	recorder *Recorder
	name     string
	secret   atomic.Bool
}

// Property starts recording a property.
func (s *Session) Property(name string, secret bool) *Property {
	traced := &Property{recorder: s.Recorder, name: name}
	traced.secret.Store(secret)
	return traced
}

// Name is what the property's records are called.
func (p *Property) Name() string { return p.name }

// MarkSecret keeps the property out of the recording.
func (p *Property) MarkSecret() {
	if !p.secret.Swap(true) {
		p.scrub()
	}
}

func (p *Property) scrub() {
	p.recorder.Scrub(func(record *Record) bool {
		return record.Kind == KindProperty && record.Name == p.name || record.Kind == KindAction && record.Arg == p.name
	})
}

// Changed records a change under the property's lock, so a property's records are
// in the order of its changes, and before any watcher can cause another. It
// returns the record's Seq, which is the cause of what the watchers do.
func (p *Property) Changed(before, after any, cause uint64) uint64 {
	defer p.recorder.Guard()
	record := Record{Kind: KindProperty, Name: p.name, Cause: cause, Redacted: p.secret.Load()}
	if !record.Redacted {
		record.Before, record.After = p.recorder.Capture(before), p.recorder.Capture(after)
	}
	seq := p.recorder.Add(record)
	// It may have turned secret meanwhile, too late for that scrub to see this.
	if !record.Redacted && p.secret.Load() {
		p.scrub()
	}
	return seq
}
