//go:build windows

package w32

import "testing"

func TestCenteredWindowOriginClampsToWorkArea(t *testing.T) {
	cases := []struct {
		name                         string
		left, top, right, bottom     int32
		winW, winH                   int32
		wantX, wantY                 int32
	}{
		{
			name: "fits inside primary work area",
			left: 0, top: 0, right: 1280, bottom: 760,
			winW: 800, winH: 600,
			wantX: 240, wantY: 80,
		},
		{
			name: "larger than work area clamps to top-left",
			left: 0, top: 0, right: 1280, bottom: 760,
			winW: 1320, winH: 840,
			wantX: 0, wantY: 0,
		},
		{
			name: "oversized window on secondary monitor with non-zero work area origin",
			left: 1920, top: 40, right: 3200, bottom: 800,
			winW: 1400, winH: 900,
			wantX: 1920, wantY: 40,
		},
		{
			name: "wider than work area but shorter clamps X only",
			left: 0, top: 0, right: 1280, bottom: 800,
			winW: 1400, winH: 400,
			wantX: 0, wantY: 200,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			gotX, gotY := centeredWindowOrigin(tc.left, tc.top, tc.right, tc.bottom, tc.winW, tc.winH)
			if gotX != tc.wantX || gotY != tc.wantY {
				t.Fatalf("centeredWindowOrigin() = (%d, %d), want (%d, %d)", gotX, gotY, tc.wantX, tc.wantY)
			}
		})
	}
}
