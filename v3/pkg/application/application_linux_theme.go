//go:build linux && !android && !server

package application

import (
	"bufio"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// gtkThemeSources are where a desktop with no settings portal keeps its appearance.
type gtkThemeSources struct {
	env  func(string) string
	read func(string) ([]byte, error)
	run  func(string, ...string) string
}

func systemGTKThemeSources() gtkThemeSources {
	return gtkThemeSources{env: os.Getenv, read: os.ReadFile, run: func(name string, args ...string) string {
		ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
		defer cancel()
		output, err := exec.CommandContext(ctx, name, args...).Output()
		if err != nil {
			return ""
		}
		return strings.Trim(strings.TrimSpace(string(output)), "'")
	}}
}

// gtkThemeDark reads the desktop's GTK appearance, for when the settings portal has
// nothing to say: Xfce and others keep it to themselves. GTK_THEME overrides everything,
// as it does in GTK. Then gtk-application-prefer-dark-theme says so outright, and
// otherwise a theme's name says which variant it is. The desktop's own setting comes
// before settings.ini, as XSETTINGS does in GTK. This reads files rather than asking GTK,
// so that it gives the same answer before Run as after, and from any goroutine.
func gtkThemeDark(sources gtkThemeSources) bool {
	if theme := sources.env("GTK_THEME"); theme != "" {
		return darkGTKTheme(theme)
	}
	config := sources.env("XDG_CONFIG_HOME")
	if config == "" {
		config = filepath.Join(sources.env("HOME"), ".config")
	}
	var named string
	for _, version := range []string{"gtk-4.0", "gtk-3.0"} {
		data, err := sources.read(filepath.Join(config, version, "settings.ini"))
		if err != nil {
			continue
		}
		prefers, theme := parseGTKSettings(string(data))
		if prefers {
			return true
		}
		if named == "" {
			named = theme
		}
	}
	if theme := sources.run("xfconf-query", "-c", "xsettings", "-p", "/Net/ThemeName"); theme != "" {
		return darkGTKTheme(theme)
	}
	if theme := sources.run("gsettings", "get", "org.gnome.desktop.interface", "gtk-theme"); theme != "" {
		return darkGTKTheme(theme)
	}
	return darkGTKTheme(named)
}

func parseGTKSettings(text string) (prefersDark bool, theme string) {
	scanner := bufio.NewScanner(strings.NewReader(text))
	for scanner.Scan() {
		key, value, ok := strings.Cut(scanner.Text(), "=")
		if !ok {
			continue
		}
		value = strings.Trim(strings.TrimSpace(value), `"`)
		switch strings.TrimSpace(key) {
		case "gtk-application-prefer-dark-theme":
			prefersDark = value == "1" || strings.EqualFold(value, "true")
		case "gtk-theme-name":
			theme = value
		}
	}
	return prefersDark, theme
}

// darkGTKTheme reads a theme's variant from its name: Adwaita-dark, Arc-Dark, Yaru-dark,
// or Adwaita:dark in GTK_THEME.
func darkGTKTheme(name string) bool {
	name = strings.ToLower(name)
	return strings.HasSuffix(name, "dark") || strings.Contains(name, "-dark") || strings.Contains(name, ":dark")
}
