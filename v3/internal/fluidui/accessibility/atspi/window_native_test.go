//go:build linux

package atspi

import (
	"context"
	"testing"
	"time"

	"github.com/godbus/dbus/v5"
)

func checkNativeWindowActivation(t *testing.T, ctx context.Context, adapter *Adapter, client *dbus.Conn) {
	t.Helper()
	match := []dbus.MatchOption{dbus.WithMatchSender(adapter.BusName()), dbus.WithMatchInterface("org.a11y.atspi.Event.Window")}
	if err := client.AddMatchSignal(match...); err != nil {
		t.Fatal(err)
	}
	defer client.RemoveMatchSignal(match...)
	signals := make(chan *dbus.Signal, 8)
	client.Signal(signals)
	defer client.RemoveSignal(signals)
	for _, active := range []bool{true, false} {
		if err := adapter.SetActive(active); err != nil {
			t.Fatal(err)
		}
		// Replacing the tree must preserve native activation and frame identity.
		if err := adapter.Publish(nil); err != nil {
			t.Fatal(err)
		}
		var flags []uint32
		if err := client.Object(adapter.BusName(), windowPath).CallWithContext(ctx, accessibleInterface+".GetState", 0).Store(&flags); err != nil {
			t.Fatal(err)
		}
		if len(flags) != 2 || (flags[0]&(1<<1) != 0) != active {
			t.Fatal("native active state", flags, active)
		}
		var items []cacheItem
		if err := client.Object(adapter.BusName(), cachePath).CallWithContext(ctx, cacheInterface+".GetItems", 0).Store(&items); err != nil || len(items) != 2 || items[1].States[0] != flags[0] {
			t.Fatal("native cached window state", items, err)
		}
		member := "Deactivate"
		if active {
			member = "Activate"
		}
		select {
		case event := <-signals:
			if event.Path != windowPath || event.Name != "org.a11y.atspi.Event.Window."+member || len(event.Body) != 5 {
				t.Fatal("native window notification", event)
			}
		case <-ctx.Done():
			t.Fatal("missing window notification", ctx.Err())
		}
		if err := adapter.SetActive(active); err != nil {
			t.Fatal(err)
		}
		select {
		case event := <-signals:
			t.Fatal("unchanged activation repeated an event", event)
		case <-time.After(25 * time.Millisecond):
		}
	}
}
