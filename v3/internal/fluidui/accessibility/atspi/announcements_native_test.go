//go:build linux

package atspi

import (
	"context"
	"github.com/godbus/dbus/v5"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"reflect"
	"testing"
)

func checkNativeAnnouncementSources(t *testing.T, ctx context.Context, a *Adapter, client *dbus.Conn) {
	t.Helper()
	match := []dbus.MatchOption{dbus.WithMatchSender(a.BusName())}
	if err := client.AddMatchSignal(match...); err != nil {
		t.Fatal(err)
	}
	defer client.RemoveMatchSignal(match...)
	signals := make(chan *dbus.Signal, 32)
	client.Signal(signals)
	defer client.RemoveSignal(signals)
	notices := []fluidui.AccessibilityAnnouncement{
		{SourceID: 101, Sequence: 9, Text: "Old ready"},
		{SourceID: 202, Sequence: 1, Text: "New ready"},
		{SourceID: 101, Sequence: 9, Text: "Old ready"},
		{SourceID: 101, Sequence: 10, Text: "Returned"},
		{SourceID: 202, Sequence: 1, Text: "New ready"},
	}
	for _, n := range notices {
		if err := a.PublishAnnouncements([]fluidui.AccessibilityAnnouncement{n}); err != nil {
			t.Fatal(err)
		}
	}
	const barrier = "org.fluidui.Test.AnnouncementSources"
	if err := a.conn.Emit(rootPath, barrier); err != nil {
		t.Fatal(err)
	}
	var got []string
	for {
		select {
		case event := <-signals:
			if event.Name == barrier {
				if !reflect.DeepEqual(got, []string{"Old ready", "New ready", "Returned"}) {
					t.Fatal("native announcements", got)
				}
				return
			}
			if event.Name == "org.a11y.atspi.Event.Object.Announcement" {
				value, ok := event.Body[3].(dbus.Variant)
				if !ok {
					t.Fatalf("announcement payload: %#v", event.Body)
				}
				got = append(got, value.Value().(string))
			}
		case <-ctx.Done():
			t.Fatal(ctx.Err())
		}
	}
}
