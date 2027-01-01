//go:build linux

package packagemanager

import (
	"errors"
	"fmt"
	"sort"
	"strings"
	"testing"
)

func managers() map[string]PackageManager {
	return map[string]PackageManager{
		"apt":    NewApt("debian"),
		"dnf":    newDnf("fedora", false),
		"emerge": NewEmerge("gentoo"),
		"eopkg":  &Eopkg{name: "eopkg", osid: "solus"},
		"pacman": NewPacman("arch"),
		"xbps":   NewXbps("void"),
		"zypper": NewZypper("opensuse"),
	}
}

func dumpPackages(b *strings.Builder, p PackageManager) {
	packages := p.Packages()
	names := make([]string, 0, len(packages))
	for name := range packages {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		for _, pkg := range packages[name] {
			fmt.Fprintf(b, "  %s: %s system=%t library=%t optional=%t check=%t | %s\n",
				name, pkg.Name, pkg.SystemPackage, pkg.Library, pkg.Optional, pkg.InstallCheck != nil, p.InstallCommand(pkg))
		}
	}
}

func TestPackageTablesGolden(t *testing.T) {
	newStubs(t)
	all := managers()
	all["nix"] = NewNixpkgs("ubuntu")
	all["nixos"] = NewNixpkgs("nixos")
	all["dnf-atomic"] = newDnf("fedora", true)
	keys := make([]string, 0, len(all))
	for k := range all {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var b strings.Builder
	for _, k := range keys {
		fmt.Fprintf(&b, "[%s] name=%s\n", k, all[k].Name())
		dumpPackages(&b, all[k])
	}
	golden(t, "packages", b.String())
}

// probe runs one query and renders the result, including any panic.
func probe(query func(*Package) (bool, error), name string) (line string) {
	pkg := &Package{Name: name, SystemPackage: true, Version: "stale"}
	defer func() {
		if r := recover(); r != nil {
			line = fmt.Sprintf("panic: %v", r)
		}
	}()
	ok, err := query(pkg)
	return fmt.Sprintf("%t version=%q err=%v", ok, pkg.Version, err)
}

type scenario struct {
	manager, tool, label, pkg string
	out                       string
	exit                      int
}

func TestParsingGolden(t *testing.T) {
	scenarios := []scenario{
		{"apt", "apt", "installed", "gcc", "gcc/stable,now 4:12.2.0-3 amd64 [installed]\n", 0},
		{"apt", "apt", "global and local", "gcc", "gcc/stable 1.0 all\n", 0},
		{"apt", "apt", "available only", "gcc", "gcc/stable 12.2 amd64\n", 0},
		{"apt", "apt", "prefix of another package", "gcc", "gcc-12/stable 12.2 amd64\n", 0},
		{"apt", "apt", "coloured name", "gcc", "\x1b[32mgcc\x1b[0m/stable 12.2 amd64\n", 0},
		{"apt", "apt", "empty", "gcc", "", 0},
		{"apt", "apt", "failure", "gcc", "", 100},
		{"dnf", "dnf", "listed", "gcc-c++", "Installed packages\ngcc-c++.x86_64 14.2.1-7.fc41 updates\nVersion      : 14.2.1\n", 0},
		{"dnf", "dnf", "no matching line", "gcc-c++", "Installed packages\n", 0},
		{"dnf", "dnf", "name only line", "gcc-c++", "gcc-c++\n", 0},
		{"dnf", "dnf", "failure", "gcc-c++", "", 1},
		{"dnf", "dnf", "Version line without colon", "gcc-c++", "Version 1\n", 0},
		{"emerge", "emerge", "installed", "sys-devel/gcc", "*  sys-devel/gcc\n      Latest version available: 13.2.0\n      Latest version installed: 13.1.0\n", 0},
		{"emerge", "emerge", "not installed", "sys-devel/gcc", "*  sys-devel/gcc\n      Latest version available: 13.2.0\n      Latest version installed: [ Not Installed ]\n", 0},
		{"emerge", "emerge", "no match", "sys-devel/gcc", "nothing\n", 0},
		{"emerge", "emerge", "failure", "sys-devel/gcc", "", 1},
		{"eopkg", "eopkg", "installed", "gcc", "Installed package:\nName: gcc, version: 13.2.0, release: 120\n", 0},
		{"eopkg", "eopkg", "repository", "gcc", "\x1b[1mPackage found in Solus repository\x1b[0m\nName: gcc, version: 13.2.0, release: 120\n", 0},
		{"eopkg", "eopkg", "failure", "gcc", "", 1},
		{"pacman", "pacman", "listed", "gcc", "gcc 13.2.1-3\n", 0},
		{"pacman", "pacman", "info", "gcc", "Repository      : core\nName            : gcc\nVersion         : 13.2.1-3\n", 0},
		{"pacman", "pacman", "longer package sharing prefix", "gcc", "gcc 13.2.1-3\ngcc-libs 9.9\n", 0},
		{"pacman", "pacman", "line without version", "gcc", "gcc\n", 0},
		{"pacman", "pacman", "failure", "gcc", "", 1},
		{"xbps", "xbps-query", "installed", "gcc", "pkgver: gcc-13.2.0_2\nstate: installed\n", 0},
		{"xbps", "xbps-query", "search hit", "gcc", "[-] gcc-13.2.0_2 GNU Compiler Collection\n", 0},
		{"xbps", "xbps-query", "search hit other case", "GCC", "[*] gcc-13.2.0_2 GNU\n", 0},
		{"xbps", "xbps-query", "only near matches", "gcc", "x\n[-] gcc-libs-13.2.0_2 x\n[-] nodash x\n", 0},
		{"xbps", "xbps-query", "failure silent", "gcc", "", 2},
		{"xbps", "xbps-query", "failure with output", "gcc", "partial\n", 2},
		{"zypper", "zypper", "installed", "gcc-c++", "Information for package gcc-c++:\nVersion        : 13-1.1\nInstalled      : Yes\n", 0},
		{"zypper", "zypper", "available", "gcc-c++", "Information for package gcc-c++:\nVersion        : 13-1.1\nInstalled      : No\n", 0},
		{"zypper", "zypper", "not found", "gcc-c++", "package 'gcc-c++' not found.\n", 0},
		{"zypper", "zypper", "failure", "gcc-c++", "", 104},
	}
	var b strings.Builder
	for _, sc := range scenarios {
		s := newStubs(t)
		s.add(sc.tool, map[string]reply{"*": {sc.out, sc.exit}})
		p := managers()[sc.manager]
		fmt.Fprintf(&b, "%s / %s\n", sc.manager, sc.label)
		fmt.Fprintf(&b, "  installed: %s\n", probe(p.PackageInstalled, sc.pkg))
		fmt.Fprintf(&b, "  available: %s\n", probe(p.PackageAvailable, sc.pkg))
		fmt.Fprintf(&b, "  argv: %s\n", strings.ReplaceAll(strings.TrimSpace(s.calls()), "\n", " ; "))
	}
	golden(t, "parsing", b.String())
}

// Without the tool on PATH, record which managers surface the exec error.
func TestMissingToolGolden(t *testing.T) {
	newStubs(t)
	all := managers()
	all["nix"] = NewNixpkgs("ubuntu")
	keys := make([]string, 0, len(all))
	for k := range all {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var b strings.Builder
	for _, k := range keys {
		fmt.Fprintf(&b, "%s installed: %s\n%s available: %s\n", k, probe(all[k].PackageInstalled, "x"), k, probe(all[k].PackageAvailable, "x"))
	}
	golden(t, "missing-tool", b.String())
}

func TestNonSystemPackagesGolden(t *testing.T) {
	newStubs(t)
	all := managers()
	all["nix"] = NewNixpkgs("ubuntu")
	keys := make([]string, 0, len(all))
	for k := range all {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var b strings.Builder
	for _, k := range keys {
		for _, c := range []struct {
			label string
			check func() bool
		}{{"no check", nil}, {"check true", func() bool { return true }}} {
			pkg := &Package{Name: "x", InstallCommand: "custom install", InstallCheck: c.check}
			installed, ierr := all[k].PackageInstalled(pkg)
			available, aerr := all[k].PackageAvailable(pkg)
			fmt.Fprintf(&b, "%s %s: installed=%t/%v available=%t/%v command=%q\n", k, c.label, installed, ierr, available, aerr, all[k].InstallCommand(pkg))
		}
	}
	golden(t, "non-system", b.String())
}

func TestNixpkgs(t *testing.T) {
	const attr = "nixpkgs.gcc"
	json := `{"nixpkgs.gcc":{"name":"gcc-13","pname":"gcc","version":"13.2.0"}}`
	var b strings.Builder
	for _, c := range []struct {
		label string
		out   string
		exit  int
	}{{"found", json, 0}, {"other attribute", `{"other":{"version":"1"}}`, 0}, {"empty", `{}`, 0}, {"bad json", `{`, 0}, {"failure", "", 1}} {
		s := newStubs(t)
		s.add("nix-env", map[string]reply{"*": {c.out, c.exit}})
		n := NewNixpkgs("ubuntu")
		fmt.Fprintf(&b, "%s\n  installed: %s\n  available: %s\n", c.label, probe(n.PackageInstalled, attr), probe(n.PackageAvailable, attr))
	}
	// NixOS falls back to searching the current system closure.
	for _, c := range []struct {
		label   string
		library bool
		out     string
		exit    int
	}{{"in closure", false, "gcc-13.2.0\n", 0}, {"library in closure", true, "gcc-13.2.0-dev\n", 0}, {"not in closure", false, "", 0}, {"pipeline fails", false, "", 1}} {
		s := newStubs(t)
		s.add("nix-env", map[string]reply{"--json -qA nixos.gcc": {`{}`, 0}, "--json -qaA nixos.gcc": {strings.ReplaceAll(json, "nixpkgs.", "nixos."), 0}})
		s.add("sh", map[string]reply{"*": {c.out, c.exit}})
		n := NewNixpkgs("nixos")
		available := probe(n.PackageAvailable, "nixos.gcc")
		pkg := &Package{Name: "nixos.gcc", SystemPackage: true, Library: c.library}
		installed, err := n.PackageInstalled(pkg)
		fmt.Fprintf(&b, "nixos %s\n  available: %s\n  installed: %t err=%v\n  argv:\n%s", c.label, available, installed, err, s.calls())
	}
	golden(t, "nixpkgs", b.String())
}

func TestEopkgName(t *testing.T) {
	s := newStubs(t)
	s.add("eopkg", map[string]reply{"--version": {"eopkg 3.12\n", 0}})
	if got := NewEopkg("solus").Name(); got != "eopkg 3.12" {
		t.Errorf("name = %q", got)
	}
	newStubs(t)
	if got := NewEopkg("solus").Name(); got != "eopkg" {
		t.Errorf("name without tool = %q", got)
	}
}

// getPackageVersion on Dnf is unused and indexes [1] after checking len > 0.
func TestDnfGetPackageVersion(t *testing.T) {
	d := newDnf("fedora", false)
	pkg := &Package{}
	d.getPackageVersion(pkg, "name 1.2")
	if pkg.Version != "1.2" {
		t.Errorf("version = %q", pkg.Version)
	}
	defer func() {
		if recover() == nil {
			t.Error("expected a panic for single-field input")
		}
	}()
	d.getPackageVersion(pkg, "name")
}

func TestFindPriority(t *testing.T) {
	newStubs(t)
	if p := Find("x"); p != nil {
		t.Fatalf("Find with empty PATH = %v", p)
	}
	if p := newPackageManager("nope", "x"); p != nil {
		t.Fatalf("unknown manager = %v", p)
	}
	// Each step adds a higher-priority tool, which must then win.
	s := newStubs(t)
	for _, c := range []struct{ tool, name string }{
		{"xbps-install", "xbps"}, {"nix-env", "nixpkgs"}, {"zypper", "zypper"}, {"emerge", "emerge"},
		{"pacman", "pacman"}, {"dnf", "dnf"}, {"apt", "apt"}, {"eopkg", "eopkg"},
	} {
		s.add(c.tool, nil)
		p := Find("x")
		if p == nil || p.Name() != c.name {
			t.Errorf("after adding %s: Find = %v", c.tool, p)
		}
	}
}

func TestAppVersion(t *testing.T) {
	s := newStubs(t)
	s.add("gcc", map[string]reply{"-dumpfullversion": {" 13.2.1\n", 0}})
	s.add("pkg-config", map[string]reply{"--version": {"1.8.1\n", 0}})
	s.add("npm", map[string]reply{"--version": {"10.2.0\n", 0}})
	for name, want := range map[string]string{"gcc": "13.2.1", "pkg-config": "1.8.1", "npm": "10.2.0", "docker": ""} {
		if got := AppVersion(name); got != want {
			t.Errorf("AppVersion(%s) = %q, want %q", name, got, want)
		}
	}
	s = newStubs(t)
	s.add("gcc", map[string]reply{"-dumpversion": {"12\n", 0}})
	if got := AppVersion("gcc"); got != "12" {
		t.Errorf("fallback = %q", got)
	}
	newStubs(t)
	if got := AppVersion("gcc"); got != "" {
		t.Errorf("missing gcc = %q", got)
	}
}

type fake struct {
	packages              Packagemap
	availableErr, instErr error
}

func (f fake) Name() string         { return "fake" }
func (f fake) Packages() Packagemap { return f.packages }
func (f fake) PackageAvailable(p *Package) (bool, error) {
	return !strings.HasPrefix(p.Name, "absent"), f.availableErr
}
func (f fake) PackageInstalled(p *Package) (bool, error) {
	return strings.Contains(p.Name, "installed"), f.instErr
}
func (f fake) InstallCommand(p *Package) string { return "get " + p.Name }

func TestDependenciesGolden(t *testing.T) {
	s := newStubs(t)
	s.add("npm", map[string]reply{"--version": {"10.0.0\n", 0}})
	deps, err := Dependencies(fake{packages: Packagemap{
		"b-missing": {{Name: "missing", SystemPackage: true, Version: "1", Optional: true}},
		"a-second":  {{Name: "absent", SystemPackage: true}, {Name: "installed-alt", SystemPackage: true, Version: "2"}},
		"c-none":    {{Name: "absent", SystemPackage: true}, {Name: "absent2", SystemPackage: true}},
		"npm":       {{Name: "installed-npm", Version: "ignored"}},
		"d-empty":   {},
	}})
	if err != nil {
		t.Fatal(err)
	}
	var b strings.Builder
	for _, d := range deps {
		fmt.Fprintf(&b, "%+v\n", *d)
	}
	golden(t, "dependencies", b.String())

	boom := errors.New("boom")
	one := Packagemap{"x": {{Name: "installed", SystemPackage: true}}}
	for _, f := range []fake{{packages: one, availableErr: boom}, {packages: one, instErr: boom}} {
		if got, err := Dependencies(f); got != nil || err != boom {
			t.Errorf("Dependencies = %v, %v", got, err)
		}
	}
}
