// Package windows exposes detached FluidUI semantics through Windows UI Automation.
// The host supplies its HWND explicitly; no renderer or window discovery is installed.
package windows

import (
	"errors"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"sync"
	"sync/atomic"
)

var (
	ErrUnsupported  = errors.New("Windows UI Automation adapter requires windows/amd64")
	ErrClosed       = errors.New("Windows accessibility adapter is closed")
	ErrWindowThread = errors.New("accessibility attachment and removal require the HWND owner thread")
)

type request struct {
	id       fluidui.AccessibilityID
	action   fluidui.AccessibilityAction
	expanded fluidui.AccessibilityBoolean
	command  *fluidui.AccessibilityRequest
}

// Adapter owns COM providers for one HWND. New and Close must run on that
// window's owning OS thread. Publish and DrainActions belong on the UI update
// goroutine. COM callbacks only read detached state and queue actions.
type Adapter struct {
	wake                    atomic.Pointer[func()]
	mu                      sync.Mutex
	native                  *nativeAdapter
	snapshot                *snapshot
	spare                   *snapshot
	pending                 []request
	closed                  bool
	announced               fluidui.AccessibilityAnnouncementCursor
	announcementPublication sync.Mutex
	invoked                 uint64
	invocationSource        uint64
	completed               []fluidui.AccessibilityID
}

// New attaches a WM_GETOBJECT subclass to a live HWND owned by this process.
// Keep the HWND alive until Close; WM_NCDESTROY also detaches automatically.
// The host must be DPI aware and use device-independent pixels for UI bounds.
func New(hwnd uintptr) (*Adapter, error) {
	a := &Adapter{snapshot: emptySnapshot()}
	n, err := newNativeAdapter(a, hwnd)
	if err != nil {
		return nil, err
	}
	a.native = n
	return a, nil
}

// Publish validates and copies the entire parent-before-child snapshot before
// replacing it. IDs preserve COM identity while present. Coordinate conversion
// uses the HWND's current client origin and DPI. Call after layout or movement.
func (a *Adapter) Publish(nodes []fluidui.AccessibilityNode) error {
	a.mu.Lock()
	spare := a.spare
	a.spare = nil
	a.mu.Unlock()
	s, err := buildSnapshot(nodes, spare)
	if err != nil {
		return err
	}
	if err := a.PublishInvocations(nil); err != nil {
		return err
	}
	return a.native.publish(s)
}

// DrainActions applies only the requests pending at entry, on the UI goroutine.
// The provider revalidates IDs and current permissions. Idempotent disclosure
// requests also inspect the current state so repeated Expand calls cannot toggle
// a control closed again. Native callbacks never invoke the provider directly.
func (a *Adapter) DrainActions(provider fluidui.AccessibilityProvider) int {
	a.mu.Lock()
	requests := a.pending
	a.pending = nil
	closed := a.closed
	a.mu.Unlock()
	if closed || provider == nil {
		return 0
	}
	accepted := 0
	for _, r := range requests {
		a.mu.Lock()
		closed = a.closed
		a.mu.Unlock()
		if closed {
			break
		}
		if r.expanded != "" && !needsDisclosure(provider.AccessibilityTree(), r) {
			continue
		}
		command := fluidui.AccessibilityRequest{ID: r.id, Action: r.action}
		if r.command != nil {
			command = *r.command
		}
		if fluidui.DispatchAccessibilityRequest(provider, command) {
			accepted++
			a.recordCompletedInvocation(provider, command)
		}
	}
	return accepted
}

// Close removes only this adapter's window subclass and disconnects its COM
// providers. It is idempotent. Retained stale providers report unavailable and
// remain allocated until their final COM Release.
func (a *Adapter) Close() error { return a.native.close() }

// caller holds a.mu, ensuring publication, shutdown and queueing are ordered.
func (a *Adapter) enqueue(r request) bool {
	if a.closed || len(a.pending) >= 128 {
		return false
	}
	n := a.snapshot.node(r.id)
	if n.ID == 0 || n.Disabled || n.Actions&r.action == 0 {
		return false
	}
	a.pending = append(a.pending, r)
	return true
}

// caller holds a.mu. A hidden subtree can reappear with the same semantic IDs;
// requests made before it disappeared must not be revived along with it.
func (a *Adapter) replaceSnapshot(next *snapshot) {
	pending := a.pending[:0]
	for _, r := range a.pending {
		if _, present := next.index[r.id]; present {
			pending = append(pending, r)
		}
	}
	a.pending = pending
	a.snapshot = next
}

func needsDisclosure(nodes []fluidui.AccessibilityNode, r request) bool {
	for _, n := range nodes {
		if n.ID == r.id {
			return n.Expanded != "" && n.Expanded != r.expanded
		}
	}
	return false
}

// SetWake installs a thread-safe notification for accepted native requests.
// The callback runs outside adapter locks; it must only schedule a UI update.
// Passing nil clears it. The callback may be replaced while native readers run.
func (a *Adapter) SetWake(wake func()) {
	if wake == nil {
		a.wake.Store(nil)
	} else {
		a.wake.Store(&wake)
	}
}
func (a *Adapter) wakePending() {
	if callback := a.wake.Load(); callback != nil {
		(*callback)()
	}
}

// RefreshGeometry updates window origin and DPI without rebuilding semantics.
func (a *Adapter) RefreshGeometry() error { return a.native.refreshGeometry() }

// AccessibilityInvocationCursor identifies the bound stream and last completion consumed by this
// subscriber. It lets idle hosts avoid repeatedly copying the retained journal.
func (a *Adapter) AccessibilityInvocationCursor() (uint64, uint64) {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.invocationSource, a.invoked
}

// Providers with a completion journal cover both native and ordinary input.
// Opaque providers can report only the accepted requests dispatched here.
func (a *Adapter) recordCompletedInvocation(provider fluidui.AccessibilityProvider, request fluidui.AccessibilityRequest) {
	if request.Action != fluidui.AccessibilityActivate {
		return
	}
	if _, journaled := provider.(fluidui.AccessibilityInvocationSource); journaled {
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.closed {
		return
	}
	if len(a.completed) == 128 {
		copy(a.completed, a.completed[1:])
		a.completed = a.completed[:127]
	}
	a.completed = append(a.completed, request.ID)
}

func (a *Adapter) BindAccessibilityInvocations(source, sequence uint64) error {
	if err := a.PublishInvocations(nil); err != nil {
		return err
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.closed {
		return ErrClosed
	}
	a.invocationSource, a.invoked = source, sequence
	return nil
}
