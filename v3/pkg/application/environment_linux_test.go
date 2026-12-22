//go:build linux && !android

package application

import "testing"

func TestDetectCompositor(t *testing.T) {
	for _, tt := range []struct {
		name          string
		env           map[string]string
		want          string
		followsCursor bool
	}{
		{"nothing set", nil, "unknown", false},
		{"niri socket", map[string]string{"NIRI_SOCKET": "/run/niri.sock"}, "niri", true},
		{"niri socket and another desktop", map[string]string{"NIRI_SOCKET": "/run/niri.sock", "XDG_CURRENT_DESKTOP": "GNOME"}, "niri", true},
		{"niri desktop", map[string]string{"XDG_CURRENT_DESKTOP": "niri"}, "niri", true},
		{"niri first in a list", map[string]string{"XDG_CURRENT_DESKTOP": "niri:GNOME"}, "niri", true},
		{"niri last in a list", map[string]string{"XDG_CURRENT_DESKTOP": "GNOME:Niri"}, "niri", true},
		{"a name that contains niri", map[string]string{"XDG_CURRENT_DESKTOP": "notniri"}, "notniri", false},
		{"a list without niri", map[string]string{"XDG_CURRENT_DESKTOP": "ubuntu:GNOME"}, "ubuntu:gnome", false},
		{"sway socket first", map[string]string{"SWAYSOCK": "/run/sway.sock", "XDG_CURRENT_DESKTOP": "niri"}, "sway", true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			for _, key := range []string{"HYPRLAND_INSTANCE_SIGNATURE", "SWAYSOCK", "I3SOCK", "NIRI_SOCKET", "XDG_CURRENT_DESKTOP"} {
				t.Setenv(key, tt.env[key])
			}
			if got := detectCompositor(); got != tt.want {
				t.Errorf("detectCompositor() = %q, want %q", got, tt.want)
			}
			if got := detectFocusFollowsMouse(); got != tt.followsCursor {
				t.Errorf("detectFocusFollowsMouse() = %v, want %v", got, tt.followsCursor)
			}
		})
	}
}
