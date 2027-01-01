package viewtrace

import (
	"bufio"
	"encoding/json"
	"io"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"
)

// runGap separates one run from the next on a Log's time axis. Runs are not
// compared: a clock says nothing about what happened between them.
const runGap = int64(250 * time.Millisecond)

// maxTime bounds a time read from a file, so that arithmetic on it cannot overflow.
const maxTime = int64(1) << 56

// redactedError stands in for an error that a secret may have reached.
const redactedError = "redacted"

// Item is a record as a reader holds it.
type Item struct {
	Record
	// Pos is its place in the Log, counting every record the Log has been given.
	Pos uint64
	// Run counts the recording's sessions from 1. Seq and Cause mean something only
	// within a run: each process starts them again.
	Run int
	// At is its time on the Log's axis, in nanoseconds. It never goes backwards.
	At int64
	// End is the Pos of an action start's end record. Start is the Pos of an action
	// end's start. Either is 0 until there is one, and may have left the Log.
	End, Start uint64

	seq uint64 // Seq, or the last one before a record that has none
}

// Log is the latest records of a recording, however many runs wrote it, in the order
// they happened. Records older than its capacity leave it. It is for one goroutine.
type Log struct {
	ring    []Item
	first   uint64 // the Pos Clear left off at
	next    uint64 // the Pos of the next record
	run     int
	base    int64 // At of the current run's Time 0
	last    int64 // At of the newest record
	lastSeq uint64
	secret  map[string]bool
}

// NewLog returns a Log holding the latest capacity records.
func NewLog(capacity int) *Log {
	return &Log{ring: make([]Item, capacity), first: 1, next: 1, secret: map[string]bool{}}
}

// Oldest is the Pos of the first record held. With nothing held it is past Newest.
func (l *Log) Oldest() uint64 {
	if size := uint64(len(l.ring)); l.next-l.first > size {
		return l.next - size
	}
	return l.first
}

// Newest is the Pos of the latest record, or 0 when none was ever added.
func (l *Log) Newest() uint64 { return l.next - 1 }

// Len is how many records are held.
func (l *Log) Len() int { return int(l.next - l.Oldest()) }

// Runs is how many sessions the Log has seen.
func (l *Log) Runs() int { return l.run }

// Item returns the record at pos, or nil if it left the Log or never was.
func (l *Log) Item(pos uint64) *Item {
	if pos == 0 || pos < l.Oldest() || pos >= l.next {
		return nil
	}
	return &l.ring[pos%uint64(len(l.ring))]
}

// Find returns the Pos of a run's record, or 0 if it is not held. Runs are in order,
// and sequence numbers within them, so this is a binary search.
func (l *Log) Find(run int, seq uint64) uint64 {
	oldest, count := l.Oldest(), l.Len()
	at := sort.Search(count, func(i int) bool {
		item := l.Item(oldest + uint64(i))
		return item.Run > run || item.Run == run && item.seq >= seq
	})
	if at < count {
		if item := l.Item(oldest + uint64(at)); item.Run == run && item.Seq == seq {
			return item.Pos
		}
	}
	return 0
}

// Add takes the next record of the recording and returns its Pos.
func (l *Log) Add(record Record) uint64 {
	if record.Kind == KindSession || l.run == 0 || record.Seq != 0 && record.Seq <= l.lastSeq {
		l.startRun()
	}
	record.Time = min(max(record.Time, 0), maxTime)
	if record.Kind != KindDropped {
		// Follow times a dropped record when it writes it, after what it precedes.
		l.last = max(l.last, l.base+record.Time)
		l.lastSeq = record.Seq
	}
	pos := l.next
	l.next++
	l.ring[pos%uint64(len(l.ring))] = Item{Record: record, Pos: pos, Run: l.run, At: l.last, seq: l.lastSeq}
	item := l.Item(pos)
	if record.Kind == KindAction && record.Phase == PhaseEnd {
		if start := l.Item(l.Find(l.run, record.Cause)); start != nil && start.Kind == KindAction && start.Pos != pos {
			item.Start, start.End = start.Pos, pos
		}
	}
	l.keepSecrets(item)
	return pos
}

func (l *Log) startRun() {
	if l.run > 0 {
		l.base = min(l.last+runGap, maxTime)
		l.last = l.base
	}
	l.run++
	l.lastSeq = 0
}

// secretKey names what the same secret goes by in other records of a run.
func secretKey(item *Item) string {
	run := strconv.Itoa(item.Run) + "\x00"
	switch {
	case item.Kind == KindProperty:
		return run + "property\x00" + item.Name
	case item.Kind == KindEvent:
		return run + "node\x00" + item.View + "\x00" + item.Node
	case item.Kind == KindAction && item.Arg != "":
		return run + "property\x00" + item.Arg
	}
	return ""
}

// keepSecrets applies what Recorder.Scrub does to what it holds. Scrub cannot reach a
// line already in a file, so a value that turned secret after it was recorded would
// still be there for a reader to show, and to save again.
func (l *Log) keepSecrets(item *Item) {
	if !item.Redacted && len(l.secret) == 0 {
		return
	}
	key := secretKey(item)
	if key == "" {
		return
	}
	if l.secret[key] {
		item.redact()
		return
	}
	if item.Redacted {
		l.secret[key] = true
		for pos := l.Oldest(); pos < item.Pos; pos++ {
			if earlier := l.Item(pos); earlier.Run == item.Run && secretKey(earlier) == key {
				earlier.redact()
			}
		}
	}
}

func (i *Item) redact() {
	i.Value, i.Before, i.After, i.In, i.Out, i.Redacted = nil, nil, nil, nil, nil, true
	if i.Error != "" {
		i.Error = redactedError
	}
	if i.Panic != "" {
		i.Panic = redactedError
	}
}

// Clear forgets every record. Positions carry on, so one held elsewhere stays gone.
func (l *Log) Clear() {
	l.first = l.next
	clear(l.ring)
	l.secret = map[string]bool{}
}

// Records returns a copy of what the Log holds. The values inside are not changed
// once recorded, so the copy can be written on another goroutine.
func (l *Log) Records() []Record {
	records := make([]Record, 0, l.Len())
	for pos := l.Oldest(); pos <= l.Newest(); pos++ {
		records = append(records, l.Item(pos).Record)
	}
	return records
}

// WriteRecords writes records as a recording, one line each, which is the format a
// run writes and Decode reads.
func WriteRecords(w io.Writer, records []Record) error {
	buffered := bufio.NewWriter(w)
	encoder := json.NewEncoder(buffered)
	encoder.SetEscapeHTML(false)
	for i := range records {
		if err := encoder.Encode(&records[i]); err != nil {
			return err
		}
	}
	return buffered.Flush()
}

// FormatValue shows a value as text, and says if it was cut.
func FormatValue(value *Value) string {
	if value == nil {
		return "nothing"
	}
	var text string
	switch data := value.Data.(type) {
	case string:
		text = data
		if value.Type == "string" {
			text = strconv.Quote(data)
		}
	case bool:
		text = strconv.FormatBool(data)
	case float64:
		text = strconv.FormatFloat(data, 'g', -1, 64)
	case nil:
		text = "null"
	default:
		encoded, err := json.Marshal(data)
		text = string(encoded)
		if err != nil {
			text = value.Type
		}
	}
	if value.Length > 0 {
		unit := "bytes"
		if strings.HasPrefix(value.Type, "[]") {
			unit = "items"
		}
		text += " … cut, " + strconv.Itoa(value.Length) + " " + unit + " in all"
	}
	return text
}

// Source says how a PropertyState is known.
type Source string

const (
	// FromChange means the value is what the property last changed to.
	FromChange Source = "changed"
	// FromNext means the property did not change until later, so the value is what
	// that change found there.
	FromNext Source = "next"
)

// PropertyState is one property's value at a moment.
type PropertyState struct {
	Name  string
	Value *Value
	// Redacted means the property is secret and the value was not stored.
	Redacted bool
	Source   Source
	Seq      uint64 // the record it is known from
}

// State is what is known of a run's properties at one record. It holds only what the
// recording held: nothing is run again.
type State struct {
	Properties []PropertyState
	// Horizon is the Seq of the run's oldest held record, when older ones have gone. A
	// property that last changed before it may be missing.
	Horizon uint64
}

// StateAt rebuilds the properties as they were just after the record at pos.
func (l *Log) StateAt(pos uint64) State {
	anchor := l.Item(pos)
	if anchor == nil {
		return State{}
	}
	var state State
	seen := map[string]bool{}
	note := func(item *Item, value *Value, source Source) {
		if !seen[item.Name] {
			seen[item.Name] = true
			state.Properties = append(state.Properties, PropertyState{item.Name, value, item.Redacted, source, item.Seq})
		}
	}
	oldest := l.Oldest()
	for at := pos; at >= oldest; at-- {
		item := l.Item(at)
		if item.Run != anchor.Run {
			break
		}
		if item.Kind == KindProperty {
			note(item, item.After, FromChange)
		}
		if at == oldest && item.Seq > 1 {
			state.Horizon = item.Seq
		}
	}
	for at := pos + 1; at <= l.Newest(); at++ {
		item := l.Item(at)
		if item.Run != anchor.Run {
			break
		}
		if item.Kind == KindProperty {
			note(item, item.Before, FromNext)
		}
	}
	slices.SortFunc(state.Properties, func(a, b PropertyState) int { return strings.Compare(a.Name, b.Name) })
	return state
}
