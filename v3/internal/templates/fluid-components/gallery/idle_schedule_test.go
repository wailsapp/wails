package gallery

import (
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestGallerySettlesWithoutPollingOffscreenComponents(t *testing.T) {
	for _, dark := range []bool{false, true} {
		d, err := New(dark)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(d.Close)
		viewport := fluidui.Rect{W: 1100, H: 760}
		if err := d.UI.Layout(viewport); err != nil {
			t.Fatal(err)
		}
		deadline := time.Now().Add(3 * time.Second)
		for frame := 0; time.Now().Before(deadline); frame++ {
			if d.UI.Update(time.Duration(frame) * 50 * time.Millisecond) {
				if err := d.UI.Layout(viewport); err != nil {
					t.Fatal(err)
				}
			}
			if !d.UI.HasPendingTimers() {
				break
			}
			time.Sleep(time.Millisecond) // allow asynchronous document work to finish
		}
		if d.UI.HasPendingTimers() {
			t.Fatalf("dark=%t: settled gallery still requests timer updates", dark)
		}
	}
}
