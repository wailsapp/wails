//go:build linux && !android && !server

package application

import (
	"errors"
	"path/filepath"
	"testing"
)

func TestGTKThemeDark(t *testing.T) {
	config := "/home/u/.config"
	ini := func(version string) string { return filepath.Join(config, version, "settings.ini") }
	for _, test := range []struct {
		name  string
		env   map[string]string
		files map[string]string
		xfce  string
		gnome string
		want  bool
	}{
		{name: "nothing to go on"},
		{name: "GTK_THEME overrides", env: map[string]string{"GTK_THEME": "Adwaita:dark"}, want: true},
		{name: "GTK_THEME overrides a dark desktop", env: map[string]string{"GTK_THEME": "Adwaita"}, xfce: "Adwaita-dark"},
		{name: "prefer dark, as a number", files: map[string]string{ini("gtk-4.0"): "[Settings]\ngtk-application-prefer-dark-theme=1\n"}, want: true},
		{name: "prefer dark, as a word", files: map[string]string{ini("gtk-3.0"): "[Settings]\ngtk-application-prefer-dark-theme = true\n"}, want: true},
		{name: "not preferring", files: map[string]string{ini("gtk-4.0"): "gtk-application-prefer-dark-theme=0\n"}},
		{name: "a dark name in settings.ini", files: map[string]string{ini("gtk-3.0"): "gtk-theme-name=Arc-Dark\n"}, want: true},
		{name: "Xfce's theme", xfce: "Adwaita-dark", want: true},
		{name: "Xfce's light theme beats a stale file", xfce: "Greybird", files: map[string]string{ini("gtk-3.0"): "gtk-theme-name=Arc-Dark\n"}},
		{name: "GNOME's theme", gnome: "Yaru-dark", want: true},
		{name: "a name that only looks it", xfce: "Darkwood"},
	} {
		t.Run(test.name, func(t *testing.T) {
			sources := gtkThemeSources{
				env: func(key string) string {
					if key == "HOME" {
						return "/home/u"
					}
					return test.env[key]
				},
				read: func(path string) ([]byte, error) {
					if text, ok := test.files[path]; ok {
						return []byte(text), nil
					}
					return nil, errors.New("no such file")
				},
				run: func(name string, _ ...string) string {
					if name == "xfconf-query" {
						return test.xfce
					}
					return test.gnome
				},
			}
			if got := gtkThemeDark(sources); got != test.want {
				t.Fatalf("got %v", got)
			}
		})
	}
}
