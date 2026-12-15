//go:build linux

package atspi

import (
	"context"
	"testing"

	"github.com/godbus/dbus/v5"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func checkNativeCollectionAttributes(t *testing.T, ctx context.Context, adapter *Adapter, client *dbus.Conn) {
	t.Helper()
	match := []dbus.MatchOption{dbus.WithMatchSender(adapter.BusName())}
	if err := client.AddMatchSignal(match...); err != nil {
		t.Fatal(err)
	}
	defer client.RemoveMatchSignal(match...)
	signals := make(chan *dbus.Signal, 128)
	client.Signal(signals)
	defer client.RemoveSignal(signals)
	nodes := []fluidui.AccessibilityNode{{ID: 20, Role: fluidui.AccessibilityList, SetSize: 10000}}
	for _, size := range []int{10000, 5, 5, 0} {
		previous := nodes[0].SetSize
		nodes[0].SetSize = size
		if err := adapter.Publish(nodes); err != nil {
			t.Fatal(err)
		}
		var attributes map[string]string
		if err := client.Object(adapter.BusName(), nodePath(20)).CallWithContext(ctx, accessibleInterface+".GetAttributes", 0).Store(&attributes); err != nil {
			t.Fatal(err)
		}
		if _, exists := attributes["posinset"]; exists {
			t.Fatalf("list container claims a member position: %v", attributes)
		}
		const barrier = "org.fluidui.Test.CollectionPublication"
		if err := adapter.conn.Emit(rootPath, barrier); err != nil {
			t.Fatal(err)
		}
		changes := 0
	drain:
		for {
			select {
			case event := <-signals:
				if event.Name == barrier {
					break drain
				}
				if event.Name != "org.a11y.atspi.Event.Object.AttributesChanged" {
					continue
				}
				changes++
				value, ok := event.Body[3].(dbus.Variant)
				if event.Path != nodePath(20) || event.Body[0] != "setsize" || !ok || value.Value() != attributes["setsize"] {
					t.Fatalf("attribute event: %+v", event)
				}
			case <-ctx.Done():
				t.Fatal(ctx.Err())
			}
		}
		want := 0
		if previous != size {
			want = 1
		}
		if changes != want {
			t.Fatalf("size %d→%d events=%d want=%d", previous, size, changes, want)
		}
	}
	if err := adapter.Publish(nil); err != nil {
		t.Fatal(err)
	}
}
