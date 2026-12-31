//go:build linux && !android && !server

package application

import "testing"

func TestTrayWindowUsesClickedMonitor(t *testing.T) {
	screens := issue6922Screens()
	dp2, dp0 := screens[0], screens[1]

	// A click on the panel on DP-0 (below its top edge at y=887). The old
	// positionWindow selected the first monitor (DP-2) and clamped the window
	// to its left edge at x=5120, which is the reported 5130 including frame.
	clickX, clickY := 2500, 900
	screen := screenAtPoint(screens, clickX, clickY)
	if screen != dp0 {
		t.Fatalf("click (%d,%d) selected %+v, want DP-0 %+v", clickX, clickY, screen, dp0)
	}

	x, y := trayWindowPosition(clickX, clickY, screen, 400, 300, 0)
	if x != 2300 || y != 900 {
		t.Fatalf("trayWindowPosition = (%d,%d), want (2300,900)", x, y)
	}
	if x < dp0.X || x+400 > dp0.X+dp0.Size.Width || y < dp0.Y || y+300 > dp0.Y+dp0.Size.Height {
		t.Fatalf("window (%d,%d) 400x300 is outside DP-0 %+v", x, y, dp0)
	}

	wrongX, _ := trayWindowPosition(clickX, clickY, dp2, 400, 300, 0)
	if wrongX != 5120 {
		t.Fatalf("placing on the first monitor = x %d, want the clamped edge 5120", wrongX)
	}
}

func TestTrayWindowPositionClampsWithinScreen(t *testing.T) {
	screen := &Screen{X: 100, Y: 200, Size: Size{Width: 1000, Height: 800}}

	tests := []struct {
		name                      string
		clickX, clickY            int
		windowWidth, windowHeight int
		offset                    int
		wantX, wantY              int
	}{
		{
			name: "top fifth places below click", clickX: 600, clickY: 250,
			windowWidth: 400, windowHeight: 200, offset: 8,
			wantX: 400, wantY: 258,
		},
		{
			name: "middle fifth centres vertically", clickX: 600, clickY: 600,
			windowWidth: 400, windowHeight: 200, offset: 8,
			wantX: 400, wantY: 500,
		},
		{
			name: "bottom fifth places above click", clickX: 600, clickY: 950,
			windowWidth: 400, windowHeight: 200, offset: 8,
			wantX: 400, wantY: 742,
		},
		{
			name: "left edge clamps", clickX: 110, clickY: 600,
			windowWidth: 400, windowHeight: 200, offset: 0,
			wantX: 100, wantY: 500,
		},
		{
			name: "right edge clamps", clickX: 1080, clickY: 600,
			windowWidth: 400, windowHeight: 200, offset: 0,
			wantX: 700, wantY: 500,
		},
		{
			name: "click above screen clamps to top", clickX: 600, clickY: 100,
			windowWidth: 400, windowHeight: 200, offset: 0,
			wantX: 400, wantY: 200,
		},
		{
			name: "click below screen clamps to bottom", clickX: 600, clickY: 1200,
			windowWidth: 400, windowHeight: 200, offset: 0,
			wantX: 400, wantY: 800,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			x, y := trayWindowPosition(tt.clickX, tt.clickY, screen, tt.windowWidth, tt.windowHeight, tt.offset)
			if x != tt.wantX || y != tt.wantY {
				t.Fatalf("trayWindowPosition = (%d,%d), want (%d,%d)", x, y, tt.wantX, tt.wantY)
			}
			if x < screen.X || x+tt.windowWidth > screen.X+screen.Size.Width {
				t.Fatalf("x %d..%d escapes screen %d..%d", x, x+tt.windowWidth, screen.X, screen.X+screen.Size.Width)
			}
			if y < screen.Y || y+tt.windowHeight > screen.Y+screen.Size.Height {
				t.Fatalf("y %d..%d escapes screen %d..%d", y, y+tt.windowHeight, screen.Y, screen.Y+screen.Size.Height)
			}
		})
	}
}
