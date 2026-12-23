//go:build linux

package atspi

import (
	"context"
	"testing"

	"github.com/godbus/dbus/v5"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func checkNativeAddedFocus(t *testing.T, ctx context.Context, adapter *Adapter, client *dbus.Conn) {
	t.Helper()
	match := []dbus.MatchOption{dbus.WithMatchSender(adapter.BusName())}
	if err := client.AddMatchSignal(match...); err != nil {
		t.Fatal(err)
	}
	defer client.RemoveMatchSignal(match...)
	signals := make(chan *dbus.Signal, 128)
	client.Signal(signals)
	defer client.RemoveSignal(signals)
	// A bus-ordered marker drains this publication without wall-clock guesses.
	consume := func(inspect func(*dbus.Signal)) {
		t.Helper()
		const barrier = "org.fluidui.Test.Publication"
		if err := adapter.conn.Emit(rootPath, barrier); err != nil {
			t.Fatal(err)
		}
		for {
			select {
			case event := <-signals:
				if event.Name == barrier {
					return
				}
				if inspect != nil {
					inspect(event)
				}
			case <-ctx.Done():
				t.Fatal(ctx.Err())
			}
		}
	}
	nodes := []fluidui.AccessibilityNode{
		{ID: 10, Name: "Confirmation", Role: fluidui.AccessibilityDialog, Modal: true},
		{ID: 11, Parent: 10, Role: fluidui.AccessibilityGroup},
		{ID: 12, Parent: 11, Name: "Confirm", Role: fluidui.AccessibilityButton, Actions: fluidui.AccessibilityFocus, Focused: true},
	}
	for _, disabled := range []bool{false, true, false} {
		if err := adapter.Publish(nil); err != nil {
			t.Fatal(err)
		}
		consume(nil)
		nodes[2].Disabled = disabled
		if err := adapter.Publish(nodes); err != nil {
			t.Fatal(err)
		}
		added, focused := 0, false
		consume(func(event *dbus.Signal) {
			if event.Name == cacheInterface+".AddAccessible" {
				added++
			}
			if event.Name == "org.a11y.atspi.Event.Object.StateChanged" && event.Path == nodePath(12) && event.Body[0] == "focused" && event.Body[1] == int32(1) {
				if added != len(nodes) {
					t.Fatalf("focus arrived before subtree cache: added=%d", added)
				}
				focused = true
			}
		})
		if focused == disabled {
			t.Fatalf("newly exposed focus=%t disabled=%t", focused, disabled)
		}
	}
	if err := adapter.Publish(nil); err != nil {
		t.Fatal(err)
	}
}
