package window

import (
	"errors"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestFontHandoffKeepsTablesUntilRelease(t *testing.T) {
	var leases int
	handoff := fontHandoff{retain: func() func() {
		leases++
		released := false
		return func() {
			if released {
				t.Fatal("release called twice")
			}
			released = true
			leases--
		}
	}}

	// Failed creation must not leak a lease.
	if _, err := handoff.create(func() (*fluidui.Renderer, error) {
		return nil, errors.New("factory failed")
	}); err == nil {
		t.Fatal("expected factory error")
	}
	if leases != 0 {
		t.Fatalf("leases after failure = %d, want 0", leases)
	}

	// A successful replacement keeps one lease until its first paint.
	if _, err := handoff.create(func() (*fluidui.Renderer, error) { return nil, nil }); err != nil {
		t.Fatal(err)
	}
	if leases != 1 {
		t.Fatalf("leases after create = %d, want 1", leases)
	}

	// A second replacement acquires before dropping the previous lease.
	if _, err := handoff.create(func() (*fluidui.Renderer, error) { return nil, nil }); err != nil {
		t.Fatal(err)
	}
	if leases != 1 {
		t.Fatalf("leases after second create = %d, want 1", leases)
	}

	handoff.release()
	if leases != 0 {
		t.Fatalf("leases after release = %d, want 0", leases)
	}
	handoff.release()
	if leases != 0 {
		t.Fatalf("leases after repeated release = %d, want 0", leases)
	}
}
