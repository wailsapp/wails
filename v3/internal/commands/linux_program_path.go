package commands

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/wailsapp/wails/v3/internal/flags"
	"github.com/wailsapp/wails/v3/internal/packager"
	"github.com/wailsapp/wails/v3/internal/wake/pipeline"
)

// Packages once installed the program in /usr/local/bin, and now do in /usr/bin.
// A desktop entry with a command of its own can still name the old path.

// startsOldProgramPath reports whether a desktop entry names the program in
// /usr/local/bin, also as an argument of another command such as env.
func startsOldProgramPath(entry []byte, binaryName string) bool {
	if !bytes.Equal(entry, withCurrentProgramPath(entry, binaryName)) {
		return true
	}
	// In quotes, a space is part of the argument, except in the command of a shell.
	path := "/usr/local/bin/" + regexp.QuoteMeta(binaryName)
	quoted := regexp.MustCompile(`([ \t]-[a-z]*c[ \t]+)?"((?:[^"\\\n]|\\+[^\\\n])*)"`)
	same := regexp.MustCompile(`^(?:.*=)?` + path + `$`)
	entry = quoted.ReplaceAllFunc(entry, func(match []byte) []byte {
		parts := quoted.FindSubmatch(match)
		if len(parts[1]) > 0 || same.Match(parts[2]) {
			return append([]byte(" "), bytes.ReplaceAll(parts[2], []byte(`"`), []byte(" "))...)
		}
		return []byte(" ")
	})
	argument := regexp.MustCompile(`(?m)^Exec[ \t]*=(?:.*[\s"'=;])?` + path + `(?:[\s"';\\]|$)`)
	return argument.Match(entry)
}

func oldProgramPathNotice(file, binaryName string) string {
	return fmt.Sprintf("%s starts /usr/local/bin/%s, but the package installs the program as /usr/bin/%s. Change the path, or the menu entry may not start the application.", file, binaryName, binaryName)
}

// oldProgramPathNotices is about the desktop entry of a project with a wails.yaml.
// Packaging updates a plain command itself, and a template has its own paths.
func (h *manifestHandler) oldProgramPathNotices(packages ...pipeline.PackageSpec) []string {
	source := h.config.Targets.Linux.DesktopEntry
	if source == "" {
		return nil
	}
	var notices []string
	for _, spec := range packages {
		if spec.Config.Template != "" || !slices.Contains([]string{"deb", "rpm", "archlinux"}, spec.Format) {
			continue
		}
		path, err := existingPathInsideProject(h.root, source)
		if err != nil {
			continue // packaging has read it before
		}
		entry, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		name := spec.Project.BinaryName
		if startsOldProgramPath(withCurrentProgramPath(entry, name), name) {
			notices = append(notices, oldProgramPathNotice(filepath.ToSlash(source), name))
		}
	}
	slices.Sort(notices)
	return slices.Compact(notices) // each format says the same
}

// packageProgramPathNotices is about the desktop entries that an nfpm configuration
// installs, such as one that a Taskfile makes with an EXEC of its own.
func packageProgramPathNotices(options *flags.ToolPackage) []string {
	format := strings.ToLower(options.Format)
	if !slices.Contains([]string{"deb", "rpm", "archlinux"}, format) || options.CreateDMG || options.ConfigPath == "" {
		return nil
	}
	contents, err := packager.Contents(packager.PackageType(format), options.ConfigPath)
	if err != nil {
		return nil // packaging reports it
	}
	name := options.ExecutableName
	_, installed := contents["/usr/bin/"+name]
	if _, old := contents["/usr/local/bin/"+name]; old || !installed {
		return nil
	}
	var notices []string
	for destination, source := range contents {
		if !strings.HasSuffix(destination, ".desktop") {
			continue
		}
		if entry, err := os.ReadFile(source); err == nil && startsOldProgramPath(entry, name) {
			notices = append(notices, oldProgramPathNotice(filepath.ToSlash(source), name))
		}
	}
	slices.Sort(notices)
	return notices
}
