package main

import (
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// TestLiveDragLeavesNoTooltip drags a Library item onto the page. Rebuilding the
// Library used to give the item keyboard focus, whose tooltip hung on after the
// drop. A plain tooltip is painted rather than being a widget, so the test reads
// the frame: the tooltip is the only dark thing above the item.
func TestLiveDragLeavesNoTooltip(t *testing.T) {
	app := launchConstructor(t)
	state := app.waitFor(func(s []fluidui.WidgetInfo) bool { return findConstructorWidget(s, "palette:card").ID != "" })
	card, page := app.widget(state, "palette:card"), app.widget(state, "design-hit:page")
	app.drag(card.Bounds, page.Bounds.X+40, page.Bounds.Y+page.Bounds.H-30)
	app.waitFor(func(s []fluidui.WidgetInfo) bool { return findConstructorWidget(s, "design:card_1").ID != "" })
	time.Sleep(1200 * time.Millisecond) // past any delay before a tooltip opens
	app.screenshot("dropped.png")
	file, err := os.Open(filepath.Join(app.directory, "dropped.png"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	frame, err := png.Decode(file)
	if err != nil {
		t.Fatal(err)
	}
	scale := float64(frame.Bounds().Dx()) / 1440
	// A row across the item's width, above it. A tooltip is a wide dark box there, while
	// whatever else the Library keeps above the item is a few dark pixels of text.
	dark, total := 0, 0
	y := int((card.Bounds.Y - 24) * scale)
	for x := int(card.Bounds.X * scale); x < int((card.Bounds.X+card.Bounds.W)*scale); x++ {
		r, g, b, _ := frame.At(x, y).RGBA()
		total++
		if (r+g+b)/3 < 0x8000 {
			dark++
		}
	}
	if dark*2 > total {
		t.Fatal("the tooltip of the dragged item hangs on after the drop")
	}
}
