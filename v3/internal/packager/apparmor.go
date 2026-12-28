package packager

import (
	"bytes"
	"debug/elf"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"text/template"

	"github.com/goreleaser/nfpm/v2"
	"github.com/goreleaser/nfpm/v2/files"
)

// WebKitGTK shows every web page in a sandbox made of user namespaces. Since 23.10, Ubuntu
// lets only programs create these whose AppArmor profile says so, and an app without one
// ends when it opens a web window. In Ubuntu 26.04 bwrap, which makes the sandbox, has a
// profile. For the releases before it, the .deb of an app with web windows brings one.
//
// The package's scripts write it, it is not one of the package's files: AppArmor 3, as on
// Ubuntu 22.04 and Debian 12, cannot read it, and its service would then fail to start.

// webKitGTK is part of the library's name, and so of its package's name and of every
// program that loads it.
var webKitGTK = regexp.MustCompile(`libwebkit2?gtk-[0-9]`)

// plainPath matches paths without characters that mean more to AppArmor or a shell.
var plainPath = regexp.MustCompile(`^/[\pL\pN/._+ -]+$`)

// shellLine matches the first line of a script for sh or a shell that reads the same.
var shellLine = regexp.MustCompile(`^#!\s*(\S*/env\s+(-\S+\s+)*)?(\S*/)?(ba|da|a|k|mk)?sh(\s|$)`)

// library matches the names of libraries, but not com.software.demo.
var library = regexp.MustCompile(`\.so(\.[0-9]+)*$`)

// linkedFolder matches the folders that are links into /usr on every system that can read
// the profile. AppArmor knows a program by the path behind the link.
var linkedFolder = regexp.MustCompile(`^/(bin|sbin|lib(?:32|64|x32)?)/`)

// topFolder matches the first folder of a path, which becomes /u*r for /usr. AppArmor takes
// the profile that names more of the path before the first star, so any other one for the
// program goes first, whether it is there already or comes later. Only root can make another
// folder that matches.
var topFolder = regexp.MustCompile(`^/([^/])[^/]+([^/])/`)

type profiledProgram struct {
	Path    string // where the program is after the installation
	File    string // the profile's name, also in /etc/apparmor.d, which only this package uses
	Pattern string // what the profile applies to
}

// addAppArmorProfile makes the package bring an AppArmor profile for its programs with web
// windows, unless it has one of its own. It writes the scripts that do so to dir.
func addAppArmorProfile(info *nfpm.Info, dir string) error {
	if !slices.ContainsFunc(slices.Concat(info.Depends, info.Deb.Predepends, info.Recommends), webKitGTK.MatchString) {
		return nil
	}
	programs, err := webPrograms(info)
	if err != nil || len(programs) == 0 {
		return err
	}
	parts := []struct {
		script *string
		part   *template.Template
		text   []byte
	}{
		{script: &info.Scripts.PostInstall, part: installProfile},
		{script: &info.Scripts.PreRemove, part: updateProfile},
		{script: &info.Scripts.PostRemove, part: removeProfile},
	}
	for i := range parts {
		p := &parts[i]
		if *p.script != "" {
			if p.text, err = os.ReadFile(*p.script); err != nil {
				return err
			}
		}
		if !bytes.HasPrefix(p.text, []byte("#!")) {
			p.text = append([]byte("#!/bin/sh\n"), p.text...) // dpkg runs it with that, too
		}
		first, rest, _ := bytes.Cut(p.text, []byte("\n"))
		if !shellLine.Match(first) {
			fmt.Fprintf(os.Stderr, "%s is not a script for sh or bash, so the package cannot bring an AppArmor profile. The app's web windows need one on Ubuntu 24.04.\n", *p.script)
			return nil
		}
		text := bytes.NewBuffer(append(slices.Clone(first), '\n'))
		if err := p.part.Execute(text, map[string]any{"Package": info.Name, "Programs": programs}); err != nil {
			return err
		}
		text.Write(rest)
		p.text = text.Bytes()
	}
	for _, p := range parts {
		script := filepath.Join(dir, p.part.Name())
		if err := os.WriteFile(script, p.text, 0o755); err != nil {
			return err
		}
		*p.script = script
	}
	return nil
}

// webPrograms finds the package's programs that open web windows. It finds none if the
// package has an AppArmor profile among its files.
func webPrograms(info *nfpm.Info) ([]profiledProgram, error) {
	contents, err := files.PrepareForPackager(info.Contents, info.Umask, string(DEB), info.DisableGlobbing, info.MTime)
	if err != nil {
		return nil, err
	}
	var all, web []profiledProgram
	for _, file := range contents {
		if file.Type == files.TypeDir || file.Type == files.TypeImplicitDir {
			continue
		}
		if strings.HasPrefix(file.Destination, "/etc/apparmor.d/") {
			return nil, nil
		}
		if file.Type != files.TypeFile && file.Type != "" || !plainPath.MatchString(file.Destination) {
			continue
		}
		program, opensWeb, err := readProgram(file.Source)
		if err != nil {
			return nil, err
		}
		if !program || library.MatchString(file.Destination) {
			continue
		}
		location := linkedFolder.ReplaceAllString(file.Destination, "/usr/$1/")
		found := profiledProgram{
			Path:    location,
			File:    info.Name + "_" + strings.NewReplacer("/", ".", " ", "_").Replace(location[1:]),
			Pattern: topFolder.ReplaceAllString(location, "/$1*$2/"),
		}
		for slices.ContainsFunc(all, func(p profiledProgram) bool { return p.File == found.File }) {
			found.File += "_" // as for /opt/a b and /opt/a_b
		}
		if slices.ContainsFunc(all, func(p profiledProgram) bool { return p.Pattern == found.Pattern }) {
			found.Pattern = location // as for /opt and /out
		}
		all = append(all, found)
		if opensWeb {
			web = append(web, found)
		}
	}
	if len(web) == 0 && len(all) == 1 {
		return all, nil // compressed, perhaps, so that the library's name cannot be seen
	}
	return web, nil
}

// readProgram reports whether a file is a program or library for Linux, and whether it
// loads WebKitGTK.
func readProgram(file string) (program, opensWeb bool, err error) {
	binary, err := elf.Open(file)
	if missing := (*fs.PathError)(nil); errors.As(err, &missing) {
		return false, false, err
	}
	if err != nil {
		return false, false, nil
	}
	defer binary.Close()
	if binary.Type != elf.ET_EXEC && binary.Type != elf.ET_DYN {
		return false, false, nil
	}
	data, err := os.ReadFile(file)
	return true, webKitGTK.Match(data), err
}
