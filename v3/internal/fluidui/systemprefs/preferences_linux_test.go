//go:build linux && !android

package systemprefs

import (
	"github.com/godbus/dbus/v5"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"testing"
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
