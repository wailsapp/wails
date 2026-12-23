package window

import (
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestFontSmoothingOptionSetsTheView(t *testing.T) {
	view := &View{}
	for _, change := range collect([]Option{FontSmoothing(fluidui.FontSmoothingMacOS)}).view {
		change(view)
	}
	if view.FontSmoothing != fluidui.FontSmoothingMacOS {
		t.Fatalf("FontSmoothing = %d", view.FontSmoothing)
	}
	if (&View{}).FontSmoothing != fluidui.FontSmoothingAntialiased {
		t.Fatal("the default is not antialiased")
	}
}
