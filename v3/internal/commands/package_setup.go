package commands

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/wailsapp/wails/v3/internal/buildmeta"
	"github.com/wailsapp/wails/v3/internal/setupbuild"
	"github.com/wailsapp/wails/v3/internal/wake/pipeline"
	"github.com/wailsapp/wails/v3/internal/winsetup"
)

// setupToolkit, when set, is the toolkit the installer program is built from, instead
// of the project's: for tests, whose projects do not require the toolkit.
var setupToolkit string

// packageSetup makes the Windows installer with the Go installer, which needs neither
// NSIS nor Windows. It installs what the stock NSIS script does, where it does, under
// the same names, so it upgrades or removes an install that NSIS made, and the other
// way round.
func (h *manifestHandler) packageSetup(ctx context.Context, s pipeline.PackageSpec) (pipeline.RunResult, error) {
	options, cleanup, err := h.setupOptions(s)
	defer cleanup()
	if err != nil {
		return pipeline.RunResult{}, err
	}
	if err := setupbuild.Create(ctx, options); err != nil {
		return pipeline.RunResult{}, err
	}
	return pipeline.RunResult{Detail: "Made the installer with Go: no NSIS was used"}, nil
}

func (h *manifestHandler) setupOptions(s pipeline.PackageSpec) (setupbuild.Options, func(), error) {
	cleanup := func() {}
	info, err := buildmeta.Parse(s.Project.Version)
	if err != nil {
		return setupbuild.Options{}, cleanup, err
	}
	numeric, err := info.Windows()
	if err != nil {
		return setupbuild.Options{}, cleanup, err
	}
	scope := s.Config.InstallScope
	if scope == "" {
		scope = "machine" // as wails_tools.nsh
	}
	shortcuts := s.Config.Shortcuts
	if !slices.Contains([]string{"", "both", "start_menu", "desktop", "none"}, shortcuts) {
		return setupbuild.Options{}, cleanup, fmt.Errorf("installer shortcuts must be both, start_menu, desktop or none, got %q", shortcuts)
	}
	config := winsetup.Config{
		ProjectName: s.Project.Name, ProductName: s.Project.ProductName, CompanyName: s.Project.CompanyName,
		Version: info.Core, Executable: s.Project.BinaryName + ".exe", Arch: s.TargetArch, Scope: scope,
		InstallDirectory: strings.ReplaceAll(s.Config.Directory, "/", `\`),
		StartMenu:        shortcuts == "" || shortcuts == "both" || shortcuts == "start_menu",
		Desktop:          shortcuts == "" || shortcuts == "both" || shortcuts == "desktop",
	}
	windowsAssets := filepath.Join(h.root, s.Assets, "windows")
	options := setupbuild.Options{
		Output: filepath.Join(h.root, s.Output), Primary: setupbuild.File{Name: config.Executable, Path: filepath.Join(h.root, s.Binary)},
		Version: numeric, Copyright: s.Project.Copyright, Project: h.root, Toolkit: setupToolkit, Environment: mergeEnvironment(os.Environ(), h.environment),
	}
	if icon := filepath.Join(windowsAssets, "icon.ico"); fileExists(icon) {
		options.Icon = icon
	}
	for _, binary := range s.Companions {
		options.Files = append(options.Files, setupbuild.File{Name: binary.Name, Path: filepath.Join(h.root, binary.Path)})
	}
	icons := map[string]bool{}
	for _, association := range s.Associations {
		if len(association.Platforms) > 0 && !slices.Contains(association.Platforms, "windows") {
			continue
		}
		icon := ""
		if association.Icon != "" {
			icon = association.Icon + ".ico"
			path := filepath.Join(windowsAssets, icon)
			if !fileExists(path) {
				return options, cleanup, fmt.Errorf("file association %s: no icon %s in %s", association.Name, icon, windowsAssets)
			}
			if !icons[icon] {
				icons[icon] = true
				options.Files = append(options.Files, setupbuild.File{Name: icon, Path: path})
			}
		}
		for _, extension := range association.Extensions {
			config.Associations = append(config.Associations, winsetup.Association{Ext: strings.TrimPrefix(extension, "."), Name: association.Name, Description: association.Description, Icon: icon})
		}
	}
	for _, protocol := range s.Protocols {
		config.Protocols = append(config.Protocols, winsetup.Protocol{Scheme: protocol.Scheme, Description: protocol.Description})
	}
	if s.Config.License != "" {
		if options.License, err = h.packagePath(s, s.Config.License); err != nil {
			return options, cleanup, fmt.Errorf("package nsis license: %w", err)
		}
	}
	if packageNeedsWebView2(s) {
		folder, err := os.MkdirTemp("", "wails-webview2-*")
		if err != nil {
			return options, cleanup, err
		}
		cleanup = func() { os.RemoveAll(folder) }
		options.WebView2Bootstrapper = filepath.Join(folder, "MicrosoftEdgeWebview2Setup.exe")
		if err := os.WriteFile(options.WebView2Bootstrapper, webview2Bootstrapper, 0o644); err != nil {
			return options, cleanup, err
		}
	}
	options.Config = config
	return options, cleanup, nil
}

func fileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.Mode().IsRegular()
}
