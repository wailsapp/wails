package commands

import (
	"bytes"
	"context"
	"debug/elf"
	"fmt"
	"maps"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/wailsapp/wails/v3/internal/packager"
	"github.com/wailsapp/wails/v3/internal/wake/pipeline"
)

// webKitNeed is why a Linux package needs WebKitGTK. The zero value needs it for nothing.
type webKitNeed struct {
	Why   string // what shows it, such as "web.go:7 opens a web window"
	Guess bool   // nothing does, but nothing shows the contrary either
}

func (n webKitNeed) needed() bool { return n.Why != "" }

// packageNeedsWebKit says why the programs of a Linux package need WebKitGTK. A web
// project's always do. A native project's windows need only GTK 4, and WebKitGTK is opened
// when the first web view is made, so there the GUI programs decide, and what their source
// does with app.Window.
func packageNeedsWebKit(spec pipeline.PackageSpec, webWindows []string, read func(path string) linuxProgram) webKitNeed {
	if !packageUsesWebView(spec) {
		return webKitNeed{}
	}
	if !spec.Project.Native {
		return webKitNeed{Why: "The application shows web pages"}
	}
	if more := len(webWindows) - 1; more > 0 {
		return webKitNeed{Why: fmt.Sprintf("%s (and %d more)", webWindows[0], more)}
	} else if more == 0 {
		return webKitNeed{Why: webWindows[0]}
	}
	var guess webKitNeed
	for _, program := range append([]pipeline.NamedBinary{{Path: spec.Binary, Kind: spec.Project.Kind}}, spec.Companions...) {
		if program.Kind == "cli" || program.Kind == "server" {
			continue
		}
		need := read(program.Path).needsWebKit()
		if !need.needed() {
			continue
		}
		need.Why = path.Base(filepath.ToSlash(program.Path)) + " " + need.Why
		if !need.Guess {
			return need
		}
		guess = need
	}
	return guess
}

// packageNeedsWebKit adds the reason why the source could not be read, if it could not.
func (h *manifestHandler) packageNeedsWebKit(ctx context.Context, spec pipeline.PackageSpec) (need webKitNeed, unread error) {
	var webWindows []string
	if spec.Project.Native && packageUsesWebView(spec) {
		webWindows, unread = h.webWindows(ctx, spec)
	}
	return packageNeedsWebKit(spec, webWindows, func(path string) linuxProgram {
		return readLinuxProgram(filepath.Join(h.root, path))
	}), unread
}

// packageBringsWebKit reports whether a Linux package brings WebKitGTK, or asks for it
// where the project has no list of its own. An AppImage has no such list at all, and goes
// by those of the other packages too.
func (h *manifestHandler) packageBringsWebKit(ctx context.Context, spec pipeline.PackageSpec) bool {
	need, _ := h.packageNeedsWebKit(ctx, spec) // webKitNotices tells of a source it could not read
	linux := h.config.Package.Linux
	return need.needed() || spec.Format == "appimage" && packageUsesWebView(spec) &&
		names(slices.Concat(linux.Deb.Dependencies, linux.RPM.Dependencies, linux.ArchLinux.Dependencies, linux.Void.Dependencies), "webkit")
}

func names(dependencies []string, library string) bool {
	return slices.ContainsFunc(dependencies, func(name string) bool { return strings.Contains(strings.ToLower(name), library) })
}

// webKitPackages is what each distribution calls WebKitGTK for GTK 4, and for GTK 3.
var webKitPackages = map[string][2]string{
	"deb":       {"libwebkitgtk-6.0-4", "libwebkit2gtk-4.1-0"},
	"rpm":       {"webkitgtk6.0", "webkit2gtk4.1"},
	"archlinux": {"webkitgtk-6.0", "webkit2gtk-4.1"},
	"void":      {"libwebkitgtk60", "libwebkit2gtk41"},
}

// webKitNotices is what a developer should know about Linux packages and WebKitGTK: why
// those of a native project have it, and which lack it.
func (h *manifestHandler) webKitNotices(ctx context.Context, packages ...pipeline.PackageSpec) (have, lack []string) {
	formats := map[string][]string{} // by the reason they have it
	for _, spec := range packages {
		if len(spec.Sources) == 0 {
			continue
		}
		library, webKit := "webkitgtk", webKitPackages[spec.Format][0]
		if slices.Contains(spec.Sources[0].Tags, "gtk3") {
			library, webKit = "webkit2gtk", webKitPackages[spec.Format][1]
		}
		list, place := h.ownDependencies(spec)
		own := place != ""
		if own && names(list, library) {
			continue
		}
		need, unread := h.packageNeedsWebKit(ctx, spec)
		switch {
		case need.needed() && own && !need.Guess:
			lack = append(lack, fmt.Sprintf("%s. That needs WebKitGTK, which the %s package does not ask for: add %s to %s.", need.Why, spec.Format, webKit, place))
		case need.needed() && !own && spec.Project.Native:
			formats[need.Why] = append(formats[need.Why], spec.Format)
		case unread != nil && !h.packageBringsWebKit(ctx, spec):
			lack = append(lack, "wails3 could not look through all of the source for web windows ("+firstLine(unread.Error())+"). If the application opens one on Linux, name WebKitGTK in the dependencies of its packages.")
		}
	}
	for _, why := range slices.Sorted(maps.Keys(formats)) {
		slices.Sort(formats[why])
		have = append(have, fmt.Sprintf("%s, so these packages ask for WebKitGTK or bring it: %s.", why, strings.Join(slices.Compact(formats[why]), ", ")))
	}
	slices.Sort(lack)
	return have, slices.Compact(lack) // a package for each architecture says the same
}

// Remark tells a hook what the terminal is told after the build.
func (h *manifestHandler) Remark(ctx context.Context, node pipeline.Node) string {
	spec, ok := node.Spec.(pipeline.PackageSpec)
	if !ok || node.Kind != pipeline.PackageArtifact || spec.TargetOS != "linux" {
		return ""
	}
	have, lack := h.webKitNotices(ctx, spec)
	return strings.Join(slices.Concat(have, lack, h.oldProgramPathNotices(spec)), " ")
}

// ownDependencies is what the project itself says that a Linux package depends on, and where.
// A package without a place has the usual dependencies. For Void there are no usual ones.
func (h *manifestHandler) ownDependencies(spec pipeline.PackageSpec) (list []string, place string) {
	switch {
	case spec.Format == "appimage":
		return nil, ""
	case spec.Config.Template != "":
		list, _ = packager.Dependencies(packager.PackageType(spec.Format), filepath.Join(h.root, spec.Config.Template)) // packaging has read it before
		return list, "its dependencies in " + spec.Config.Template
	case spec.Config.Dependencies != nil || spec.Format == "void":
		return spec.Config.Dependencies, "packages." + spec.Format + ".dependencies in wails.yaml"
	}
	return nil, ""
}

// linuxProgram is what a compiled Linux program says about the windows it makes.
type linuxProgram struct {
	libraries     []string // what it is linked with, and cannot start without
	fluidUI       bool     // it draws windows with FluidUI
	systemWebView bool     // it can put a web view in one
}

// needsWebKit is empty only for a program known to do without WebKitGTK. One whose
// function names cannot be read, being packed or obfuscated, is not known to.
func (p linuxProgram) needsWebKit() webKitNeed {
	switch {
	case p.systemWebView:
		return webKitNeed{Why: "has a system web view"}
	case slices.ContainsFunc(p.libraries, func(name string) bool {
		return strings.HasPrefix(name, "libwebkitgtk-") || strings.HasPrefix(name, "libwebkit2gtk-")
	}):
		return webKitNeed{Why: "is linked with WebKitGTK"}
	case !p.fluidUI:
		return webKitNeed{Why: "does not say what windows it opens", Guess: true}
	}
	return webKitNeed{}
}

// The linker leaves out a function that nothing calls, and stripping keeps the names of
// the others, so the widget's name is in a program that uses it and in no other.
var (
	fluidUIFunction       = []byte("github.com/wailsapp/wails/v3/pkg/fluidui.(*UI).")
	systemWebViewFunction = []byte("github.com/wailsapp/wails/v3/pkg/fluidui.NewSystemWebView\x00")
)

// readLinuxProgram reads a compiled program without running it. It says nothing of a file
// it cannot read as one.
func readLinuxProgram(path string) linuxProgram {
	data, err := os.ReadFile(path)
	if err != nil {
		return linuxProgram{}
	}
	file, err := elf.NewFile(bytes.NewReader(data))
	if err != nil {
		return linuxProgram{}
	}
	libraries, err := file.ImportedLibraries()
	if err != nil {
		return linuxProgram{}
	}
	return linuxProgram{
		libraries:     libraries,
		fluidUI:       bytes.Contains(data, fluidUIFunction),
		systemWebView: bytes.Contains(data, systemWebViewFunction),
	}
}
