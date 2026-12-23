package setupbuild

import (
	"archive/zip"
	"bytes"
	"context"
	"debug/pe"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/tc-hib/winres"
	"github.com/wailsapp/wails/v3/internal/winsetup"
)

func toolkit(t *testing.T) string {
	t.Helper()
	_, file, _, _ := runtime.Caller(0)
	return filepath.Join(filepath.Dir(file), "..", "..")
}

func config() winsetup.Config {
	return winsetup.Config{ProjectName: "notes", ProductName: "Notes", CompanyName: "Acme", Version: "1.2.3", Executable: "notes.exe", Arch: "amd64", Scope: "machine", StartMenu: true, Desktop: true,
		Associations: []winsetup.Association{{Ext: "note", Name: "Notes.Note", Description: "A note", Icon: "note.ico"}}}
}

// An installer made on this computer, for Windows, with Go alone: a Windows program
// for the target whose resources carry what it installs, with an uninstaller inside
// it, and which asks for an administrator only for an install for everyone.
func TestAnInstallerIsMadeWithGoAlone(t *testing.T) {
	if testing.Short() {
		t.Skip("builds the installer program")
	}
	t.Setenv("CC", "/bin/false") // nothing of C is used
	dir := t.TempDir()
	app := filepath.Join(dir, "notes.exe")
	os.WriteFile(app, bytes.Repeat([]byte("the application "), 4096), 0o644)
	icon := filepath.Join(toolkit(t), "internal", "commands", "build_assets", "windows", "icon.ico")
	license := filepath.Join(dir, "LICENSE.rtf")
	os.WriteFile(license, []byte(`{\rtf1 Be nice.}`), 0o644)
	output := filepath.Join(dir, "bin", "notes-amd64-installer.exe")
	for _, arch := range []string{"amd64", "arm64"} {
		c := config()
		c.Arch = arch
		err := Create(context.Background(), Options{Output: output, Config: c, Primary: File{Name: "notes.exe", Path: app}, Files: []File{{Name: "note.ico", Path: icon}}, License: license, Icon: icon, Version: [4]uint16{1, 2, 3, 0}, Copyright: "© Acme", Toolkit: toolkit(t)})
		if err != nil {
			t.Fatal(err)
		}
		data, err := os.ReadFile(output)
		if err != nil {
			t.Fatal(err)
		}
		machine := map[string]uint16{"amd64": pe.IMAGE_FILE_MACHINE_AMD64, "arm64": pe.IMAGE_FILE_MACHINE_ARM64}[arch]
		installer, payload := read(t, data, machine)
		if installer.Uninstaller || installer.Arch != arch || installer.License != ".license.rtf" || installer.WebView2 {
			t.Fatalf("installer config %+v", installer)
		}
		archive, err := zip.NewReader(bytes.NewReader(payload), int64(len(payload)))
		if err != nil {
			t.Fatal(err)
		}
		var names []string
		files := map[string][]byte{}
		for _, f := range archive.File {
			names = append(names, f.Name)
			r, _ := f.Open()
			files[f.Name], _ = io.ReadAll(r)
			r.Close()
		}
		if strings.Join(names, " ") != "notes.exe note.ico uninstall.exe .license.rtf" {
			t.Fatalf("payload %v", names)
		}
		if !bytes.Equal(files["notes.exe"], bytes.Repeat([]byte("the application "), 4096)) {
			t.Fatal("the application changed on the way in")
		}
		uninstaller, rest := read(t, files["uninstall.exe"], machine)
		if !uninstaller.Uninstaller || rest != nil || uninstaller.UninstallKey() != installer.UninstallKey() {
			t.Fatalf("uninstaller %+v", uninstaller)
		}
	}
	// An install for one user asks for nothing more than the user has.
	c := config()
	c.Scope = "user"
	if err := Create(context.Background(), Options{Output: output, Config: c, Primary: File{Name: "notes.exe", Path: app}, Icon: icon, Toolkit: toolkit(t)}); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(output)
	rs, _ := winres.LoadFromEXE(bytes.NewReader(data))
	if manifest := string(first(rs, winres.RT_MANIFEST)); !strings.Contains(manifest, `level="asInvoker"`) {
		t.Fatalf("a user install's manifest: %s", manifest)
	}
	if entries, _ := os.ReadDir(filepath.Dir(output)); len(entries) != 1 {
		t.Fatalf("left behind %v", entries)
	}
}

func read(t *testing.T, data []byte, machine uint16) (winsetup.Config, []byte) {
	t.Helper()
	file, err := pe.NewFile(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	if file.Machine != machine {
		t.Fatalf("machine %#x", file.Machine)
	}
	if header, ok := file.OptionalHeader.(*pe.OptionalHeader64); !ok || header.Subsystem != pe.IMAGE_SUBSYSTEM_WINDOWS_GUI {
		t.Fatal("not a 64-bit Windows GUI program")
	}
	rs, err := winres.LoadFromEXE(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	var c winsetup.Config
	if err := json.Unmarshal(rs.Get(winres.RT_RCDATA, winres.Name(winsetup.ResourceConfig), 0), &c); err != nil {
		t.Fatal(err)
	}
	manifest := string(first(rs, winres.RT_MANIFEST))
	if !strings.Contains(manifest, `level="requireAdministrator"`) || !strings.Contains(manifest, "Microsoft.Windows.Common-Controls") {
		t.Fatalf("manifest %s", manifest)
	}
	var group winres.Identifier
	rs.WalkType(winres.RT_GROUP_ICON, func(id winres.Identifier, _ uint16, _ []byte) bool { group = id; return false })
	if group != winres.ID(1) {
		t.Fatal("no icon group 1, which the wizard shows")
	}
	return c, rs.Get(winres.RT_RCDATA, winres.Name(winsetup.ResourcePayload), 0)
}

func TestAMismatchedOrUnsafeInstallIsRefused(t *testing.T) {
	dir := t.TempDir()
	app := filepath.Join(dir, "notes.exe")
	os.WriteFile(app, []byte("x"), 0o644)
	for name, options := range map[string]Options{
		"another executable": {Config: config(), Primary: File{Name: "other.exe", Path: app}},
		"a pdf licence":      {Config: config(), Primary: File{Name: "notes.exe", Path: app}, License: "eula.pdf"},
		"uninstall.exe":      {Config: config(), Primary: File{Name: "notes.exe", Path: app}, Files: []File{{Name: "Uninstall.exe", Path: app}}},
		"climbing out":       {Config: config(), Primary: File{Name: "notes.exe", Path: app}, Files: []File{{Name: "../x.dll", Path: app}}},
	} {
		options.Output = filepath.Join(dir, "out.exe")
		options.Toolkit = toolkit(t)
		if err := Create(context.Background(), options); err == nil {
			t.Errorf("%s was made", name)
		}
	}
}

func TestTheProgramIsBuiltForWindowsWithGoAlone(t *testing.T) {
	got := buildEnvironment([]string{"PATH=/bin", "GOOS=linux", "CGO_ENABLED=1", "GOWORK=/w/go.work", "CC=gcc", "GOFLAGS=-mod=mod"}, "arm64")
	want := "PATH=/bin GOOS=windows GOARCH=arm64 CGO_ENABLED=0 GOWORK=off GOFLAGS=-mod=readonly"
	if strings.Join(got, " ") != want {
		t.Fatal(got)
	}
}

// first is the first resource of a type, in whatever language it was given.
func first(rs *winres.ResourceSet, typeID winres.Identifier) []byte {
	var data []byte
	rs.WalkType(typeID, func(_ winres.Identifier, _ uint16, d []byte) bool { data = d; return false })
	return data
}

// A released toolkit is in the module cache, which is read-only: the installer program
// builds from it without writing there. And an app with a web view carries the WebView2
// bootstrapper, which the installer runs when the runtime is missing.
func TestAnInstallerBuildsFromAReadOnlyToolkit(t *testing.T) {
	if testing.Short() {
		t.Skip("builds the installer program")
	}
	source := toolkit(t)
	copied := t.TempDir()
	for _, name := range []string{"go.mod", "go.sum"} {
		data, err := os.ReadFile(filepath.Join(source, name))
		if err != nil {
			t.Fatal(err)
		}
		os.WriteFile(filepath.Join(copied, name), data, 0o444)
	}
	if err := os.CopyFS(filepath.Join(copied, "internal", "winsetup"), os.DirFS(filepath.Join(source, "internal", "winsetup"))); err != nil {
		t.Fatal(err)
	}
	filepath.WalkDir(copied, func(path string, d os.DirEntry, err error) error {
		if d.IsDir() {
			defer os.Chmod(path, 0o555)
		} else {
			os.Chmod(path, 0o444)
		}
		return nil
	})
	t.Cleanup(func() {
		filepath.WalkDir(copied, func(path string, d os.DirEntry, err error) error { os.Chmod(path, 0o755); return nil })
	})
	dir := t.TempDir()
	app := filepath.Join(dir, "notes.exe")
	os.WriteFile(app, []byte("app"), 0o644)
	bootstrapper := filepath.Join(dir, "MicrosoftEdgeWebview2Setup.exe")
	os.WriteFile(bootstrapper, []byte("bootstrapper"), 0o644)
	output := filepath.Join(dir, "setup.exe")
	if err := Create(context.Background(), Options{Output: output, Config: config(), Primary: File{Name: "notes.exe", Path: app}, WebView2Bootstrapper: bootstrapper, Toolkit: copied}); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(output)
	rs, err := winres.LoadFromEXE(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	var c winsetup.Config
	json.Unmarshal(rs.Get(winres.RT_RCDATA, winres.Name(winsetup.ResourceConfig), 0), &c)
	payload := rs.Get(winres.RT_RCDATA, winres.Name(winsetup.ResourcePayload), 0)
	archive, _ := zip.NewReader(bytes.NewReader(payload), int64(len(payload)))
	found := false
	for _, f := range archive.File {
		found = found || f.Name == winsetup.WebView2Entry
	}
	if !c.WebView2 || !found {
		t.Fatalf("WebView2 %v, bootstrapper carried %v", c.WebView2, found)
	}
}

// A project on a toolkit from before the Go installer is told so, and packaging makes
// its installer with NSIS as it did.
func TestAnOlderToolkitHasNoGoInstaller(t *testing.T) {
	old := t.TempDir()
	os.WriteFile(filepath.Join(old, "go.mod"), []byte("module "+Module+"\n\ngo 1.24\n"), 0o644)
	project := t.TempDir()
	os.WriteFile(filepath.Join(project, "go.mod"), []byte("module example.com/app\n\ngo 1.24\n\nrequire "+Module+" v3.0.0\n\nreplace "+Module+" => "+old+"\n"), 0o644)
	_, err := ToolkitDirectory(context.Background(), project, append(os.Environ(), "GOWORK=off", "GOFLAGS=-mod=mod"))
	if !errors.Is(err, ErrNoGoInstaller) {
		t.Fatalf("got %v", err)
	}
}
