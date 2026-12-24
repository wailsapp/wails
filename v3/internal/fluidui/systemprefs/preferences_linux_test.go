//go:build linux && !android

package systemprefs

import (
	"github.com/godbus/dbus/v5"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"testing"
	"time"
)

func TestPortalPartialSnapshotAndDesktopFallback(t *testing.T) {
	p := fluidui.SystemPreferences{}
	applyPortal(&p, map[string]map[string]dbus.Variant{
		"org.freedesktop.appearance":  {"color-scheme": dbus.MakeVariant(uint32(1)), "contrast": dbus.MakeVariant(uint32(0)), "accent-color": dbus.MakeVariant([]interface{}{.2, .4, .6})},
		"org.gnome.desktop.interface": {"text-scaling-factor": dbus.MakeVariant(1.5), "enable-animations": dbus.MakeVariant(false), "clock-format": dbus.MakeVariant("24h")},
	})
	if !p.Dark || p.HighContrast || !p.ReducedMotion || p.TextScale != 1.5 || !p.Hour24 || p.Accent.R != 51 {
		t.Fatalf("portal decode: %+v", p)
	}
	if p.Known&fluidui.PreferenceLocale != 0 || p.Known&fluidui.PreferenceWeekStart != 0 {
		t.Fatal("invented unavailable preferences")
	}
}

func TestNoPreferenceOnlyMeansLightAfterAScheme(t *testing.T) {
	colorSchemeReported.Store(false)
	t.Cleanup(func() { colorSchemeReported.Store(false) })
	scheme := func(v uint32) fluidui.SystemPreferences {
		p := fluidui.SystemPreferences{}
		applyPortal(&p, map[string]map[string]dbus.Variant{"org.freedesktop.appearance": {"color-scheme": dbus.MakeVariant(v)}})
		return p
	}
	if p := scheme(0); p.Known&fluidui.PreferenceColorScheme != 0 {
		t.Fatalf("no preference at the start claimed a scheme: %+v", p)
	}
	if p := scheme(1); !p.Dark || p.Known&fluidui.PreferenceColorScheme == 0 {
		t.Fatalf("dark: %+v", p)
	}
	if p := scheme(0); p.Dark || p.Known&fluidui.PreferenceColorScheme == 0 {
		t.Fatalf("no preference after dark: %+v", p)
	}
	if p := scheme(2); p.Dark || p.Known&fluidui.PreferenceColorScheme == 0 {
		t.Fatalf("light: %+v", p)
	}
}

func TestMotionPreferencePrecedence(t *testing.T) {
	for _, tc := range []struct {
		name               string
		motion, animations any
		known, reduced     bool
	}{
		{"reduce", uint32(1), true, true, true},
		{"no preference", uint32(0), false, true, false},
		{"unknown enum", uint32(7), false, true, false},
		{"malformed", true, nil, false, false},
		{"fallback", nil, false, true, true},
		{"absent", nil, nil, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			settings := map[string]map[string]dbus.Variant{}
			if tc.motion != nil {
				settings["org.freedesktop.appearance"] = map[string]dbus.Variant{"reduced-motion": dbus.MakeVariant(tc.motion)}
			}
			if tc.animations != nil {
				settings["org.gnome.desktop.interface"] = map[string]dbus.Variant{"enable-animations": dbus.MakeVariant(tc.animations)}
			}
			var p fluidui.SystemPreferences
			applyPortal(&p, settings)
			if (p.Known&fluidui.PreferenceReducedMotion != 0) != tc.known || p.ReducedMotion != tc.reduced {
				t.Fatalf("motion preference = %+v", p)
			}
		})
	}
}

func TestPortalChangeBroadcastAndDisconnect(t *testing.T) {
	conn := new(dbus.Conn)
	s := sessionBus{conn: conn, changed: make(chan struct{})}
	signals := make(chan *dbus.Signal)
	original := s.changed
	go s.listen(conn, signals)
	signals <- &dbus.Signal{Name: portalInterface + ".SettingChanged", Body: []any{"unrelated"}}
	signals <- &dbus.Signal{} // the listener has processed the previous signal
	select {
	case <-original:
		t.Fatal("unrelated namespace woke subscribers")
	default:
	}
	signals <- &dbus.Signal{Name: portalInterface + ".SettingChanged", Body: []any{"org.freedesktop.appearance"}}
	select {
	case <-original:
	case <-time.After(time.Second):
		t.Fatal("settings change did not wake subscribers")
	}
	s.Lock()
	next := s.changed
	s.Unlock()
	if next == nil || next == original {
		t.Fatal("missing channel for the next snapshot")
	}
	close(signals)
	select {
	case <-next:
	case <-time.After(time.Second):
		t.Fatal("disconnect did not wake subscribers")
	}
}
