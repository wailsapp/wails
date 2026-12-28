package packager

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"debug/elf"
	"encoding/binary"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/goreleaser/nfpm/v2"
	"github.com/goreleaser/nfpm/v2/files"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// elfFile is as much of a program or library as debug/elf asks for, followed by a text.
func elfFile(text string) string {
	header := elf.Header64{Type: uint16(elf.ET_DYN), Machine: uint16(elf.EM_X86_64), Version: 1, Ehsize: 64}
	copy(header.Ident[:], elf.ELFMAG+"\x02\x01\x01")
	var data bytes.Buffer
	_ = binary.Write(&data, binary.LittleEndian, header)
	return data.String() + text
}

func TestWhichProgramsGetAnAppArmorProfile(t *testing.T) {
	web, legacy, plain := elfFile("libwebkitgtk-6.0.so.4"), elfFile("libwebkit2gtk-4.1.so.0"), elfFile("")
	needed := []string{"libgtk-4-1", "libwebkitgtk-6.0-4 (>= 2.44)"}
	type contents map[string]string // the installed files and what is in them
	for name, test := range map[string]struct {
		depends    []string
		contents   contents
		postinst   string
		profiles   []string
		unsuitable bool
	}{
		"an app with web windows": {
			depends: needed, contents: contents{"/usr/local/bin/demo": web, "/usr/share/doc/demo": "libwebkitgtk-6.0"},
			profiles: []string{"/u*r/local/bin/demo"},
		},
		"with GTK 3": {
			depends: []string{"libwebkit2gtk-4.1-0"}, contents: contents{"/usr/bin/demo": legacy},
			profiles: []string{"/u*r/bin/demo"},
		},
		"only the program with web windows": {
			depends: needed, contents: contents{"/usr/local/bin/demo": web, "/usr/bin/demo-cli": plain, "/usr/lib/demo/libweb.so.1": web},
			profiles: []string{"/u*r/local/bin/demo"},
		},
		"names like those of libraries": {
			depends: needed, contents: contents{"/usr/bin/com.software.demo": web, "/usr/lib/demo/web.so": web, "/usr/lib/demo/web.so.1.2": web},
			profiles: []string{"/u*r/bin/com.software.demo"},
		},
		"in a folder that is a link": {
			depends: needed, contents: contents{"/bin/demo": web, "/lib64/demo/demo": web, "/libexec/demo": web},
			profiles: []string{"/u*r/bin/demo", "/u*r/lib64/demo/demo", "/l*c/demo"},
		},
		"two of them": {
			depends: needed, contents: contents{"/opt/My Demo/one": web, "/opt/My Demo/two": web},
			profiles: []string{"/o*t/My Demo/one", "/o*t/My Demo/two"},
		},
		"with nearly the same path": {
			depends: needed, contents: contents{"/opt/my demo/one": web, "/opt/my_demo/one": web, "/out/my demo/one": web, "/srv/opt/usr/one": web},
			profiles: []string{"/o*t/my demo/one", "/o*t/my_demo/one", "/out/my demo/one", "/s*v/opt/usr/one"},
		},
		"a program that hides what it loads": {
			depends: needed, contents: contents{"/usr/bin/demo": plain, "/usr/lib/demo/libweb.so": web},
			profiles: []string{"/u*r/bin/demo"},
		},
		"no way to tell which program": {depends: needed, contents: contents{"/usr/bin/one": plain, "/usr/bin/two": plain}},
		"an app without web windows":   {depends: []string{"libgtk-4-1"}, contents: contents{"/usr/bin/demo": web}},
		"no program":                   {depends: needed, contents: contents{"/usr/bin/demo": "#!/bin/sh\nexec firefox libwebkitgtk-6.0\n"}},
		"a profile of its own": {
			depends: needed, contents: contents{"/usr/bin/demo": web, "/etc/apparmor.d/demo": "profile demo /usr/bin/demo {}"},
		},
		"a path that AppArmor reads as a pattern": {depends: needed, contents: contents{"/opt/{demo}/demo": web}},
		"a script in Perl":                        {depends: needed, contents: contents{"/usr/bin/demo": web}, postinst: "#!/usr/bin/perl\n", unsuitable: true},
	} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			info := &nfpm.Info{Name: "demo"}
			info.Depends = test.depends
			for destination, text := range test.contents {
				source := filepath.Join(dir, strconv.Itoa(len(info.Contents)))
				require.NoError(t, os.WriteFile(source, []byte(text), 0o755))
				info.Contents = append(info.Contents, &files.Content{Source: source, Destination: destination})
			}
			if test.postinst != "" {
				info.Scripts.PostInstall = filepath.Join(dir, "postinstall")
				require.NoError(t, os.WriteFile(info.Scripts.PostInstall, []byte(test.postinst), 0o755))
			}
			before := info.Scripts
			out := t.TempDir()
			require.NoError(t, addAppArmorProfile(info, out))
			if len(test.profiles) == 0 {
				assert.Equal(t, before, info.Scripts)
				return
			}
			script, err := os.ReadFile(info.Scripts.PostInstall)
			require.NoError(t, err)
			assert.Equal(t, len(test.profiles), strings.Count(string(script), "\nprofile "))
			for _, program := range test.profiles {
				assert.Contains(t, string(script), " \""+program+"\" flags=(unconfined) {\n  userns,\n")
			}
			files := regexp.MustCompile(`(?m)^\tfile=.*`).FindAllString(string(script), -1)
			slices.Sort(files)
			assert.Len(t, slices.Compact(files), len(test.profiles), "each has a file of its own")
		})
	}
}

// The project's own scripts still run, as they are, after what is added at their top.
func TestAppArmorProfileKeepsTheScripts(t *testing.T) {
	for own, want := range map[string]string{
		"":                                      "#!/bin/sh\n",
		"#!/bin/sh\n\necho own\nexit 0\n":       "#!/bin/sh\n",
		"#!/usr/bin/env bash\necho own\nexit 3": "#!/usr/bin/env bash\n",
		"#! /bin/bash -e\necho own\n":           "#! /bin/bash -e\n",
		"#!/bin/bash":                           "#!/bin/bash\n",
		"echo own\n":                            "#!/bin/sh\n",
	} {
		dir := t.TempDir()
		program, script := filepath.Join(dir, "demo"), filepath.Join(dir, "own")
		require.NoError(t, os.WriteFile(program, []byte(elfFile("libwebkitgtk-6.0.so.4")), 0o755))
		info := &nfpm.Info{Name: "demo"}
		info.Depends = []string{"libwebkitgtk-6.0-4"}
		info.Contents = files.Contents{{Source: program, Destination: "/usr/bin/demo"}}
		if own != "" {
			require.NoError(t, os.WriteFile(script, []byte(own), 0o755))
			info.Scripts.PostInstall, info.Scripts.PreRemove, info.Scripts.PostRemove = script, script, script
		}
		require.NoError(t, addAppArmorProfile(info, t.TempDir()))
		for _, path := range []string{info.Scripts.PostInstall, info.Scripts.PreRemove, info.Scripts.PostRemove} {
			got, err := os.ReadFile(path)
			require.NoError(t, err)
			assert.True(t, strings.HasPrefix(string(got), want), "%q starts with %q", own, got[:20])
			_, rest, _ := strings.Cut(own, "\n")
			if !strings.HasPrefix(own, "#!") {
				rest = own
			}
			assert.True(t, strings.HasSuffix(string(got), " || :\n\n"+rest), "%q ends with %q", own, got[len(got)-40:])
		}
	}
}

// machine runs the scripts of a package as dpkg does, with a directory in place of
// /etc/apparmor.d, a file in place of the kernel's list, and programs in place of AppArmor's
// that note how they are called.
type machine struct {
	t                            *testing.T
	shell, profiles, loaded, bin string
	postinst, prerm, postrm      string
	calls                        string
	parserFails, apparmorIsOff   bool
}

func newMachine(t *testing.T, shell string) *machine {
	dir := t.TempDir()
	m := &machine{t: t, shell: shell, profiles: filepath.Join(dir, "apparmor.d"), loaded: filepath.Join(dir, "loaded"), bin: filepath.Join(dir, "bin"), calls: filepath.Join(dir, "calls")}
	require.NoError(t, os.Mkdir(m.profiles, 0o755))
	require.NoError(t, os.Mkdir(m.bin, 0o755))
	program := filepath.Join(dir, "demo")
	require.NoError(t, os.WriteFile(program, []byte(elfFile("libwebkitgtk-6.0.so.4")), 0o755))
	info := &nfpm.Info{Name: "demo"}
	info.Depends = []string{"libwebkitgtk-6.0-4"}
	info.Contents = files.Contents{{Source: program, Destination: "/opt/my demo/demo"}}
	require.NoError(t, addAppArmorProfile(info, dir))
	m.postinst, m.prerm, m.postrm = info.Scripts.PostInstall, info.Scripts.PreRemove, info.Scripts.PostRemove
	for _, path := range []string{m.postinst, m.prerm, m.postrm} {
		script, err := os.ReadFile(path)
		require.NoError(t, err)
		script = bytes.ReplaceAll(script, []byte("/etc/apparmor.d/"), []byte(m.profiles+"/"))
		script = bytes.ReplaceAll(script, []byte("/sys/kernel/security/apparmor/profiles"), []byte(m.loaded))
		require.NoError(t, os.WriteFile(path, script, 0o755))
	}
	return m
}

// run calls a script, which must succeed whatever happens, and returns AppArmor's calls.
func (m *machine) run(script string, arguments ...string) []string {
	m.t.Helper()
	exit := map[bool]string{true: "exit 1\n", false: "exit 0\n"}
	for name, fails := range map[string]bool{"apparmor_parser": m.parserFails, "aa-enabled": m.apparmorIsOff} {
		stub := "#!/bin/sh\necho " + name + " $* | sed 's! /.*/! !' >> '" + m.calls + "'\n" + exit[fails]
		require.NoError(m.t, os.WriteFile(filepath.Join(m.bin, name), []byte(stub), 0o755))
	}
	require.NoError(m.t, os.WriteFile(m.calls, nil, 0o644))
	cmd := exec.Command(m.shell, append([]string{"-eu", script}, arguments...)...)
	cmd.Env = append(os.Environ(), "PATH="+m.bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	out, err := cmd.CombinedOutput()
	require.NoError(m.t, err)
	assert.Empty(m.t, string(out))
	calls, err := os.ReadFile(m.calls)
	require.NoError(m.t, err)
	return strings.Split(strings.TrimSpace(string(calls)), "\n")
}

func (m *machine) installed() []string {
	entries, err := os.ReadDir(m.profiles)
	require.NoError(m.t, err)
	names := []string{}
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	return names
}

func TestAppArmorScripts(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("needs a shell")
	}
	const (
		file   = "demo_opt.my_demo.demo"
		load   = "apparmor_parser -r -T -W " + file
		unload = "apparmor_parser -R " + file
	)
	for _, shell := range []string{"sh", "bash", "dash", "ksh"} {
		if _, err := exec.LookPath(shell); err != nil {
			continue
		}
		t.Run(shell, func(t *testing.T) {
			m := newMachine(t, shell)
			calls := m.run(m.postinst, "configure", "")
			require.Len(t, calls, 3)
			assert.Contains(t, calls[0], "apparmor_parser -Q -K ")
			assert.Equal(t, []string{"aa-enabled --quiet", load}, calls[1:])
			assert.Equal(t, []string{file}, m.installed())
			profile, err := os.ReadFile(filepath.Join(m.profiles, file))
			require.NoError(t, err)
			assert.Equal(t, `# The package demo replaces this file. Changes go to local/demo_opt.my_demo.demo.
# /opt/my demo/demo stays unconfined, and it and the programs it starts
# may create user namespaces, as every program could before. A star in the path lets any
# other profile for it go first.
abi <abi/4.0>,
include <tunables/global>

profile "demo_opt.my_demo.demo" "/o*t/my demo/demo" flags=(unconfined) {
  userns,

  include if exists <local/demo_opt.my_demo.demo>
}
`, strings.ReplaceAll(string(profile), m.profiles, "/etc/apparmor.d"))
			mode, err := os.Stat(filepath.Join(m.profiles, file))
			require.NoError(t, err)
			assert.Equal(t, os.FileMode(0o644), mode.Mode().Perm())

			// An update replaces it, and a failed one puts it back. Neither unloads it.
			for _, end := range [][]string{{"upgrade", "configure"}, {"abort-upgrade", "abort-upgrade"}} {
				assert.Equal(t, []string{""}, m.run(m.prerm, "upgrade", "2"))
				assert.Empty(t, m.installed())
				assert.Equal(t, []string{""}, m.run(m.postrm, end[0], "1", "2"))
				assert.Contains(t, m.run(m.postinst, end[1], "1"), load)
				assert.Equal(t, []string{file}, m.installed())
			}

			// The new version may have a file of this name itself.
			m.run(m.prerm, "upgrade", "2")
			require.NoError(t, os.WriteFile(filepath.Join(m.profiles, file), nil, 0o644))
			m.run(m.postrm, "upgrade", "2")
			assert.Equal(t, []string{file}, m.installed())

			assert.Equal(t, []string{""}, m.run(m.prerm, "remove"))
			assert.Equal(t, []string{file}, m.installed())
			assert.Equal(t, []string{unload}, m.run(m.postrm, "remove"))
			assert.Empty(t, m.installed())
			assert.Equal(t, []string{""}, m.run(m.postrm, "purge"))

			// AppArmor 3 cannot read it.
			m.parserFails = true
			assert.Len(t, m.run(m.postinst, "configure", ""), 1)
			assert.Empty(t, m.installed())
			m.parserFails = false

			// It is there for a start with AppArmor.
			m.apparmorIsOff = true
			assert.NotContains(t, m.run(m.postinst, "configure", ""), load)
			assert.Equal(t, []string{file}, m.installed())
			m.run(m.postrm, "remove")
			m.apparmorIsOff = false

			// The one that aa-genprof makes for the program has another name and stays.
			theirs := filepath.Join(m.profiles, "opt.my_demo.demo")
			require.NoError(t, os.WriteFile(theirs, []byte("\"/opt/my demo/demo\" {\n}\n"), 0o600))
			assert.Contains(t, m.run(m.postinst, "configure", ""), load)
			assert.Equal(t, []string{unload}, m.run(m.postrm, "remove"))
			assert.Equal(t, []string{"opt.my_demo.demo"}, m.installed())
			require.NoError(t, os.Remove(theirs))

			// Nothing is needed where bwrap has a profile.
			require.NoError(t, os.WriteFile(m.loaded, []byte("glycin.bwrap (enforce)\nbwrap (enforce)\n"), 0o444))
			assert.Equal(t, []string{""}, m.run(m.postinst, "configure", ""))
			assert.Empty(t, m.installed())
			require.NoError(t, os.Remove(m.loaded))
			require.NoError(t, os.WriteFile(m.loaded, []byte("glycin.bwrap (enforce)\nbwrap2 (enforce)\n"), 0o444))
			assert.Contains(t, m.run(m.postinst, "configure", ""), load)
		})
	}
}

// scriptsOf reads the maintainer scripts of a finished .deb.
func scriptsOf(t *testing.T, deb []byte) map[string]string {
	t.Helper()
	archive := deb[len("!<arch>\n"):]
	for len(archive) > 60 { // the size of the header before each file
		name := strings.TrimRight(string(archive[:16]), " /")
		size, err := strconv.Atoi(strings.TrimSpace(string(archive[48:58])))
		require.NoError(t, err)
		if name != "control.tar.gz" {
			archive = archive[60+size+size%2:]
			continue
		}
		compressed, err := gzip.NewReader(bytes.NewReader(archive[60 : 60+size]))
		require.NoError(t, err)
		scripts := map[string]string{}
		for control := tar.NewReader(compressed); ; {
			entry, err := control.Next()
			if err == io.EOF {
				return scripts
			}
			require.NoError(t, err)
			text, err := io.ReadAll(control)
			require.NoError(t, err)
			if script := strings.TrimPrefix(entry.Name, "./"); entry.Mode&0o111 != 0 && entry.Typeflag == tar.TypeReg {
				scripts[script] = string(text)
			}
		}
	}
	t.Fatal("the package has no control.tar.gz")
	return nil
}

func TestDebBringsAnAppArmorProfile(t *testing.T) {
	dir := t.TempDir()
	write := func(name, text string) {
		require.NoError(t, os.WriteFile(filepath.Join(dir, name), []byte(text), 0o755))
	}
	write("demo", elfFile("libwebkitgtk-6.0.so.4"))
	write("postinstall.sh", "#!/bin/sh\necho own\n")
	write("nfpm.yaml", `name: demo
arch: amd64
version: 1.0.0
maintainer: a <a@example.invalid>
description: demo
contents:
  - src: `+filepath.ToSlash(dir)+`/demo
    dst: /usr/local/bin/demo
depends: [libgtk-4-1, libwebkitgtk-6.0-4]
overrides:
  rpm:
    depends: [gtk4, webkitgtk6.0]
scripts:
  postinstall: `+filepath.ToSlash(dir)+`/postinstall.sh
`)
	config, output := filepath.Join(dir, "nfpm.yaml"), filepath.Join(dir, "demo.deb")
	require.NoError(t, CreatePackageFromConfig(DEB, config, output))
	file, err := os.ReadFile(output)
	require.NoError(t, err)
	var written bytes.Buffer
	require.NoError(t, CreatePackageFromConfigWriter(DEB, config, &written))
	for _, deb := range [][]byte{file, written.Bytes()} {
		scripts := scriptsOf(t, deb)
		assert.Len(t, scripts, 3)
		assert.Contains(t, scripts["postinst"], "\nprofile \"demo_usr.local.bin.demo\" \"/u*r/local/bin/demo\" flags=(unconfined) {")
		assert.True(t, strings.HasSuffix(scripts["postinst"], "\necho own\n"))
		assert.Contains(t, scripts["prerm"], "rm -f /etc/apparmor.d/demo_usr.local.bin.demo 2> /dev/null || :\n")
		assert.Contains(t, scripts["postrm"], "apparmor_parser -R ")
	}

	// Only Ubuntu has the restriction.
	var rpm bytes.Buffer
	require.NoError(t, CreatePackageFromConfigWriter(RPM, config, &rpm))
	assert.NotContains(t, rpm.String(), "apparmor")
	assert.Contains(t, rpm.String(), "echo own")
}
