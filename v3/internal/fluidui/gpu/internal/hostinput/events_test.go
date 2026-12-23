package hostinput

import (
	"sync"
	"testing"
	"time"
)

func resetOrder(t *testing.T) *Stream {
	t.Helper()
	s := Register()
	queue.Lock()
	queue.published = 0
	queue.Unlock()
	t.Cleanup(s.Close)
	return s
}
func TestDrainWaitsForCompletePublication(t *testing.T) {
	stream := resetOrder(t)
	entered, release, done := make(chan struct{}), make(chan struct{}), make(chan struct{})
	native := uint64(0)
	go func() {
		Publish(&Event{PhysicalCommand: true}, func(seq uint64) { close(entered); <-release; native = seq })
		close(done)
	}()
	<-entered
	drained := make(chan uint64, 1)
	go func() {
		batch := stream.Drain(nil)
		events, horizon := batch.Events, batch.Before
		if len(events) != 1 || events[0].Sequence != native {
			drained <- 0
			return
		}
		drained <- horizon
	}()
	select {
	case <-drained:
		t.Fatal("drained an incompletely published command")
	case <-time.After(10 * time.Millisecond):
	}
	close(release)
	<-done
	if horizon := <-drained; horizon != 2 {
		t.Fatalf("horizon=%d native=%d", horizon, native)
	}
}
func TestCallbackArrivalStaysBeyondSnapshot(t *testing.T) {
	stream := resetOrder(t)
	Publish(&Event{Code: "F2"}, nil)
	batch := stream.Drain(nil)
	first, limit := batch.Events, batch.Before
	if len(first) != 1 || limit != 2 {
		t.Fatal(first, limit)
	}
	// Application callbacks run after the snapshot lock is released.
	var native uint64
	Publish(nil, func(seq uint64) { native = seq })
	Publish(&Event{Code: "KeyX"}, nil)
	if native < limit {
		t.Fatal("later text entered captured batch")
	}
	batch = stream.Drain(nil)
	next, nextLimit := batch.Events, batch.Before
	if len(next) != 1 || native >= next[0].Sequence || nextLimit != 4 {
		t.Fatal(native, next, nextLimit)
	}
}
func TestConcurrentNativeAndMirroredCommandPublication(t *testing.T) {
	stream := resetOrder(t)
	var group sync.WaitGroup
	native := make([]uint64, 0, 1000)
	for range 10 {
		group.Add(1)
		go func() {
			defer group.Done()
			for range 100 {
				Publish(&Event{PhysicalCommand: true}, func(seq uint64) { native = append(native, seq) })
			}
		}()
	}
	group.Wait()
	batch := stream.Drain(nil)
	events, limit := batch.Events, batch.Before
	if len(events) != 1000 || len(native) != 1000 || limit != 1001 {
		t.Fatal(len(events), len(native), limit)
	}
	for i, event := range events {
		if event.Sequence != uint64(i+1) || native[i] != event.Sequence {
			t.Fatalf("publication order at%d=%d/%d", i, event.Sequence, native[i])
		}
	}
}

func TestRegistrationDoesNotLetOldOwnerDrainOrCloseSuccessor(t *testing.T) {
	old := resetOrder(t)
	Publish(&Event{Code: "old"}, nil)
	next := Register()
	t.Cleanup(next.Close)
	if old.Active() || !next.Active() {
		t.Fatal("registration ownership")
	}
	old.Close()
	Publish(&Event{Code: "next"}, nil)
	if batch := old.Drain(nil); len(batch.Events) != 0 || batch.Before != 0 {
		t.Fatal("retired owner drained successor", batch)
	}
	events := next.Drain(nil).Events
	if len(events) != 1 || events[0].Code != "next" {
		t.Fatal(events)
	}
	next.Close()
	var native uint64 = 99
	Publish(&Event{Code: "inactive"}, func(seq uint64) { native = seq })
	if Pending() || native != 0 {
		t.Fatal("inactive stream retained keys or changed native delivery")
	}
}
func TestDrainDetachesEventsAndRetainsEveryEdge(t *testing.T) {
	stream := resetOrder(t)
	const count = maxPending
	for i := range count {
		Publish(&Event{Key: i, Text: "kept"}, nil)
	}
	first := stream.Drain(nil).Events
	for i := range count {
		Publish(&Event{Key: -i, Text: "next"}, nil)
	}
	second := stream.Drain(nil).Events
	if len(first) != count || len(second) != count {
		t.Fatal("input was coalesced or truncated")
	}
	for i := range count {
		if first[i].Key != i || first[i].Text != "kept" || second[i].Key != -i {
			t.Fatal("drained batch aliased queue storage")
		}
	}
}

func TestOverflowCancelsWholeBatchUntilAcknowledged(t *testing.T) {
	stream := resetOrder(t)
	for range maxPending + 1 {
		Publish(&Event{Code: "KeyX"}, nil)
	}
	batch := stream.Drain(nil)
	if !batch.Cancelled || len(batch.Events) != 0 || stream.Current(batch.Epoch) {
		t.Fatal("partial overflow replay", batch)
	}
	// Input arriving during custom cancellation callbacks must remain discarded.
	Publish(&Event{Code: "KeyY"}, nil)
	if b := stream.Drain(nil); len(b.Events) != 0 || !b.Cancelled {
		t.Fatal(b)
	}
	stream.AcknowledgeCancellation(batch.Epoch)
	Publish(&Event{Code: "KeyZ"}, nil)
	if b := stream.Drain(nil); b.Cancelled || len(b.Events) != 1 || b.Events[0].Code != "KeyZ" {
		t.Fatal(b)
	}
}
func TestRevocationDuringCallbackInvalidatesCapturedBatch(t *testing.T) {
	stream := resetOrder(t)
	Publish(&Event{Code: "Tab"}, nil)
	Publish(&Event{Code: "KeyX"}, nil)
	old := stream.Drain(nil)
	Cancel()
	if stream.Current(old.Epoch) {
		t.Fatal("blur left captured commands valid")
	}
	cancelled := stream.Drain(nil)
	Cancel() // A second lifecycle event arrives while the host cancels the target.
	stream.AcknowledgeCancellation(cancelled.Epoch)
	if !Revoked() {
		t.Fatal("stale acknowledgment revived later blur")
	}
	next := Register()
	t.Cleanup(next.Close)
	stream.AcknowledgeCancellation(next.Drain(nil).Epoch)
	if !next.Active() {
		t.Fatal("old registration affected successor")
	}
}
