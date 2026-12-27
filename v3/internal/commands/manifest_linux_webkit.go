package commands

import (
	"bytes"
	"debug/elf"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/wailsapp/wails/v3/internal/wake/pipeline"
)

// packageNeedsWebKit reports whether a Linux package brings WebKitGTK or depends on it. A
// web project's always does. A native project's windows need only GTK 4, and WebKitGTK is
// opened when the first web view is made, so there the GUI programs decide.
//
// A web window beside the native ones (app.Window.NewWithOptions) leaves nothing in the
// program to find: a project that opens one names WebKitGTK in its package dependencies.
func packageNeedsWebKit(spec pipeline.PackageSpec, read func(path string) linuxProgram) bool {
	if !spec.Project.Native || !packageUsesWebView(spec) {
		return packageUsesWebView(spec)
	}
	programs := append([]pipeline.NamedBinary{{Path: spec.Binary, Kind: spec.Project.Kind}}, spec.Companions...)
	return slices.ContainsFunc(programs, func(program pipeline.NamedBinary) bool {
		return program.Kind != "cli" && program.Kind != "server" && read(program.Path).needsWebKit()
	})
}

func (h *manifestHandler) packageNeedsWebKit(spec pipeline.PackageSpec) bool {
	return packageNeedsWebKit(spec, func(path string) linuxProgram {
		return readLinuxProgram(filepath.Join(h.root, path))
	}) || spec.Format == "appimage" && packageUsesWebView(spec) && h.namesWebKit()
}

// namesWebKit reports whether the project names WebKitGTK in the dependencies of one of
// its Linux packages. An AppImage has no such list, and goes by those of the others.
func (h *manifestHandler) namesWebKit() bool {
	linux := h.config.Package.Linux
	return slices.ContainsFunc(slices.Concat(linux.Deb.Dependencies, linux.RPM.Dependencies, linux.ArchLinux.Dependencies, linux.Void.Dependencies), func(name string) bool {
		return strings.Contains(name, "webkitgtk") || strings.Contains(name, "webkit2gtk")
	})
}

// linuxProgram is what a compiled Linux program says about the windows it makes.
type linuxProgram struct {
	libraries     []string // what it is linked with, and cannot start without
	fluidUI       bool     // it draws windows with FluidUI
	systemWebView bool     // it can put a web view in one
}

// needsWebKit is false only for a program known to do without WebKitGTK. One whose
// function names cannot be read, being packed or obfuscated, is not known to.
func (p linuxProgram) needsWebKit() bool {
	return !p.fluidUI || p.systemWebView || slices.ContainsFunc(p.libraries, func(name string) bool {
		return strings.HasPrefix(name, "libwebkitgtk-") || strings.HasPrefix(name, "libwebkit2gtk-")
	})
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
