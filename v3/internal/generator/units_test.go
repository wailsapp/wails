package generator

import (
	"go/ast"
	"go/format"
	"go/token"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/wailsapp/wails/v3/internal/flags"
	"github.com/wailsapp/wails/v3/internal/generator/collect"
	"github.com/wailsapp/wails/v3/internal/generator/render"
	"golang.org/x/tools/go/packages"
)

func readFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	require.NoError(t, err)
	return string(data)
}

type recordingLogger struct{ lines []string }

func (l *recordingLogger) add(level, format string, a ...any) {
	l.lines = append(l.lines, level+": "+format)
}
func (l *recordingLogger) Errorf(f string, a ...any)   { l.add("error", f, a...) }
func (l *recordingLogger) Warningf(f string, a ...any) { l.add("warning", f, a...) }
func (l *recordingLogger) Infof(f string, a ...any)    { l.add("info", f, a...) }
func (l *recordingLogger) Debugf(f string, a ...any)   { l.add("debug", f, a...) }
func (l *recordingLogger) Statusf(f string, a ...any)  { l.add("status", f, a...) }

func TestErrorReportMessages(t *testing.T) {
	tests := []struct {
		errors, warnings int
		want             string
	}{
		{0, 0, "no errors or warnings emitted"},
		{1, 0, "1 error emitted"},
		{2, 0, "2 errors emitted"},
		{0, 1, "1 warning emitted"},
		{0, 2, "2 warnings emitted"},
		{1, 1, "1 error and 1 warning emitted"},
		{2, 3, "2 errors and 3 warnings emitted"},
	}
	for _, test := range tests {
		report := NewErrorReport(nil)
		for i := range test.errors {
			report.Errorf("e%d", i)
		}
		for i := range test.warnings {
			report.Warningf("w%d", i)
		}
		assert.Equal(t, test.want, report.Error())
		assert.Equal(t, test.errors > 0, report.HasErrors())
		assert.Equal(t, test.warnings > 0, report.HasWarnings())
		assert.Len(t, report.Errors(), test.errors)
		assert.Len(t, report.Warnings(), test.warnings)
	}
}

func TestErrorReportForwardingAndDeduplication(t *testing.T) {
	logger := &recordingLogger{}
	report := NewErrorReport(logger)
	for range 2 {
		report.Errorf("e %d", 1)
		report.Warningf("w %d", 1)
		report.Infof("i")
		report.Debugf("d")
		report.Statusf("s")
	}
	assert.Equal(t, []string{
		"error: e %d", "warning: w %d", "info: i", "debug: d", "status: s",
		"info: i", "debug: d", "status: s",
	}, logger.lines)
	assert.Equal(t, []string{"e 1"}, report.Errors())
}

func TestValidateFileNames(t *testing.T) {
	type o = flags.GenerateBindingsOptions
	tests := []struct {
		options o
		want    string
	}{
		{o{ModelsFilename: "m", IndexFilename: "i"}, ""},
		{o{IndexFilename: "i"}, "models filename must not be empty"},
		{o{ModelsFilename: "m"}, "package index filename must not be empty"},
		{o{ModelsFilename: "m", NoIndex: true}, ""},
		{o{ModelsFilename: "M", IndexFilename: "i"}, "models filename must not contain uppercase characters"},
		{o{ModelsFilename: "m", IndexFilename: "I"}, "package index filename must not contain uppercase characters"},
		// The index filename is still validated when no index is generated.
		{o{ModelsFilename: "m", IndexFilename: "I", NoIndex: true}, "package index filename must not contain uppercase characters"},
		{o{ModelsFilename: "m", IndexFilename: "m"}, "models and package indexes cannot share the same filename"},
		{o{ModelsFilename: "m", IndexFilename: "m", NoIndex: true}, ""},
		{o{ModelsFilename: "m", IndexFilename: "i", Obfuscated: true, UseNames: true}, "obfuscated bindings cannot use name-based calls"},
	}
	for _, test := range tests {
		err := NewGenerator(&test.options, nil, nil).validateFileNames()
		if test.want == "" {
			assert.NoError(t, err, "%+v", test.options)
		} else {
			assert.EqualError(t, err, test.want, "%+v", test.options)
		}
	}
}

func TestValidateOptions(t *testing.T) {
	check := func(timeType string, interfaces bool) error {
		return NewGenerator(&flags.GenerateBindingsOptions{TimeType: timeType, UseInterfaces: interfaces}, nil, nil).validateOptions()
	}
	assert.NoError(t, check("string", true))
	assert.NoError(t, check("Date", false))
	assert.EqualError(t, check("Date", true), "time type 'Date' is not supported in interface mode")
	assert.EqualError(t, check("", false), "invalid time type:  (must be either 'string' or 'Date')")
}

func TestMainPackageDirDiscovery(t *testing.T) {
	a := &packages.Package{Name: "main", PkgPath: "x/a", GoFiles: []string{filepath.Join("a", "main.go")}}
	b := &packages.Package{Name: "main", PkgPath: "x/b", GoFiles: []string{filepath.Join("b", "main.go")}}
	lib := &packages.Package{Name: "lib", PkgPath: "x/lib", GoFiles: []string{filepath.Join("lib", "l.go")}}
	empty := &packages.Package{Name: "main", PkgPath: "x/empty"}
	anonymous := &packages.Package{Name: "anon", GoFiles: []string{filepath.Join("anon", "l.go")}}

	_, err := findUniqueMainPackageDir([]*packages.Package{lib, empty})
	assert.ErrorIs(t, err, errNoMainPackage)
	_, err = findUniqueMainPackageDir([]*packages.Package{a, b})
	assert.ErrorIs(t, err, errAmbiguousMainPackage)
	dir, err := findUniqueMainPackageDir([]*packages.Package{lib, a, a})
	assert.NoError(t, err)
	assert.Equal(t, "a", dir)

	assert.Equal(t, map[string]string{"a": "x/a", "lib": "x/lib"},
		buildDirToPkgPath([]*packages.Package{a, lib, empty, anonymous}))
}

func TestResolvePatterns(t *testing.T) {
	paths, err := ResolvePatterns(nil, "context", "time")
	require.NoError(t, err)
	slices.Sort(paths)
	assert.Equal(t, []string{"context", "time"}, paths)
}

func TestGenerateConstantsValueKinds(t *testing.T) {
	got, err := GenerateConstants([]byte("package x\nconst (\n\tA = \"s\"\n\tB = A\n\tC = 1 + 2\n)\nvar V = 1\n"))
	require.NoError(t, err)
	// Unsupported expressions render as an empty value (invalid JavaScript).
	assert.Equal(t, "export const A = \"s\";\nexport const B = A;\nexport const C = ;", got)

	_, err = GenerateConstants([]byte("not go"))
	assert.Error(t, err)

	assert.Equal(t, "", jsValue(&ast.BinaryExpr{Op: token.ADD}))
}

func TestGenerateConstantsImplicitValuePanics(t *testing.T) {
	// Current behaviour: iota-style continuation lines panic (constants.go:30).
	assert.Panics(t, func() {
		_, _ = GenerateConstants([]byte("package x\nconst (\n\tA = iota\n\tB\n)\n"))
	})
}

func registrations() []bindingIDRegistration {
	return []bindingIDRegistration{
		{PackagePath: "example.com/z/svc", PackageName: "svc", TypeName: "B", MethodName: "M", ID: "3"},
		{PackagePath: "example.com/a/svc", PackageName: "svc", TypeName: "A", MethodName: "N", ID: "2"},
		{PackagePath: "example.com/a/svc", PackageName: "svc", TypeName: "A", MethodName: "M", ID: "1"},
		{PackagePath: "example.com/app", PackageName: "application", TypeName: "C", MethodName: "M", ID: "4"},
		{PackagePath: "example.com/odd", PackageName: "9-9", TypeName: "D", MethodName: "M", ID: "5"},
		{PackagePath: "example.com/main", PackageName: "main", TypeName: "E", MethodName: "M", ID: "6"},
	}
}

func TestBindingIDMetadataSource(t *testing.T) {
	source, err := bindingIDMetadataSource("main", "example.com/main", registrations())
	require.NoError(t, err)
	snapshot(t, "binding_id_metadata.txt", string(source))

	_, err = bindingIDMetadataSource("main", "", nil)
	assert.EqualError(t, err, "no registrations to emit")
	_, err = bindingIDMetadataSource("", "", registrations())
	assert.EqualError(t, err, "empty package name for obfuscated bindings file")
	_, err = bindingIDMetadataSource("not-valid", "", registrations())
	assert.ErrorContains(t, err, "format.Source")

	assert.Equal(t, "abc1_", sanitizeAlias("1a-b.c1_"))
}

func TestDrainObfuscatedRegistrationsSortsAndClears(t *testing.T) {
	g := NewGenerator(&flags.GenerateBindingsOptions{}, nil, nil)
	g.obfuscatedRegistrations = registrations()
	var ids []string
	for _, r := range g.drainObfuscatedRegistrations() {
		ids = append(ids, r.ID)
	}
	assert.Equal(t, []string{"1", "2", "4", "6", "5", "3"}, ids)
	assert.Empty(t, g.drainObfuscatedRegistrations())

	g.recordObfuscatedRegistrations(nil)
	g.recordObfuscatedRegistrations(&collect.PackageIndex{})
	g.recordObfuscatedRegistrations(&collect.PackageIndex{
		Package:  &collect.PackageInfo{Path: "p", Name: "p"},
		Services: []*collect.ServiceInfo{{}},
	})
	assert.Empty(t, g.obfuscatedRegistrations)
}

func TestResolveTargetPackageName(t *testing.T) {
	write := func(dir, name, body string) {
		require.NoError(t, os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644))
	}
	dir := t.TempDir()

	_, err := resolveTargetPackageName(filepath.Join(dir, "missing"))
	assert.ErrorContains(t, err, "does not yet exist")

	write(dir, "file", "")
	_, err = resolveTargetPackageName(filepath.Join(dir, "file"))
	// Windows reports reading a file as a directory as "path not found".
	want := "read dir"
	if runtime.GOOS == "windows" {
		want = "does not yet exist"
	}
	assert.ErrorContains(t, err, want)

	write(dir, "_ignored.go", "package ignored")
	write(dir, ".hidden.go", "package hidden")
	write(dir, "x_test.go", "package x_test")
	write(dir, bindingIDMetadataFile, "package stale")
	_, err = resolveTargetPackageName(dir)
	assert.ErrorContains(t, err, "no Go source files found")

	write(dir, "a.go", "not go")
	_, err = resolveTargetPackageName(dir)
	assert.ErrorContains(t, err, "no parseable Go source files")

	write(dir, "b.go", "package chosen\n")
	name, err := resolveTargetPackageName(dir)
	require.NoError(t, err)
	assert.Equal(t, "chosen", name)
}

func TestGenerateBindingIDMetadataAggregate(t *testing.T) {
	run := func(configure func(*Generator)) *Generator {
		g := NewGenerator(&flags.GenerateBindingsOptions{}, nil, nil)
		g.obfuscatedRegistrations = registrations()
		configure(g)
		g.generateBindingIDMetadataAggregate()
		return g
	}

	// Default destination is the main package directory; self-imports are elided.
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "main.go"), []byte("package main\n"), 0o644))
	g := run(func(g *Generator) {
		g.mainPackageDir = dir
		g.dirToPkgPath = map[string]string{dir: "example.com/main"}
	})
	assert.False(t, g.logger.HasErrors())
	assert.Contains(t, readFile(t, filepath.Join(dir, bindingIDMetadataFile)), "((*E).M, 6)")

	// Without service methods the file registers nothing, and replaces the
	// IDs of an earlier run.
	g = run(func(g *Generator) { g.mainPackageDir, g.obfuscatedRegistrations = dir, nil })
	assert.False(t, g.logger.HasErrors())
	empty := readFile(t, filepath.Join(dir, bindingIDMetadataFile))
	assert.True(t, strings.HasSuffix(empty, "\n\npackage main\n"), empty)
	assert.True(t, strings.HasPrefix(empty, "//go:build wails_obfuscated\n"), empty)
	formatted, err := format.Source([]byte(empty))
	require.NoError(t, err)
	assert.Equal(t, string(formatted), empty)

	// There is nothing to write for a library, or for another destination.
	g = run(func(g *Generator) { g.mainPackageDirErr, g.obfuscatedRegistrations = errNoMainPackage, nil })
	assert.False(t, g.logger.HasErrors())
	unused := filepath.Join(t.TempDir(), "ids")
	g = run(func(g *Generator) { g.options.ObfuscatedOutput, g.obfuscatedRegistrations = unused, nil })
	assert.False(t, g.logger.HasErrors())
	assert.NoDirExists(t, unused)

	// A file that the build ignores does not name the package.
	mixed := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(mixed, "a_tool.go"), []byte("//go:build ignore\n\npackage tool\n"), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(mixed, "main.go"), []byte("package main\n"), 0o644))
	for _, ids := range [][]bindingIDRegistration{nil, registrations()} {
		g = run(func(g *Generator) { g.mainPackageDir, g.obfuscatedRegistrations = mixed, ids })
		assert.False(t, g.logger.HasErrors())
		assert.Contains(t, readFile(t, filepath.Join(mixed, bindingIDMetadataFile)), "\npackage main\n")
	}

	// A link into a directory that does not exist is replaced.
	linked := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(linked, "main.go"), []byte("package main\n"), 0o644))
	if os.Symlink(filepath.Join(linked, "missing", "ids.go"), filepath.Join(linked, bindingIDMetadataFile)) == nil {
		g = run(func(g *Generator) { g.mainPackageDir = linked })
		assert.Empty(t, g.logger.Errors())
		assert.Contains(t, readFile(t, filepath.Join(linked, bindingIDMetadataFile)), "RegisterBindingMethodID")
	}

	// So is a link to a file: that file does not change.
	target := filepath.Join(t.TempDir(), "other.go")
	require.NoError(t, os.WriteFile(target, []byte("package other\n"), 0o644))
	shared := t.TempDir()
	if os.Symlink(target, filepath.Join(shared, bindingIDMetadataFile)) == nil {
		g = run(func(g *Generator) { g.mainPackageDir, g.obfuscatedRegistrations = shared, nil })
		assert.Empty(t, g.logger.Errors())
		assert.Contains(t, readFile(t, filepath.Join(shared, bindingIDMetadataFile)), "\npackage main\n")
		assert.Equal(t, "package other\n", readFile(t, target))
	}
	entries, err := os.ReadDir(dir)
	require.NoError(t, err)
	assert.Len(t, entries, 2, "no temporary file stays")

	// An application without IDs also builds without the file. Without the IDs
	// that it has, or with old ones, it does not.
	if runtime.GOOS != "windows" && os.Geteuid() != 0 {
		locked := t.TempDir()
		require.NoError(t, os.Chmod(locked, 0o555))
		g = run(func(g *Generator) { g.mainPackageDir, g.obfuscatedRegistrations = locked, nil })
		assert.Empty(t, g.logger.Errors())
		assert.Len(t, g.logger.Warnings(), 1)
		g = run(func(g *Generator) { g.mainPackageDir = locked })
		assert.Len(t, g.logger.Errors(), 1)
		require.NoError(t, os.Chmod(locked, 0o755))
		require.NoError(t, os.WriteFile(filepath.Join(locked, bindingIDMetadataFile), []byte("package main\n"), 0o644))
		require.NoError(t, os.Chmod(locked, 0o555))
		g = run(func(g *Generator) { g.mainPackageDir, g.obfuscatedRegistrations = locked, nil })
		assert.Len(t, g.logger.Errors(), 1)
		require.NoError(t, os.Chmod(locked, 0o755))
	}

	g = run(func(g *Generator) { g.mainPackageDirErr = errNoMainPackage })
	assert.Equal(t, []string{"obfuscated bindings: " + errNoMainPackage.Error() + "; pass -obfuscated-output to set the destination directory explicitly"}, g.logger.Errors())

	// A missing destination whose base name is not a Go identifier fails.
	hyphen := filepath.Join(t.TempDir(), "my-ids")
	g = run(func(g *Generator) { g.options.ObfuscatedOutput = hyphen })
	assert.True(t, g.logger.HasErrors())
	assert.NoDirExists(t, hyphen)

	dry := filepath.Join(t.TempDir(), "ids")
	g = run(func(g *Generator) { g.options.ObfuscatedOutput, g.options.DryRun = dry, true })
	assert.False(t, g.logger.HasErrors())
	assert.NoDirExists(t, dry)

	// Destination is below a regular file.
	file := filepath.Join(t.TempDir(), "file")
	require.NoError(t, os.WriteFile(file, nil, 0o644))
	g = run(func(g *Generator) { g.options.ObfuscatedOutput = filepath.Join(file, "ids") })
	assert.True(t, g.logger.HasErrors())

	// Destination file path is occupied by a directory.
	blocked := t.TempDir()
	require.NoError(t, os.Mkdir(filepath.Join(blocked, bindingIDMetadataFile), 0o755))
	g = run(func(g *Generator) { g.options.ObfuscatedOutput = blocked })
	assert.True(t, g.logger.HasErrors())
}

func TestGenerateIncludesValidation(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "src.js")
	require.NoError(t, os.WriteFile(src, []byte("content"), 0o644))

	run := func(name, path string, index collect.PackageIndex) (*ErrorReport, *memoryOutput) {
		options := &flags.GenerateBindingsOptions{ModelsFilename: "models", IndexFilename: "index"}
		out := newMemoryOutput()
		g := NewGenerator(options, out, nil)
		g.renderer = render.NewRenderer(nil, options)
		index.Package = &collect.PackageInfo{Path: "p", Includes: map[string]string{name: path}}
		g.generateIncludes(&index)
		g.scheduler.Wait()
		return g.logger, out
	}

	report, out := run("extra.js", src, collect.PackageIndex{})
	assert.False(t, report.HasErrors())
	assert.Equal(t, map[string]string{"p/extra.js": "content"}, out.files)

	for _, test := range []struct {
		name, path, want string
		index            collect.PackageIndex
	}{
		{"models.js", src, "collides with models filename", collect.PackageIndex{HasExportedModels: true}},
		{"index.js", src, "collides with JS/TS index filename", collect.PackageIndex{HasExportedServices: true}},
		{"x.js", filepath.Join(dir, "missing"), "could not read included file", collect.PackageIndex{}},
		{"x.js", dir, "is a directory", collect.PackageIndex{}},
		{"svc.js", src, "collides with filename for service", collect.PackageIndex{
			Services: []*collect.ServiceInfo{{TypeInfo: &collect.TypeInfo{Name: "Svc"}}},
		}},
	} {
		report, out := run(test.name, test.path, test.index)
		assert.True(t, slices.ContainsFunc(report.Errors(), func(msg string) bool {
			return strings.Contains(msg, test.want)
		}), "%s: %v", test.want, report.Errors())
		assert.Empty(t, out.files)
	}
}

func TestReportDualRoles(t *testing.T) {
	info := func(name string) *collect.TypeInfo { return &collect.TypeInfo{Name: name} }
	g := NewGenerator(&flags.GenerateBindingsOptions{}, nil, nil)
	g.reportDualRoles(&collect.PackageIndex{
		Package:  &collect.PackageInfo{Path: "p"},
		Services: []*collect.ServiceInfo{{TypeInfo: info("A")}, {TypeInfo: info("C")}, {TypeInfo: info("D")}},
		Models:   []*collect.ModelInfo{{TypeInfo: info("B")}, {TypeInfo: info("C")}},
	})
	assert.Equal(t, []string{"package p: type C has been marked both as a service and as a model; shadowing between the two may take place when importing generated JS indexes"}, g.logger.Warnings())
}
