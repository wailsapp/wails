//go:build linux

package atspi

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/godbus/dbus/v5"
	"github.com/wailsapp/wails/v3/internal/fluidui/accessibility/internal/commandfixture"
)

func TestNativeCommandResultsThroughDBus(t *testing.T) {
	if os.Getenv("FLUIDUI_ATSPI_NATIVE") != "1" {
		t.Skip("set FLUIDUI_ATSPI_NATIVE=1 in an owned accessibility bus session")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	f, err := commandfixture.New()
	if err != nil {
		t.Fatal(err)
	}
	a, err := New(Options{Name: "FluidUI command adapter probe", Geometry: Geometry{Width: 400, Height: 300}})
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	session, err := dbus.ConnectSessionBus()
	if err != nil {
		t.Fatal(err)
	}
	defer session.Close()
	var address string
	if err := session.Object("org.a11y.Bus", "/org/a11y/bus").CallWithContext(ctx, "org.a11y.Bus.GetAddress", 0).Store(&address); err != nil {
		t.Fatal(err)
	}
	client, err := dbus.Connect(address)
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	publish := func() {
		t.Helper()
		if err := a.Publish(f.UI.AccessibilityTree()); err != nil {
			t.Fatal(err)
		}
	}
	publish()
	search, ok := f.Find(commandfixture.SearchID)
	if !ok {
		t.Fatal("missing command search input")
	}
	var searchName dbus.Variant
	if err := client.Object(a.BusName(), nodePath(search.ID)).CallWithContext(ctx, propertiesInterface+".Get", 0, accessibleInterface, "Name").Store(&searchName); err != nil || searchName.Value() != "Search commands" {
		t.Fatalf("native search label: %v %v", searchName, err)
	}
	save, ok := f.Find(commandfixture.RowID("save"))
	if !ok {
		t.Fatal("missing command result")
	}
	results, ok := f.Find("commands::a11y:results")
	if !ok {
		t.Fatal("missing command result list")
	}
	object := client.Object(a.BusName(), nodePath(save.ID))
	list := client.Object(a.BusName(), nodePath(results.ID))
	var name dbus.Variant
	if err := object.CallWithContext(ctx, propertiesInterface+".Get", 0, accessibleInterface, "Name").Store(&name); err != nil || name.Value() != "Save file" {
		t.Fatalf("native result name: %v %v", name, err)
	}
	var children []reference
	if err := list.CallWithContext(ctx, accessibleInterface+".GetChildren", 0).Store(&children); err != nil {
		t.Fatal(err)
	}
	index := int32(-1)
	for i, child := range children {
		if child == a.ref(nodePath(save.ID)) {
			index = int32(i)
		}
	}
	if index < 0 {
		t.Fatal("result was not a child of native list")
	}
	var accepted bool
	if err := list.CallWithContext(ctx, selectionInterface+".SelectChild", 0, index).Store(&accepted); err != nil || !accepted || a.DrainActions(f.UI) != 1 || len(f.Invoked) != 0 {
		t.Fatalf("native selection: %v %v", accepted, err)
	}
	publish()
	var selected reference
	if err := list.CallWithContext(ctx, selectionInterface+".GetSelectedChild", 0, int32(0)).Store(&selected); err != nil || selected != a.ref(nodePath(save.ID)) {
		t.Fatalf("native selected result: %+v %v", selected, err)
	}
	if err := object.CallWithContext(ctx, componentInterface+".GrabFocus", 0).Store(&accepted); err != nil || !accepted || a.DrainActions(f.UI) != 1 || f.UI.Focused() != commandfixture.SearchID {
		t.Fatalf("native focus did not reach search input: %v %v", accepted, err)
	}
	queue := func() {
		t.Helper()
		if err := object.CallWithContext(ctx, actionInterface+".DoAction", 0, int32(0)).Store(&accepted); err != nil || !accepted {
			t.Fatalf("native result invocation: %v %v", accepted, err)
		}
	}
	queue()
	if len(f.Invoked) != 0 || a.DrainActions(f.UI) != 1 || len(f.Invoked) != 1 || f.Invoked[0] != "save" {
		t.Fatal("native invocation was not deferred exactly once")
	}
	queue()
	if err := f.UI.SetCommandQuery("commands", "Open"); err != nil {
		t.Fatal(err)
	}
	if a.DrainActions(f.UI) != 0 || len(f.Invoked) != 1 {
		t.Fatal("filtered result accepted queued native invocation")
	}
	publish()
	if err := object.CallWithContext(ctx, actionInterface+".DoAction", 0, int32(0)).Err; err == nil {
		t.Fatal("retired result remained exported through D-Bus")
	}
}
