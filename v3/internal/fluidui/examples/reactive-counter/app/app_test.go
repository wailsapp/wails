package app

import (
	"context"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/uitest"
)

func TestInteractionScenario(t *testing.T) {
	c, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer c.Scope.Dispose()
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if err := Exercise(ctx, uitest.Headless{UI: c.UI, Settle: c.Settle}); err != nil {
		t.Fatal(err)
	}
}

func TestRemovedBindingAndClosedWindow(t *testing.T) {
	c, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer c.Scope.Dispose()
	removed, _ := c.UI.Lookup("summary")
	if err := c.UI.RemoveTree("summary"); err != nil {
		t.Fatal(err)
	}
	before := removed.Text
	c.Count.Set(7)
	if err := c.Settle(); err != nil {
		t.Fatal(err)
	}
	if removed.Text != before {
		t.Fatal("removed label still subscribed")
	}
	count, _ := c.UI.Lookup("count")
	if count.Text != "Count: 7" {
		t.Fatalf("live label = %q", count.Text)
	}
	c.Scope.Post(func() { c.Count.Set(9) })
	c.Scope.Dispose()
	c.Scope.Flush()
	if count.Text != "Count: 7" {
		t.Fatal("disposed window ran queued update")
	}
	if c.Scope.Post(func() {}) {
		t.Fatal("closed window accepted background work")
	}
}
