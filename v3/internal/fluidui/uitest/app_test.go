package uitest

import (
	"context"
	"fmt"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/binding"
	"github.com/wailsapp/wails/v3/internal/fluidui/reactive"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestInteractionSettlesBindingsAndRejectsDisabled(t *testing.T) {
	view := fluidui.NewUI()
	scope := reactive.New()
	defer scope.Dispose()
	count := reactive.NewSignal(scope, 0)
	button := fluidui.NewButton("Increment", fluidui.ButtonProps{OnClick: func() { count.Update(func(n int) int { return n + 1 }) }}).ID("increment")
	button.Widget.Bounds = fluidui.Rect{W: 100, H: 30}
	label := fluidui.NewText("0", fluidui.TextProps{}).ID("count")
	label.Widget.Bounds = fluidui.Rect{Y: 50, W: 100, H: 30}
	if err := view.AddTree(button, label); err != nil {
		t.Fatal(err)
	}
	if _, err := binding.Text(scope, view, "count", func() {}, func() string { return fmt.Sprint(count.Get()) }); err != nil {
		t.Fatal(err)
	}
	app := App{Driver: Headless{UI: view, Settle: func() error { scope.Flush(); return nil }}}
	ctx := context.Background()
	if err := app.Press(ctx, "increment"); err != nil {
		t.Fatal(err)
	}
	n, err := app.Find(ctx, "count")
	if err != nil || n.Text != "1" {
		t.Fatalf("%+v %v", n, err)
	}
	w, _ := view.Lookup("increment")
	w.Disabled = true
	if err := app.Press(ctx, "increment"); err == nil {
		t.Fatal("disabled button accepted")
	}
	if _, err := app.Driver.Capture(ctx); err == nil {
		t.Fatal("headless capture pretended to render")
	}
}
