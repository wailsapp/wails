//go:build darwin && purego && !ios && !server

package application

import "testing"

func TestMacSuppressesIncrementalRendering(t *testing.T) {
	tests := []struct {
		name    string
		version nsOperatingSystemVersion
		want    bool
	}{
		{name: "macOS 12", version: nsOperatingSystemVersion{Major: 12}, want: true},
		{name: "macOS 15", version: nsOperatingSystemVersion{Major: 15, Minor: 7}, want: true},
		{name: "macOS 26 under its compatibility number", version: nsOperatingSystemVersion{Major: 16}, want: false},
		{name: "macOS 26", version: nsOperatingSystemVersion{Major: 26}, want: false},
		{name: "macOS 27", version: nsOperatingSystemVersion{Major: 27, Patch: 1}, want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := macSuppressesIncrementalRendering(tt.version); got != tt.want {
				t.Errorf("macSuppressesIncrementalRendering(%+v) = %v, want %v", tt.version, got, tt.want)
			}
		})
	}
}
