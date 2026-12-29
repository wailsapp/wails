package winsetup

import (
	"reflect"
	"strings"
	"testing"
)

func notes() Config {
	return Config{ProjectName: "notes", ProductName: "Notes", CompanyName: "Acme", Version: "1.2.3", Executable: "notes.exe", Arch: "amd64", Scope: "machine", StartMenu: true, Desktop: true}
}

var testFolders = Folders{ProgramFiles: `C:\Program Files`, LocalAppData: `C:\Users\ann\AppData\Local`, AppData: `C:\ProgramData`, StartMenu: `C:\ProgramData\Microsoft\Windows\Start Menu\Programs`, Desktop: `C:\Users\Public\Desktop`}

// The folders are NSIS's: $PROGRAMFILES64\Company\Product for everyone, and
// $LOCALAPPDATA\Programs\Product for one user, or the folder the project names.
func TestItInstallsWhereNSISDid(t *testing.T) {
	c := notes()
	for _, test := range []struct {
		scope, folder, want string
	}{
		{"machine", "", `C:\Program Files\Acme\Notes`},
		{"machine", "Acme/Notes Pro", `C:\Program Files\Acme\Notes Pro`},
		{"user", "", `C:\Users\ann\AppData\Local\Programs\Notes`},
		{"user", `Tools\Notes`, `C:\Users\ann\AppData\Local\Programs\Tools\Notes`},
	} {
		c.Scope, c.InstallDirectory = test.scope, test.folder
		if got := c.DefaultDirectory(testFolders); got != test.want {
			t.Errorf("%s %q: %s", test.scope, test.folder, got)
		}
	}
}

// Apps and Features lists it under the key NSIS used, so either installer upgrades or
// removes what the other installed.
func TestTheUninstallKeyIsNSISs(t *testing.T) {
	c := notes()
	if got := c.UninstallKey(); got != `Software\Microsoft\Windows\CurrentVersion\Uninstall\AcmeNotes` {
		t.Fatal(got)
	}
	values := c.UninstallValues(`C:\Program Files\Acme\Notes`, 2048)
	named := map[string]Value{}
	for _, v := range values {
		if v.Root != "HKLM" || v.Key != c.UninstallKey() {
			t.Fatalf("%+v", v)
		}
		named[v.Name] = v
	}
	if named["UninstallString"].Text != `"C:\Program Files\Acme\Notes\uninstall.exe"` || named["QuietUninstallString"].Text != `"C:\Program Files\Acme\Notes\uninstall.exe" /S` {
		t.Fatalf("%+v", named)
	}
	if named["DisplayIcon"].Text != `C:\Program Files\Acme\Notes\notes.exe` || named["DisplayVersion"].Text != "1.2.3" || named["Publisher"].Text != "Acme" {
		t.Fatalf("%+v", named)
	}
	if size := named["EstimatedSize"]; !size.IsDWord || size.DWord != 2048 {
		t.Fatalf("%+v", size)
	}
	c.Scope = "user"
	for _, v := range c.UninstallValues(`x`, 1) {
		if v.Root != "HKCU" {
			t.Fatalf("a user install wrote %s", v.Root)
		}
	}
}

func TestShortcutsAreNamedForTheProduct(t *testing.T) {
	c := notes()
	got := c.Shortcuts(`C:\Program Files\Acme\Notes`, testFolders)
	want := []Shortcut{
		{Path: `C:\ProgramData\Microsoft\Windows\Start Menu\Programs\Notes.lnk`, Target: `C:\Program Files\Acme\Notes\notes.exe`, Directory: `C:\Program Files\Acme\Notes`},
		{Path: `C:\Users\Public\Desktop\Notes.lnk`, Target: `C:\Program Files\Acme\Notes\notes.exe`, Directory: `C:\Program Files\Acme\Notes`},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("%+v", got)
	}
	c.Desktop = false
	if got := c.Shortcuts(`d`, testFolders); len(got) != 1 || !strings.HasSuffix(got[0].Path, `Programs\Notes.lnk`) {
		t.Fatalf("%+v", got)
	}
	if len(c.AllShortcuts(testFolders)) != 2 {
		t.Fatal("an uninstall leaves a shortcut it may have made")
	}
}

// Associations are written as APP_ASSOCIATE writes them, keeping the extension's
// earlier ProgID to put back.
func TestAssociationsKeepWhatWasThere(t *testing.T) {
	c := notes()
	c.Associations = []Association{{Ext: "note", Name: "Notes.Note", Description: "A note", Icon: "note.ico"}}
	c.Protocols = []Protocol{{Scheme: "notes", Description: "Notes link"}}
	values := c.AssociationValues(`C:\N`, map[string]string{".note": "Old.Note"})
	find := func(key, name string) string {
		for _, v := range values {
			if v.Key == `Software\Classes\`+key && v.Name == name {
				return v.Text
			}
		}
		t.Fatalf("no %s %q", key, name)
		return ""
	}
	if find(".note", "Notes.Note_backup") != "Old.Note" || find(".note", "") != "Notes.Note" {
		t.Fatal("the extension")
	}
	if find(`Notes.Note\shell\open\command`, "") != `C:\N\notes.exe "%1"` || find(`Notes.Note\DefaultIcon`, "") != `C:\N\note.ico` {
		t.Fatal("the class")
	}
	if find("notes", "URL Protocol") != "" || find(`notes\shell\open\command`, "") != `C:\N\notes.exe "%1"` || find(`notes\DefaultIcon`, "") != `C:\N\notes.exe,0` {
		t.Fatal("the protocol")
	}
	removal := c.Removal()
	if removal.Root != "HKLM" || !reflect.DeepEqual(removal.Keys, []string{c.UninstallKey(), `Software\Classes\Notes.Note`, `Software\Classes\notes`}) {
		t.Fatalf("%+v", removal)
	}
	if !reflect.DeepEqual(removal.Restore, []Restore{{Key: `Software\Classes\.note`, Backup: "Notes.Note_backup"}}) {
		t.Fatalf("%+v", removal.Restore)
	}
}

// As wails.checkArchitecture: Windows 10 or later, on the architecture it carries,
// natively. An amd64 installer does not go on ARM64 Windows' emulation.
func TestItGoesOnlyOnTheWindowsItIsFor(t *testing.T) {
	c := notes()
	if ok, _, _ := c.Supports(10, MachineAMD64); !ok {
		t.Fatal("amd64 on amd64")
	}
	if ok, code, _ := c.Supports(6, MachineAMD64); ok || code != ExitOldWindows {
		t.Fatal("Windows 8")
	}
	if ok, code, message := c.Supports(10, MachineARM64); ok || code != ExitWrongSystem || !strings.Contains(message, "amd64") {
		t.Fatal("amd64 on ARM64")
	}
	c.Arch = "arm64"
	if ok, _, _ := c.Supports(10, MachineARM64); !ok {
		t.Fatal("arm64 on ARM64")
	}
}

// The switches are NSIS's: /S, and /D= last, taking the rest of the line with its
// spaces.
func TestTheSwitchesAreNSISs(t *testing.T) {
	for line, want := range map[string]Arguments{
		`setup.exe`:                    {},
		`"C:\Down loads\setup.exe" /S`: {Silent: true},
		`setup.exe /s /D=C:\Program Files\Acme\Notes Pro`: {Silent: true, Directory: `C:\Program Files\Acme\Notes Pro`},
		`"C:\Temp\Un_A.exe" /S /_?=C:\Program Files\Acme`: {Silent: true, From: `C:\Program Files\Acme`},
		`setup.exe /SOMETHING`:                            {},
	} {
		if got := ParseCommandLine(line); got != want {
			t.Errorf("%s: %+v", line, got)
		}
	}
}

func TestNothingInThePayloadLeavesTheFolder(t *testing.T) {
	for entry, want := range map[string]string{
		"notes.exe":        `C:\N\notes.exe`,
		"icons/note.ico":   `C:\N\icons\note.ico`,
		"../evil.exe":      "",
		"/abs.exe":         "",
		"C:/x.exe":         "",
		WebView2Entry:      "",
		".hidden/x":        "",
		"a/../../evil.dll": "",
	} {
		got, ok := PayloadTarget(`C:\N`, entry)
		if ok != (want != "") || got != want {
			t.Errorf("%s: %q %v", entry, got, ok)
		}
	}
}

func TestAConfigThatWouldMisplaceThingsIsRefused(t *testing.T) {
	for name, change := range map[string]func(*Config){
		"no product":         func(c *Config) { c.ProductName = "" },
		"x86":                func(c *Config) { c.Arch = "386" },
		"scope":              func(c *Config) { c.Scope = "all" },
		"uninstall.exe":      func(c *Config) { c.Executable = "Uninstall.exe" },
		"a path for the exe": func(c *Config) { c.Executable = `..\notes.exe` },
		"climbing out":       func(c *Config) { c.InstallDirectory = `Acme\..\..\Windows` },
		"a drive":            func(c *Config) { c.InstallDirectory = `C:\Windows` },
		"an extension path":  func(c *Config) { c.Associations = []Association{{Ext: `a\b`, Name: "x"}} },
	} {
		c := notes()
		change(&c)
		if c.Validate() == nil {
			t.Errorf("%s was accepted", name)
		}
	}
	if err := notes().Validate(); err != nil {
		t.Fatal(err)
	}
}
