package uitest

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/wailsapp/wails/v3/internal/fluidui/automation"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// Headless runs on the test goroutine. Settle should flush reactive state and
// lay out the viewport. It runs before snapshots and after each input batch.
type Headless struct {
	UI     *fluidui.UI
	Settle func() error
}

func (h Headless) settle(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if h.Settle != nil {
		return h.Settle()
	}
	return nil
}
func (h Headless) Snapshot(ctx context.Context) ([]fluidui.WidgetInfo, error) {
	if err := h.settle(ctx); err != nil {
		return nil, err
	}
	return h.UI.Inspect(), nil
}
func (h Headless) Input(ctx context.Context, events ...automation.InputEvent) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	for _, e := range events {
		if err := automation.Dispatch(h.UI, e); err != nil {
			return err
		}
	}
	return h.settle(ctx)
}
func (h Headless) Capture(context.Context) ([]byte, error) {
	return nil, fmt.Errorf("headless tests have no rendered pixels; use Live for captures")
}

// Live uses an existing Session attached to Game.Automation. Call from a test
// goroutine while the host pumps Update/Draw, never from the UI goroutine.
type Live struct{ Session *automation.Session }

func (l Live) Snapshot(ctx context.Context) ([]fluidui.WidgetInfo, error) {
	r, err := l.Session.Invoke(ctx, "inspect", json.RawMessage(`{}`))
	if err != nil {
		return nil, err
	}
	data, err := json.Marshal(r.Data)
	if err != nil {
		return nil, err
	}
	var snapshot struct {
		Widgets []fluidui.WidgetInfo `json:"widgets"`
	}
	if err := json.Unmarshal(data, &snapshot); err != nil {
		return nil, err
	}
	return snapshot.Widgets, nil
}
func (l Live) Input(ctx context.Context, events ...automation.InputEvent) error {
	data, err := json.Marshal(struct {
		Events []automation.InputEvent `json:"events"`
	}{events})
	if err != nil {
		return err
	}
	_, err = l.Session.Invoke(ctx, "input", data)
	return err
}
func (l Live) Capture(ctx context.Context) ([]byte, error) {
	r, err := l.Session.Invoke(ctx, "screenshot", json.RawMessage(`{}`))
	return r.PNG, err
}
