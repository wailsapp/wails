//go:build windows || (darwin && !ios) || (linux && !android)

package ui

import "testing"

type selectionTestHost struct {
	Host
	t       *testing.T
	onMain  bool
	updates []struct {
		offset int
		active bool
	}
}

func (h *selectionTestHost) Dispatch(f func()) {
	previous := h.onMain
	h.onMain = true
	defer func() { h.onMain = previous }()
	f()
}
func (h *selectionTestHost) SetTextInputSelection(offset int, active bool) {
	if !h.onMain {
		h.t.Fatal("native selection callback outside main dispatch")
	}
	h.updates = append(h.updates, struct {
		offset int
		active bool
	}{offset, active})
}

func TestHostedTextSelectionRetainsOwnerAndGeneration(t *testing.T) {
	u := &UserInterface{}
	firstHost := &selectionTestHost{t: t}
	secondHost := &selectionTestHost{t: t}
	first := &hostBackend{UserInterface: u, host: firstHost}
	second := &hostBackend{UserInterface: u, host: secondHost}
	var oldEnd, currentEnd, otherEnd func()
	u.setRunningBackend(first)
	firstHost.Dispatch(func() { oldEnd = u.BeginHostedTextInputSelection(4); currentEnd = u.BeginHostedTextInputSelection(7) })
	oldEnd()
	if len(firstHost.updates) != 2 {
		t.Fatal("old lease cleared newer native session")
	}
	u.setRunningBackend(second)
	secondHost.Dispatch(func() { otherEnd = u.BeginHostedTextInputSelection(3) })
	currentEnd()
	if len(secondHost.updates) != 1 || second.textSelection == nil {
		t.Fatal("end followed current backend instead of original host")
	}
	if first.textSelection != nil || firstHost.updates[2].active {
		t.Fatal("original host selection not cleared")
	}
	currentEnd()
	if len(firstHost.updates) != 3 {
		t.Fatal("end was not idempotent")
	}
	otherEnd()
	if second.textSelection != nil {
		t.Fatal("second session retained native selection")
	}
}

func TestHostedTextSelectionResetAndFocusLossInvalidateLease(t *testing.T) {
	for _, reset := range []string{"reset", "focus"} {
		t.Run(reset, func(t *testing.T) {
			u := &UserInterface{}
			host := &selectionTestHost{t: t}
			b := &hostBackend{UserInterface: u, host: host}
			u.setRunningBackend(b)
			var end func()
			host.Dispatch(func() { end = u.BeginHostedTextInputSelection(2) })
			if reset == "reset" {
				host.Dispatch(b.resetHostedTextInput)
			} else {
				b.applyInput(HostInput{Kind: "focus-lost"})
			}
			if b.textSelection != nil || len(host.updates) != 2 || host.updates[1].active {
				t.Fatal("lifecycle retained native selection")
			}
			host.Dispatch(func() { u.BeginHostedTextInputSelection(9) })
			end()
			if len(host.updates) != 3 || !host.updates[2].active {
				t.Fatal("obsolete lease cleared replacement after reset")
			}
		})
	}
}
