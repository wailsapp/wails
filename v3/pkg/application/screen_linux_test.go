//go:build linux && !android && !server

package application

import "testing"

// The monitor layout from #6922: DP-2 is first in GDK's monitor list, while
// DP-0 is primary and holds the panel and tray icon. A click on DP-0 must not
// be attributed to the first monitor.
func issue6922Screens() []*Screen {
	dp2 := &Screen{ID: "0", X: 5120, Y: 0, Size: Size{Width: 1440, Height: 2560}}
	dp0 := &Screen{ID: "1", X: 0, Y: 887, Size: Size{Width: 5120, Height: 1440}}
	return []*Screen{dp2, dp0}
}

func TestScreenAtPointUsesMonitorBounds(t *testing.T) {
	screens := issue6922Screens()
	dp2, dp0 := screens[0], screens[1]

	tests := []struct {
		name string
		x, y int
		want *Screen
	}{
		{name: "tray click on DP-0", x: 2400, y: 1500, want: dp0},
		{name: "top-left of DP-0", x: 0, y: 887, want: dp0},
		{name: "bottom-right of DP-0", x: 5119, y: 2326, want: dp0},
		{name: "DP-2", x: 5120, y: 0, want: dp2},
		{name: "bottom-right of DP-2", x: 6559, y: 2559, want: dp2},
		{name: "gap above DP-0", x: 2400, y: 100, want: nil},
		{name: "right of every monitor", x: 6560, y: 0, want: nil},
		{name: "negative coordinate", x: -1, y: 0, want: nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := screenAtPoint(screens, tt.x, tt.y); got != tt.want {
				t.Fatalf("screenAtPoint(%d, %d) = %+v, want %+v", tt.x, tt.y, got, tt.want)
			}
		})
	}
}

func TestScreenAtPointSkipsNilScreens(t *testing.T) {
	right := &Screen{X: 100, Y: 0, Size: Size{Width: 100, Height: 100}}
	screens := []*Screen{nil, right}
	if got := screenAtPoint(screens, 150, 50); got != right {
		t.Fatalf("screenAtPoint = %+v, want %+v", got, right)
	}
	if got := screenAtPoint(nil, 0, 0); got != nil {
		t.Fatalf("screenAtPoint(nil, 0, 0) = %+v, want nil", got)
	}
}
