package viewtrace

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"slices"
	"sync"
	"sync/atomic"
	"time"
)

// MaxPage bounds one read, and so how long a reader can hold up a writer.
const MaxPage = 1000

// Recorder is a fixed ring of records. It may be used from any goroutine. The
// only wait in Add is a lock held to copy one record, or by a reader to copy one
// page, so it is safe on the render thread: encoding and I/O happen in Follow.
type Recorder struct {
	start time.Time
	wake  chan struct{}
	// delivering is the event a render thread is handing to its handlers.
	delivering atomic.Uint64
	truncated  atomic.Uint64
	failed     atomic.Uint64

	mu      sync.Mutex
	ring    []Record
	last    uint64
	running []uint64 // the starts of actions that have not ended, oldest first
}

// New returns a recorder holding the latest capacity records.
func New(capacity int) *Recorder {
	r := &Recorder{start: time.Now(), wake: make(chan struct{}, 1), ring: make([]Record, capacity)}
	r.Add(Record{Kind: KindSession, Format: Format, Wall: r.start.Format(time.RFC3339Nano), PID: os.Getpid()})
	return r
}

// Add stores a record and returns its Seq. A property record with no Cause is
// attributed to what is running. A record with no View takes its Cause's.
func (r *Recorder) Add(record Record) uint64 {
	r.mu.Lock()
	r.last++
	record.Seq = r.last
	record.Time = int64(time.Since(r.start))
	switch {
	case record.Kind == KindProperty:
		r.attribute(&record)
	case record.Kind == KindAction && record.Phase == PhaseStart:
		r.running = append(r.running, record.Seq)
	case record.Kind == KindAction && record.Phase == PhaseEnd:
		if index := slices.Index(r.running, record.Cause); index >= 0 {
			r.running = slices.Delete(r.running, index, index+1)
		}
	}
	if record.View == "" && record.Cause != 0 && record.Cause >= r.oldest() {
		record.View = r.ring[r.slot(record.Cause)].View
	}
	r.ring[r.slot(record.Seq)] = record
	r.mu.Unlock()
	select {
	case r.wake <- struct{}{}:
	default:
	}
	return record.Seq
}

// attribute names what was running. Go cannot say which goroutine called Set, so
// without a Cause from the caller this is a coincidence in time, and says so. An
// event being delivered comes first: that takes microseconds, where an action may
// run for seconds. An action that event started comes before it, though: it may
// already be running before the delivery ends, and its own Cause leads back to
// the event, so the chain keeps both.
func (r *Recorder) attribute(record *Record) {
	if record.Cause != 0 {
		record.Attribution = Certain
		return
	}
	var candidates []uint64
	event := r.delivering.Load()
	for _, action := range slices.Backward(r.running) {
		if event != 0 && action >= r.oldest() && r.ring[r.slot(action)].Cause == event {
			candidates = append(candidates, action)
		}
	}
	if event != 0 {
		candidates = append(candidates, event)
	}
	for _, action := range slices.Backward(r.running) {
		if !slices.Contains(candidates, action) {
			candidates = append(candidates, action)
		}
	}
	if len(candidates) == 0 {
		record.Attribution = Background
		return
	}
	record.Attribution, record.Cause = During, candidates[0]
	if len(candidates) > 1 {
		record.Also = candidates[1:]
	}
}

// Delivering says which event is being handed to its handlers, or 0 when none is.
func (r *Recorder) Delivering(event uint64) { r.delivering.Store(event) }

// Current is the event being handed to its handlers, or 0 when none is.
func (r *Recorder) Current() uint64 { return r.delivering.Load() }

// Scrub clears the values of every held record that match selects. A record
// already written by Follow stays written.
func (r *Recorder) Scrub(match func(*Record) bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for seq := r.oldest(); seq <= r.last; seq++ {
		record := &r.ring[r.slot(seq)]
		if (record.Value != nil || record.Before != nil || record.After != nil || record.In != nil || record.Out != nil) && match(record) {
			record.Value, record.Before, record.After, record.In, record.Out, record.Redacted = nil, nil, nil, nil, nil, true
		}
	}
}

// Guard, deferred, stops a failure while recording from reaching the application.
func (r *Recorder) Guard() {
	if recover() != nil {
		r.failed.Add(1)
	}
}

func (r *Recorder) slot(seq uint64) uint64 { return seq % uint64(len(r.ring)) }

func (r *Recorder) oldest() uint64 {
	if size := uint64(len(r.ring)); r.last > size {
		return r.last - size + 1
	}
	return 1
}

// Since returns the records after the given Seq, oldest first: at most limit of
// them, or MaxPage if limit is out of that range.
func (r *Recorder) Since(since uint64, limit int) Page {
	if limit <= 0 || limit > MaxPage {
		limit = MaxPage
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	oldest := r.oldest()
	page := Page{Records: []Record{}, Next: since, Latest: r.last, Dropped: oldest - 1,
		Truncated: r.truncated.Load(), Failed: r.failed.Load(), Capacity: len(r.ring)}
	first := since + 1
	if first < oldest {
		page.Missed = oldest - first
		first = oldest
	}
	for seq := first; seq <= r.last && len(page.Records) < limit; seq++ {
		page.Records = append(page.Records, r.ring[r.slot(seq)])
		page.Next = seq
	}
	return page
}

// Follow writes every record to w as one line of JSON, as soon as it is recorded,
// until stop closes. A nil stop never closes. Records that the writer falls too
// far behind to see are counted in a KindDropped line. It returns w's error.
func (r *Recorder) Follow(w io.Writer, stop <-chan struct{}) error {
	var since uint64
	var lines bytes.Buffer
	encoder := json.NewEncoder(&lines)
	encoder.SetEscapeHTML(false)
	stopping := false
	for {
		page := r.Since(since, MaxPage)
		since = page.Next
		lines.Reset()
		if page.Missed > 0 {
			_ = encoder.Encode(Record{Kind: KindDropped, Time: int64(time.Since(r.start)), Dropped: page.Missed})
		}
		for i := range page.Records {
			if encoder.Encode(&page.Records[i]) != nil {
				r.failed.Add(1)
			}
		}
		if lines.Len() > 0 {
			if _, err := w.Write(lines.Bytes()); err != nil {
				return err
			}
		}
		switch {
		case len(page.Records) == MaxPage:
		case stopping:
			return nil
		default:
			select {
			case <-r.wake:
			case <-stop:
				stopping = true
			}
		}
	}
}
