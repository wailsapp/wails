// Package hostinput joins browser key edges and native editing states in their
// publication order. It is dormant unless a host explicitly owns a Stream.
package hostinput

import "sync"

type Event struct {
	Sequence, Scope                                 uint64
	PhysicalText, PhysicalCommand, Trusted          bool
	Key                                             int
	Code, Text                                      string
	Down, Repeat, Control, Shift, Alt, Meta         bool
	TextOwned, Composing, Passthrough, CommandOwned bool
}

var queue struct {
	sync.Mutex
	generation, owner, published, epoch uint64
	cancelled                           bool
	pending                             int
	events                              []Event
}

// Bound the whole publication batch, including native states without key mirrors.
// Overflow cancels the batch; it never delivers a partial command sequence.
const maxPending = 4096

type Batch struct {
	Events        []Event
	Before, Epoch uint64
	Cancelled     bool
}

// Stream is an exclusive registration, not an event or gesture identity.
type Stream struct{ owner uint64 }

func Register() *Stream {
	queue.Lock()
	defer queue.Unlock()
	queue.generation++
	queue.owner = queue.generation
	queue.epoch++
	queue.cancelled, queue.pending = false, 0
	clear(queue.events)
	queue.events = nil
	return &Stream{owner: queue.owner}
}

func (s *Stream) Active() bool {
	queue.Lock()
	defer queue.Unlock()
	return s != nil && queue.owner == s.owner
}

func (s *Stream) Close() {
	queue.Lock()
	defer queue.Unlock()
	if s != nil && queue.owner == s.owner {
		queue.owner = 0
		clear(queue.events)
		queue.events = nil
	}
}

// Publish serializes native enqueue and its optional key mirror before exposing
// the completed sequence. enqueue may only publish native state; it must never
// call application code. Lock order is this queue, then the native state queue.
// Inactive streams still deliver native states, with sequence zero.
func Publish(event *Event, enqueue func(uint64)) {
	queue.Lock()
	defer queue.Unlock()
	sequence := uint64(0)
	if queue.owner != 0 {
		if !queue.cancelled && queue.pending == maxPending {
			cancelLocked()
		}
		sequence = queue.published + 1
	}
	if queue.owner != 0 && queue.cancelled {
		queue.published = sequence
		return
	}
	if enqueue != nil {
		enqueue(sequence)
	}
	if queue.owner == 0 {
		return
	}
	if !queue.cancelled && event != nil {
		copy := *event
		copy.Sequence = sequence
		queue.events = append(queue.events, copy)
	}
	queue.published = sequence
	if !queue.cancelled {
		queue.pending++
	}
}

func Pending() bool {
	queue.Lock()
	defer queue.Unlock()
	return queue.owner != 0 && (queue.cancelled || len(queue.events) != 0)
}

// Drain returns an exclusive upper bound on completely published input. Native
// states arriving while application callbacks run belong to the next batch.
func (s *Stream) Drain(dst []Event) Batch {
	queue.Lock()
	defer queue.Unlock()
	if s == nil || queue.owner != s.owner {
		return Batch{}
	}
	batch := Batch{Before: queue.published + 1, Epoch: queue.epoch, Cancelled: queue.cancelled}
	if !queue.cancelled {
		batch.Events = append(dst, queue.events...)
	}
	clear(queue.events)
	queue.events = queue.events[:0]
	queue.pending = 0
	return batch
}

func cancelLocked() {
	queue.epoch++
	queue.cancelled = true
	clear(queue.events)
	queue.events = nil
	queue.pending = 0
}

// Cancel revokes input ownership after browser blur, pagehide or hidden state.
// Publication remains blocked until the host cancels the old editing Target.
func Cancel() {
	queue.Lock()
	defer queue.Unlock()
	if queue.owner != 0 {
		cancelLocked()
	}
}
func Revoked() bool {
	queue.Lock()
	defer queue.Unlock()
	return queue.owner != 0 && queue.cancelled
}
func (s *Stream) Current(epoch uint64) bool {
	queue.Lock()
	defer queue.Unlock()
	return s != nil && queue.owner == s.owner && queue.epoch == epoch && !queue.cancelled
}
func (s *Stream) AcknowledgeCancellation(epoch uint64) {
	queue.Lock()
	defer queue.Unlock()
	if s != nil && queue.owner == s.owner && queue.epoch == epoch {
		queue.cancelled = false
	}
}

func PhysicalText(scope uint64, text string) {
	Publish(&Event{Scope: scope, Text: text, PhysicalText: true}, nil)
}

// Consumption captures lifetime and revocation identity, not chronological order.
// A callback replacing the registration cannot let its caller consume the new
// owner's queue or resume the old one even if no blur event occurred.
type Consumption struct{ owner, epoch uint64 }

func BeginConsumption() Consumption {
	queue.Lock()
	defer queue.Unlock()
	return Consumption{owner: queue.owner, epoch: queue.epoch}
}
func (c Consumption) Valid() bool {
	queue.Lock()
	defer queue.Unlock()
	return c.owner == queue.owner && (c.owner == 0 || c.epoch == queue.epoch && !queue.cancelled)
}
