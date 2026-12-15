// Package targetconfig brings the user's defaults for deploy targets into a project's
// resolved configuration: a value the project sets stays, and one it leaves out comes
// from ~/.config/wails/defaults.yaml. The result is for this run: it is never written
// to the project. Signing has its own rules, in internal/signingconfig.
package targetconfig

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/wailsapp/wails/v3/internal/defaults"
	"github.com/wailsapp/wails/v3/internal/deploytargets"
	"github.com/wailsapp/wails/v3/internal/wake/manifest"
)

// ApplyDefaults reads the defaults file and applies it to a copy of config.
func ApplyDefaults(config manifest.Config) (manifest.Config, error) {
	path, err := defaults.GetDefaultsPath()
	if err != nil {
		// Somewhere with no home folder, as a build machine may be, has no defaults.
		return config, nil
	}
	global, err := defaults.Load()
	if err != nil {
		// A build that needs nothing from the file is not stopped by it, and one that
		// is signing still hears about it from internal/signingconfig.
		fmt.Fprintf(os.Stderr, "Warning: your defaults were left out of this build: %s: %v\n", path, err)
		return config, nil
	}
	return Apply(config, global, path)
}

// Apply fills in what the project leaves out. A value counts as the project's when the
// manifest names it, so that false, 0 and [] are kept as much as any other.
func Apply(config manifest.Config, global defaults.GlobalDefaults, source string) (manifest.Config, error) {
	config.Origins = cloneOrigins(config.Origins)
	for _, field := range deploytargets.AllFields() {
		if len(field.Global) == 0 || field.Signing {
			continue
		}
		set := setters[field.ID]
		if set == nil {
			return config, fmt.Errorf("target default %s has nowhere to go", field.ID)
		}
		value := global.Value(field.Global...)
		if value == nil {
			continue
		}
		var missing []string
		for _, place := range field.Places {
			if config.Origins[place.Origin()].Kind != manifest.OriginManifest {
				missing = append(missing, place.Origin())
			}
		}
		if len(missing) == 0 {
			continue
		}
		for _, origin := range missing {
			if err := set(&config, origin, value); err != nil {
				return config, fmt.Errorf("%s in %s: %w", strings.Join(field.Global, "."), source, err)
			}
			config.Origins[origin] = globalOrigin(source)
		}
	}
	return config, nil
}

func cloneOrigins(origins map[string]manifest.Origin) map[string]manifest.Origin {
	result := make(map[string]manifest.Origin, len(origins))
	for field, origin := range origins {
		result[field] = origin
	}
	return result
}

func globalOrigin(source string) manifest.Origin {
	return manifest.Origin{Kind: manifest.OriginGlobal, Range: manifest.SourceRange{Filename: source}}
}

type setter func(config *manifest.Config, origin string, value any) error

func text(target func(*manifest.Config) *string) setter {
	return func(config *manifest.Config, _ string, value any) error {
		*target(config) = fmt.Sprint(value)
		return nil
	}
}

func number(target func(*manifest.Config) *int) setter {
	return func(config *manifest.Config, _ string, value any) error {
		switch v := value.(type) {
		case int:
			*target(config) = v
		case string:
			parsed, err := strconv.Atoi(v)
			if err != nil {
				return fmt.Errorf("%q is not a whole number", v)
			}
			*target(config) = parsed
		default:
			return fmt.Errorf("%v is not a whole number", value)
		}
		return nil
	}
}

func list(target func(*manifest.Config) *[]string) setter {
	return func(config *manifest.Config, _ string, value any) error {
		*target(config) = deploytargets.SplitList(deploytargets.TextOf(deploytargets.List, value))
		return nil
	}
}

func globalPath(value any) (string, error) {
	path := fmt.Sprint(value)
	if rest, found := strings.CutPrefix(path, "~/"); found {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		path = filepath.Join(home, rest)
	}
	if !filepath.IsAbs(path) {
		return "", fmt.Errorf("%q has to be a full path", path)
	}
	return path, nil
}

func dmgPath(target func(*manifest.DMGPackage) *string) setter {
	return func(config *manifest.Config, _ string, value any) error {
		path, err := globalPath(value)
		if err != nil {
			return err
		}
		dmg := &config.Package.Darwin.DMG
		*target(dmg) = path
		dmg.GlobalPaths = append(dmg.GlobalPaths[:len(dmg.GlobalPaths):len(dmg.GlobalPaths)], path)
		return nil
	}
}

func nsis(c *manifest.Config) *manifest.NSISPackage         { return &c.Package.Windows.NSIS }
func dmg(c *manifest.Config) *manifest.DMGPackage           { return &c.Package.Darwin.DMG }
func appImage(c *manifest.Config) *manifest.AppImagePackage { return &c.Package.Linux.AppImage }

// setters puts each value where the planner reads it. Every field with a place in the
// defaults file has one, and a test holds it to that.
var setters = map[string]setter{
	"project.company": text(func(c *manifest.Config) *string { return &c.Project.CompanyName }),

	"darwin.minimum_version": text(func(c *manifest.Config) *string { return &c.Targets.Darwin.MinimumVersion }),
	"dmg.window_width":       number(func(c *manifest.Config) *int { return &dmg(c).WindowWidth }),
	"dmg.window_height":      number(func(c *manifest.Config) *int { return &dmg(c).WindowHeight }),
	"dmg.volume_icon":        dmgPath(func(d *manifest.DMGPackage) *string { return &d.VolumeIcon }),
	"dmg.file_icon":          dmgPath(func(d *manifest.DMGPackage) *string { return &d.FileIcon }),
	"dmg.background":         dmgPath(func(d *manifest.DMGPackage) *string { return &d.Background }),

	"nsis.install_scope":     text(func(c *manifest.Config) *string { return &nsis(c).InstallScope }),
	"nsis.language":          text(func(c *manifest.Config) *string { return &nsis(c).Language }),
	"nsis.shortcuts":         text(func(c *manifest.Config) *string { return &nsis(c).Shortcuts }),
	"nsis.compression":       text(func(c *manifest.Config) *string { return &nsis(c).Compression }),
	"nsis.install_directory": text(func(c *manifest.Config) *string { return &nsis(c).InstallDirectory }),
	"nsis.webview2":          text(func(c *manifest.Config) *string { return &nsis(c).WebView2 }),
	"nsis.license": func(config *manifest.Config, _ string, value any) error {
		path, err := globalPath(value)
		if err != nil {
			return err
		}
		installer := nsis(config)
		installer.License = path
		installer.GlobalPaths = append(installer.GlobalPaths[:len(installer.GlobalPaths):len(installer.GlobalPaths)], path)
		return nil
	},
	"nsis.defines": func(config *manifest.Config, _ string, value any) error {
		pairs, err := deploytargets.SplitPairs(deploytargets.TextOf(deploytargets.Pairs, value))
		if err != nil {
			return err
		}
		nsis(config).Defines = pairs
		return nil
	},

	"msix.publisher": text(func(c *manifest.Config) *string { return &c.Package.Windows.MSIX.Publisher }),

	"linux.maintainer": func(config *manifest.Config, origin string, value any) error {
		format := strings.TrimSuffix(strings.TrimPrefix(origin, `packages["`), `"].maintainer`)
		target := map[string]*manifest.LinuxPackage{"deb": &config.Package.Linux.Deb, "rpm": &config.Package.Linux.RPM, "archlinux": &config.Package.Linux.ArchLinux, "void": &config.Package.Linux.Void}[format]
		if target == nil {
			return fmt.Errorf("no package %s", format)
		}
		target.Maintainer = fmt.Sprint(value)
		return nil
	},
	"deb.section":            text(func(c *manifest.Config) *string { return &c.Package.Linux.Deb.Section }),
	"deb.dependencies":       list(func(c *manifest.Config) *[]string { return &c.Package.Linux.Deb.Dependencies }),
	"rpm.dependencies":       list(func(c *manifest.Config) *[]string { return &c.Package.Linux.RPM.Dependencies }),
	"archlinux.dependencies": list(func(c *manifest.Config) *[]string { return &c.Package.Linux.ArchLinux.Dependencies }),
	"void.dependencies":      list(func(c *manifest.Config) *[]string { return &c.Package.Linux.Void.Dependencies }),

	"appimage.categories":  list(func(c *manifest.Config) *[]string { return &appImage(c).Categories }),
	"appimage.gtk_version": number(func(c *manifest.Config) *int { return &appImage(c).GTKVersion }),
	"appimage.update_info": text(func(c *manifest.Config) *string { return &appImage(c).UpdateInfo }),
	"appimage.checksum": func(config *manifest.Config, _ string, value any) error {
		on, ok := value.(bool)
		if !ok {
			return fmt.Errorf("%v is not true or false", value)
		}
		appImage(config).Checksum = on
		return nil
	},

	"ios.minimum_version": text(func(c *manifest.Config) *string { return &c.Targets.IOS.MinimumVersion }),
	"android.minimum_sdk": number(func(c *manifest.Config) *int { return &c.Targets.Android.MinimumSDK }),
	"android.target_sdk":  number(func(c *manifest.Config) *int { return &c.Targets.Android.TargetSDK }),
}
