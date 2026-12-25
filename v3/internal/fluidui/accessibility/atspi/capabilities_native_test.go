//go:build linux

package atspi

import (
	"context"
	"reflect"
	"testing"

	"github.com/godbus/dbus/v5"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func checkNativeCapabilityChanges(t *testing.T, ctx context.Context, adapter *Adapter, client *dbus.Conn) {
	t.Helper()
	checkNativeLateAction(t, ctx, adapter, client)
	match := []dbus.MatchOption{dbus.WithMatchSender(adapter.BusName())}
	if err := client.AddMatchSignal(match...); err != nil {
		t.Fatal(err)
	}
	defer client.RemoveMatchSignal(match...)
	signals := make(chan *dbus.Signal, 128)
	client.Signal(signals)
	defer client.RemoveSignal(signals)
	editable := &fluidui.AccessibilityTextSnapshot{}
	readonly := &fluidui.AccessibilityTextSnapshot{ReadOnly: true}
	actions := fluidui.AccessibilityFocus | fluidui.AccessibilityActivate
	cases := []struct {
		text            *fluidui.AccessibilityTextSnapshot
		actions         fluidui.AccessibilityAction
		disabled, cache bool
		names           []string
		states          map[string]int32
	}{
		{editable, actions, false, true, []string{actionInterface, textInterface, editableTextInterface}, nil},
		{readonly, actions, false, true, []string{actionInterface, textInterface}, map[string]int32{"editable": 0, "read-only": 1}},
		{readonly, actions, false, false, []string{actionInterface, textInterface}, map[string]int32{}},
		{readonly, fluidui.AccessibilityFocus, false, true, []string{textInterface}, map[string]int32{}},
		{nil, fluidui.AccessibilityFocus, false, true, nil, map[string]int32{"single-line": 0, "read-only": 0}},
		{editable, actions, false, true, []string{actionInterface, textInterface, editableTextInterface}, map[string]int32{"editable": 1, "single-line": 1}},
		{&fluidui.AccessibilityTextSnapshot{Protected: true}, actions, false, false, []string{actionInterface, textInterface, editableTextInterface}, map[string]int32{}},
		{editable, actions, true, false, []string{actionInterface, textInterface, editableTextInterface}, map[string]int32{"editable": 0, "enabled": 0, "focusable": 0, "sensitive": 0}},
		{editable, actions, false, false, []string{actionInterface, textInterface, editableTextInterface}, map[string]int32{"editable": 1, "enabled": 1, "focusable": 1, "sensitive": 1}},
	}
	for index, tc := range cases {
		node := fluidui.AccessibilityNode{ID: 501, Role: fluidui.AccessibilityTextArea, Text: tc.text, Actions: tc.actions, Disabled: tc.disabled}
		if err := adapter.Publish([]fluidui.AccessibilityNode{node}); err != nil {
			t.Fatal(err)
		}
		want := append([]string{accessibleInterface, componentInterface}, tc.names...)
		var names []string
		if err := client.Object(adapter.BusName(), nodePath(501)).CallWithContext(ctx, accessibleInterface+".GetInterfaces", 0).Store(&names); err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(names, want) {
			t.Fatalf("step%d interfaces=%v want=%v", index, names, want)
		}
		const barrier = "org.fluidui.Test.CapabilityPublication"
		if err := adapter.conn.Emit(rootPath, barrier); err != nil {
			t.Fatal(err)
		}
		caches, states := nativeCapabilityEvents(t, ctx, signals, barrier, want)
		wantCaches := 0
		if tc.cache {
			wantCaches = 1
		}
		if caches != wantCaches {
			t.Fatalf("step%d cache updates=%d want=%d", index, caches, wantCaches)
		}
		if tc.states != nil && !reflect.DeepEqual(states, tc.states) {
			t.Fatalf("step%d states=%v want=%v", index, states, tc.states)
		}
	}
	if err := adapter.Publish(nil); err != nil {
		t.Fatal(err)
	}
}

func nativeCapabilityEvents(t *testing.T, ctx context.Context, signals <-chan *dbus.Signal, barrier string, names []string) (int, map[string]int32) {
	t.Helper()
	caches := 0
	states := map[string]int32{}
	for {
		select {
		case event := <-signals:
			if event.Name == barrier {
				return caches, states
			}
			if event.Name == cacheInterface+".AddAccessible" {
				var item cacheItem
				if err := dbus.Store(event.Body, &item); err != nil {
					t.Fatal(err)
				}
				if item.Object.Path == nodePath(501) {
					caches++
					if !reflect.DeepEqual(item.Interfaces, names) {
						t.Fatalf("cache interface names=%v want=%v", item.Interfaces, names)
					}
				}
			}
			if event.Name == "org.a11y.atspi.Event.Object.StateChanged" && event.Path == nodePath(501) {
				name := event.Body[0].(string)
				if _, duplicate := states[name]; duplicate {
					t.Fatalf("duplicate state event: %s", name)
				}
				states[name] = event.Body[1].(int32)
			}
		case <-ctx.Done():
			t.Fatal(ctx.Err())
		}
	}
}

// A virtual row may become actionable without changing its identity.
// Exercise the exported methods with another client, beyond GetInterfaces.
func checkNativeLateAction(t *testing.T, ctx context.Context, adapter *Adapter, client *dbus.Conn) {
	t.Helper()
	node := fluidui.AccessibilityNode{ID: 502, Role: fluidui.AccessibilityButton}
	path := nodePath(node.ID)
	object := client.Object(adapter.BusName(), path)
	if err := adapter.Publish([]fluidui.AccessibilityNode{node}); err != nil {
		t.Fatal(err)
	}
	if call := object.CallWithContext(ctx, actionInterface+".GetActions", 0); call.Err == nil {
		t.Fatal("registered action methods on a row with no actions")
	}
	node.Actions = fluidui.AccessibilityActivate
	if err := adapter.Publish([]fluidui.AccessibilityNode{node}); err != nil {
		t.Fatal(err)
	}
	var actions []actionInfo
	if err := object.CallWithContext(ctx, actionInterface+".GetActions", 0).Store(&actions); err != nil || len(actions) != 1 {
		t.Fatalf("newly advertised action was unavailable: %v, %v", actions, err)
	}
	if err := adapter.Publish(nil); err != nil {
		t.Fatal(err)
	}
}
