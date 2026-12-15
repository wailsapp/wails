package app

import (
	"context"
	"fmt"

	"github.com/wailsapp/wails/v3/internal/fluidui/uitest"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// Exercise uses stable IDs and observable widget values, so its assertions run
// unchanged through either uitest.Headless or uitest.Live. Inputs are synthetic.
func Exercise(ctx context.Context, driver uitest.Driver) error {
	test := uitest.App{Driver: driver}
	want := func(id, value string) error {
		if err := test.Wait(ctx, id, func(w fluidui.WidgetInfo) bool { return w.Text == value }); err != nil {
			return fmt.Errorf("expected %s=%q: %w", id, value, err)
		}
		return nil
	}
	if err := want("count", "Count: 0"); err != nil {
		return err
	}
	if err := test.Type(ctx, "name", "FluidUI"); err != nil {
		return err
	}
	for range 3 {
		if err := test.Press(ctx, "increment"); err != nil {
			return err
		}
	}
	if err := want("count", "Count: 3"); err != nil {
		return err
	}
	if err := want("summary", "FluidUI · doubled: 6"); err != nil {
		return err
	}
	if err := test.Press(ctx, "reset"); err != nil {
		return err
	}
	if err := want("count", "Count: 0"); err != nil {
		return err
	}
	return want("summary", "FluidUI · doubled: 0")
}
