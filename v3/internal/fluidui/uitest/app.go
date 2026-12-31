// Package uitest runs the same interaction assertions against a retained tree
// or a live automation session. Live inputs are synthetic; they do not validate
// OS input methods, screen readers, or physical input delivery.
package uitest

import (
	"context"
	"fmt"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/automation"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

type Driver interface {
	Snapshot(context.Context) ([]fluidui.WidgetInfo, error)
	Input(context.Context, ...automation.InputEvent) error
	Capture(context.Context) ([]byte, error)
}

// App resolves stable widget IDs through the driver, never live widget pointers.
type App struct{ Driver Driver }

func (a App) Find(ctx context.Context, id string) (fluidui.WidgetInfo, error) {
	nodes, err := a.Driver.Snapshot(ctx)
	if err != nil {
		return fluidui.WidgetInfo{}, err
	}
	for _, n := range nodes {
		if n.ID == id {
			return n, nil
		}
	}
	return fluidui.WidgetInfo{}, fmt.Errorf("widget %q not found", id)
}

func (a App) Press(ctx context.Context, id string) error {
	n, err := a.Find(ctx, id)
	if err != nil {
		return err
	}
	if n.Hidden || n.Disabled || n.Bounds.W <= 0 || n.Bounds.H <= 0 {
		return fmt.Errorf("widget %q is not pressable", id)
	}
	return a.Driver.Input(ctx, automation.InputEvent{Type: "click", X: n.Bounds.X + n.Bounds.W/2, Y: n.Bounds.Y + n.Bounds.H/2})
}

func (a App) Type(ctx context.Context, id, text string) error {
	if err := a.Press(ctx, id); err != nil {
		return err
	}
	return a.Driver.Input(ctx, automation.InputEvent{Type: "text", Text: text})
}

// Wait polls a value assertion until ctx expires. Supply a deadline for live
// sessions; a missing deadline is capped at five seconds.
func (a App) Wait(ctx context.Context, id string, matches func(fluidui.WidgetInfo) bool) error {
	if _, hasDeadline := ctx.Deadline(); !hasDeadline {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, 5*time.Second)
		defer cancel()
	}
	ticker := time.NewTicker(10 * time.Millisecond)
	defer ticker.Stop()
	var last error
	for {
		n, err := a.Find(ctx, id)
		if err == nil && matches(n) {
			return nil
		}
		last = err
		select {
		case <-ctx.Done():
			return fmt.Errorf("waiting for %q (last lookup: %v): %w", id, last, ctx.Err())
		case <-ticker.C:
		}
	}
}
