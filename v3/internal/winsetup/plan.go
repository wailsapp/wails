// Package winsetup is a Windows installer written in Go: it does what the stock NSIS
// script (build/windows/nsis/project.nsi with wails_tools.nsh) does, without NSIS. The
// same program is the installer, carrying the application's files, and the uninstaller
// it leaves behind. internal/setupbuild makes it from any system.
//
// What it writes to a computer is kept the same as the NSIS installer's, so either can
// upgrade or remove what the other installed: the folder, the uninstall key and its
// values, the shortcuts' names, file and protocol associations, and the /S and /D=
// switches.
//
// The decisions are in this file, as plain functions of the configuration and the
// computer's folders, so they are tested on any system; the Windows side carries
// them out.
package winsetup

import (
	"fmt"
	"path"
	"strings"
)

// Resource names of what setupbuild puts into the program and Main reads back.
const (
	ResourceConfig  = "WAILSSETUPCONFIG"
	ResourcePayload = "WAILSSETUPPAYLOAD"
)

// UninstallerName is the uninstaller's name in the install folder, as NSIS names it.
const UninstallerName = "uninstall.exe"

// WebView2Entry is where the payload keeps the WebView2 bootstrapper, which is run
// rather than installed.
const WebView2Entry = ".webview2/MicrosoftEdgeWebview2Setup.exe"

// Config is what the installer knows about what it installs.
type Config struct {
	ProjectName string `json:"projectName"`
	ProductName string `json:"productName"`
	CompanyName string `json:"companyName"`
	// Version is the product version as NSIS showed it, such as 1.2.3.
	Version string `json:"version"`
	// Executable is the application's file name in the install folder.
	Executable string `json:"executable"`
	// Arch is amd64 or arm64: the only Windows the installer goes on.
	Arch string `json:"arch"`
	// Scope is machine (Program Files, for everyone) or user (the user's own).
	Scope string `json:"scope"`
	// InstallDirectory is a folder under the scope's place for programs, instead of
	// Company\Product (machine) or Product (user).
	InstallDirectory string `json:"installDirectory,omitempty"`
	StartMenu        bool   `json:"startMenu"`
	Desktop          bool   `json:"desktop"`
	// License is the name of the licence file in the payload, which is shown and has
	// to be accepted before anything is installed.
	License      string        `json:"license,omitempty"`
	Associations []Association `json:"associations,omitempty"`
	Protocols    []Protocol    `json:"protocols,omitempty"`
	// WebView2 runs the bootstrapper in the payload when the runtime is missing.
	WebView2 bool `json:"webview2,omitempty"`
	// Uninstaller says this program is the one left in the install folder.
	Uninstaller bool `json:"uninstaller,omitempty"`
}

// Association is a file type the application opens, as wails_tools.nsh writes it.
type Association struct {
	Ext         string `json:"ext"`
	Name        string `json:"name"`
	Description string `json:"description"`
	// Icon is the .ico file's name in the install folder.
	Icon string `json:"icon"`
}

// Protocol is a URL scheme the application opens.
type Protocol struct {
	Scheme      string `json:"scheme"`
	Description string `json:"description"`
}

// Validate refuses what would install somewhere it should not, or name the wrong
// registry key.
func (c Config) Validate() error {
	if c.ProductName == "" || c.Executable == "" {
		return fmt.Errorf("an installer needs a product name and an executable")
	}
	if c.Arch != "amd64" && c.Arch != "arm64" {
		return fmt.Errorf("an installer is for amd64 or arm64, not %q", c.Arch)
	}
	if c.Scope != "machine" && c.Scope != "user" {
		return fmt.Errorf("install scope must be machine or user, not %q", c.Scope)
	}
	if !plainName(c.Executable) || strings.EqualFold(c.Executable, UninstallerName) {
		return fmt.Errorf("invalid executable name %q", c.Executable)
	}
	if c.InstallDirectory != "" {
		for _, part := range splitFolders(c.InstallDirectory) {
			if part == "." || part == ".." || !plainName(part) {
				return fmt.Errorf("install directory must be a folder under the place for programs, got %q", c.InstallDirectory)
			}
		}
	}
	for _, a := range c.Associations {
		if !plainName(a.Ext) || !plainName(a.Name) || a.Icon != "" && !plainName(a.Icon) {
			return fmt.Errorf("invalid file association %+v", a)
		}
	}
	for _, p := range c.Protocols {
		if !plainName(p.Scheme) {
			return fmt.Errorf("invalid protocol %q", p.Scheme)
		}
	}
	return nil
}

func plainName(name string) bool {
	return name != "" && !strings.ContainsAny(name, `<>:"/\|?*`+"\x00\r\n") && !strings.HasSuffix(name, " ") && !strings.HasSuffix(name, ".")
}

func splitFolders(folder string) []string {
	return strings.FieldsFunc(folder, func(c rune) bool { return c == '\\' || c == '/' })
}

// Machine reports an install for everyone, which needs an administrator and writes
// to HKEY_LOCAL_MACHINE.
func (c Config) Machine() bool { return c.Scope != "user" }

// UninstallKey is the key under HKLM or HKCU that Apps and Features lists, the same
// one NSIS writes: Software\...\Uninstall\<Company><Product>.
func (c Config) UninstallKey() string {
	return `Software\Microsoft\Windows\CurrentVersion\Uninstall\` + c.CompanyName + c.ProductName
}

// Folders are the computer's places the installer writes to. In Windows they come
// from the known folders for the scope, as NSIS's SetShellVarContext chooses them.
type Folders struct {
	ProgramFiles string // 64-bit Program Files
	LocalAppData string
	AppData      string // roaming for a user; ProgramData for a machine, as NSIS has it
	StartMenu    string // the scope's Start menu Programs folder
	Desktop      string // the user's desktop, or the public one
}

// DefaultDirectory is where the installer puts the application unless told /D=.
func (c Config) DefaultDirectory(f Folders) string {
	if c.Machine() {
		folder := c.CompanyName + `\` + c.ProductName
		if c.InstallDirectory != "" {
			folder = c.InstallDirectory
		}
		return join(f.ProgramFiles, folder)
	}
	folder := c.ProductName
	if c.InstallDirectory != "" {
		folder = c.InstallDirectory
	}
	return join(f.LocalAppData, `Programs\`+folder)
}

// join puts Windows path parts together whatever separators they came with.
func join(parts ...string) string {
	var kept []string
	for i, part := range parts {
		part = strings.ReplaceAll(part, "/", `\`)
		if i > 0 {
			part = strings.Trim(part, `\`)
		} else {
			part = strings.TrimRight(part, `\`)
		}
		if part != "" {
			kept = append(kept, part)
		}
	}
	return strings.Join(kept, `\`)
}

// Shortcut is a .lnk to make, and remove on uninstalling.
type Shortcut struct {
	Path, Target, Directory string
}

// Shortcuts are named for the product, as NSIS names them.
func (c Config) Shortcuts(directory string, f Folders) []Shortcut {
	target := join(directory, c.Executable)
	var shortcuts []Shortcut
	if c.StartMenu {
		shortcuts = append(shortcuts, Shortcut{Path: join(f.StartMenu, c.ProductName+".lnk"), Target: target, Directory: directory})
	}
	if c.Desktop {
		shortcuts = append(shortcuts, Shortcut{Path: join(f.Desktop, c.ProductName+".lnk"), Target: target, Directory: directory})
	}
	return shortcuts
}

// AllShortcuts are the ones an uninstall removes, whichever were made.
func (c Config) AllShortcuts(f Folders) []string {
	return []string{join(f.StartMenu, c.ProductName+".lnk"), join(f.Desktop, c.ProductName+".lnk")}
}

// Value is one registry value to write. Root is HKLM or HKCU.
type Value struct {
	Root, Key, Name string
	Text            string
	DWord           uint32
	IsDWord         bool
}

func (c Config) root() string {
	if c.Machine() {
		return "HKLM"
	}
	return "HKCU"
}

// UninstallValues are what Apps and Features shows, as wails.writeUninstaller writes
// them. size is the install folder's size in KiB.
func (c Config) UninstallValues(directory string, size uint32) []Value {
	root, key := c.root(), c.UninstallKey()
	uninstaller := `"` + join(directory, UninstallerName) + `"`
	text := func(name, value string) Value { return Value{Root: root, Key: key, Name: name, Text: value} }
	return []Value{
		text("Publisher", c.CompanyName),
		text("DisplayName", c.ProductName),
		text("DisplayVersion", c.Version),
		text("DisplayIcon", join(directory, c.Executable)),
		text("UninstallString", uninstaller),
		text("QuietUninstallString", uninstaller+" /S"),
		text("InstallLocation", directory),
		{Root: root, Key: key, Name: "EstimatedSize", DWord: size, IsDWord: true},
	}
}

// AssociationValues are the file and protocol associations, under the scope's
// Software\Classes, as wails_tools.nsh's APP_ASSOCIATE and CUSTOM_PROTOCOL_ASSOCIATE
// write them. previous is each extension's ProgID before this install, which is kept
// beside it so an uninstall can put it back.
func (c Config) AssociationValues(directory string, previous map[string]string) []Value {
	root := c.root()
	exe := join(directory, c.Executable)
	open := exe + ` "%1"`
	var values []Value
	text := func(key, name, value string) {
		values = append(values, Value{Root: root, Key: `Software\Classes\` + key, Name: name, Text: value})
	}
	for _, a := range c.Associations {
		ext := "." + strings.TrimPrefix(a.Ext, ".")
		text(ext, a.Name+"_backup", previous[ext])
		text(ext, "", a.Name)
		text(a.Name, "", a.Description)
		icon := exe + ",0" // the application's own, without one of the association's
		if a.Icon != "" {
			icon = join(directory, a.Icon)
		}
		text(a.Name+`\DefaultIcon`, "", icon)
		text(a.Name+`\shell`, "", "open")
		text(a.Name+`\shell\open`, "", "Open with "+c.ProductName)
		text(a.Name+`\shell\open\command`, "", open)
	}
	for _, p := range c.Protocols {
		text(p.Scheme, "", p.Description)
		text(p.Scheme, "URL Protocol", "")
		text(p.Scheme+`\DefaultIcon`, "", exe+",0")
		text(p.Scheme+`\shell`, "", "")
		text(p.Scheme+`\shell\open`, "", "")
		text(p.Scheme+`\shell\open\command`, "", open)
	}
	return values
}

// Removal is what an uninstall takes out of the registry: keys to delete, and each
// extension's ProgID to put back from its backup value.
type Removal struct {
	Root    string
	Keys    []string
	Restore []Restore
}

// Restore puts an extension's previous ProgID back.
type Restore struct {
	Key, Backup string
}

// Removal lists what Uninstall deletes, as wails.deleteUninstaller,
// APP_UNASSOCIATE and CUSTOM_PROTOCOL_UNASSOCIATE do.
func (c Config) Removal() Removal {
	r := Removal{Root: c.root(), Keys: []string{c.UninstallKey()}}
	for _, a := range c.Associations {
		ext := "." + strings.TrimPrefix(a.Ext, ".")
		r.Restore = append(r.Restore, Restore{Key: `Software\Classes\` + ext, Backup: a.Name + "_backup"})
		r.Keys = append(r.Keys, `Software\Classes\`+a.Name)
	}
	for _, p := range c.Protocols {
		r.Keys = append(r.Keys, `Software\Classes\`+p.Scheme)
	}
	return r
}

// Image machines, as IsWow64Process2 reports the computer's own.
const (
	MachineAMD64 = 0x8664
	MachineARM64 = 0xAA64
)

// Exit codes the NSIS installer used for a computer it does not go on.
const (
	ExitOldWindows  = 64
	ExitWrongSystem = 65
)

// Supports reports whether the installer goes on a computer, by its Windows major
// version and its native machine: as wails.checkArchitecture, Windows 10 or later,
// and the one architecture the installer carries, not an emulated one.
func (c Config) Supports(major uint32, machine uint16) (ok bool, code int, message string) {
	if major < 10 {
		return false, ExitOldWindows, "This product is only supported on Windows 10 (Server 2016) and later."
	}
	if c.Arch == "amd64" && machine == MachineAMD64 || c.Arch == "arm64" && machine == MachineARM64 {
		return true, 0, ""
	}
	return false, ExitWrongSystem, "This product can't be installed on the current Windows architecture. Supports: " + c.Arch
}

// Arguments are the switches an NSIS installer takes, which scripts and package
// managers pass.
type Arguments struct {
	// Silent is /S: no windows, and the exit code says how it went.
	Silent bool
	// Directory is /D=, which takes the rest of the command line, spaces and all.
	Directory string
	// From is /_?=, which the uninstaller copied to a temporary folder is given: the
	// install folder it removes.
	From string
}

// ParseCommandLine reads the switches from the whole command line as Windows gives it,
// so that /D= keeps its spaces. The program's own path comes first and is skipped.
func ParseCommandLine(line string) Arguments {
	var a Arguments
	rest := skipProgram(line)
	for {
		rest = strings.TrimLeft(rest, " \t")
		if rest == "" {
			return a
		}
		upper := strings.ToUpper(rest)
		switch {
		case strings.HasPrefix(upper, "/D="):
			a.Directory = strings.TrimSpace(rest[3:])
			return a
		case strings.HasPrefix(upper, "/_?="):
			a.From = strings.TrimSpace(rest[4:])
			return a
		}
		word := rest
		if i := strings.IndexAny(rest, " \t"); i >= 0 {
			word, rest = rest[:i], rest[i:]
		} else {
			rest = ""
		}
		if strings.EqualFold(word, "/S") {
			a.Silent = true
		}
	}
}

func skipProgram(line string) string {
	line = strings.TrimLeft(line, " \t")
	if strings.HasPrefix(line, `"`) {
		if end := strings.Index(line[1:], `"`); end >= 0 {
			return line[end+2:]
		}
		return ""
	}
	if i := strings.IndexAny(line, " \t"); i >= 0 {
		return line[i:]
	}
	return ""
}

// PayloadTarget is where a payload entry goes in the install folder, and whether it
// is one: the WebView2 bootstrapper is run, not installed, and nothing may leave the
// folder.
func PayloadTarget(directory, entry string) (string, bool) {
	if entry == WebView2Entry || strings.HasPrefix(entry, ".") {
		return "", false
	}
	clean := path.Clean(strings.ReplaceAll(entry, `\`, "/"))
	if clean == "." || strings.HasPrefix(clean, "../") || clean == ".." || path.IsAbs(clean) || strings.Contains(clean, ":") {
		return "", false
	}
	return join(directory, clean), true
}
