package viewtrace

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"os"
	"sync"
	"sync/atomic"
	"time"
)

// maxLine bounds one line of a recording. MaxBytes keeps a real record well under
// it, so a longer line is not a recording's.
const maxLine = 1 << 20

// TailPoll is how often a Tail looks for more of the file.
const TailPoll = 100 * time.Millisecond

// splitter finds the lines in what a file gives up in pieces.
type splitter struct {
	partial  []byte
	skipping bool // the line so far was too long, so the rest of it goes too
	bad      int
}

func (s *splitter) feed(chunk []byte, line func([]byte)) {
	for len(chunk) > 0 {
		end := bytes.IndexByte(chunk, '\n')
		if end < 0 {
			if !s.skipping {
				s.partial = append(s.partial, chunk...)
				if len(s.partial) > maxLine {
					s.partial, s.skipping = s.partial[:0], true
					s.bad++
				}
			}
			return
		}
		if !s.skipping {
			if len(s.partial) > 0 {
				s.partial = append(s.partial, chunk[:end]...)
				line(s.partial)
				s.partial = s.partial[:0]
			} else {
				line(chunk[:end])
			}
		}
		s.skipping = false
		chunk = chunk[end+1:]
	}
}

// decode reads one record. Blank lines are not records.
func (s *splitter) decode(line []byte, add func(Record)) {
	if len(bytes.TrimSpace(line)) == 0 {
		return
	}
	var record Record
	if err := json.Unmarshal(line, &record); err != nil || record.Kind == "" {
		s.bad++
		return
	}
	add(record)
}

// Decode reads a recording from r and passes each record to add. It returns how
// many lines were not records.
func Decode(r io.Reader, add func(Record)) (bad int, err error) {
	var lines splitter
	chunk := make([]byte, 64*1024)
	for {
		n, err := r.Read(chunk)
		lines.feed(chunk[:n], func(line []byte) { lines.decode(line, add) })
		if errors.Is(err, io.EOF) {
			// A process that died mid-write leaves a last line with no end.
			lines.decode(lines.partial, add)
			return lines.bad, nil
		}
		if err != nil {
			return lines.bad, err
		}
	}
}

// Tail reads a recording while a run writes it. The file need not exist yet: it
// appears when the run first has something to record. A second run appending to
// the file arrives as more records, after its own KindSession record.
type Tail struct {
	path    string
	stop    chan struct{}
	stopped sync.Once
	ended   atomic.Bool

	mu      sync.Mutex
	pending []Record
	lost    uint64
}

// TailFile starts reading path on its own goroutine.
func TailFile(path string) *Tail {
	t := &Tail{path: path, stop: make(chan struct{})}
	go t.run()
	return t
}

// Drain returns the records read since the last call, and how many were lost
// because nothing drained them in time.
func (t *Tail) Drain() (records []Record, lost uint64) {
	t.mu.Lock()
	defer t.mu.Unlock()
	records, lost = t.pending, t.lost
	t.pending, t.lost = nil, 0
	return records, lost
}

// Stop has the Tail read what the file holds and finish. It does not wait.
func (t *Tail) Stop() { t.stopped.Do(func() { close(t.stop) }) }

// Done reports that the Tail has finished, so a Drain after this is the last.
func (t *Tail) Done() bool { return t.ended.Load() }

func (t *Tail) run() {
	defer t.ended.Store(true)
	var lines splitter
	var offset int64
	chunk := make([]byte, 64*1024)
	add := func(record Record) {
		t.mu.Lock()
		defer t.mu.Unlock()
		// The newest matter most, and a run can always be ahead of the reader.
		if len(t.pending) >= SessionCapacity {
			t.pending = t.pending[1:]
			t.lost++
		}
		t.pending = append(t.pending, record)
	}
	timer := time.NewTicker(TailPoll)
	defer timer.Stop()
	for {
		stopping := false
		select {
		case <-t.stop:
			stopping = true
		case <-timer.C:
		}
		offset = t.read(&lines, offset, chunk, add)
		if stopping {
			lines.decode(lines.partial, add)
			return
		}
	}
}

// read takes what has been added to the file since offset. Opening it each time
// leaves a Windows host free to delete it, and costs nothing while it has not grown.
func (t *Tail) read(lines *splitter, offset int64, chunk []byte, add func(Record)) int64 {
	info, err := os.Stat(t.path)
	if err != nil || info.Size() == offset {
		return offset
	}
	if info.Size() < offset {
		offset = 0 // Something truncated it, so what is there now is all new.
		*lines = splitter{}
	}
	file, err := os.Open(t.path)
	if err != nil {
		return offset
	}
	defer file.Close()
	for {
		n, err := file.ReadAt(chunk, offset)
		offset += int64(n)
		lines.feed(chunk[:n], func(line []byte) { lines.decode(line, add) })
		if err != nil {
			return offset
		}
	}
}
