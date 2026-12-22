package collect

import (
	"fmt"
	"go/ast"
	"go/types"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/wailsapp/wails/v3/internal/flags"
	"github.com/wailsapp/wails/v3/internal/generator/config"
	"golang.org/x/tools/go/packages"
)

const fixturePath = "github.com/wailsapp/wails/v3/internal/generator/collect/testdata/fixture"

func snapshot(t *testing.T, name, got string) {
	t.Helper()
	path := filepath.Join("testdata", "snapshots", name)
	got = strings.ReplaceAll(got, "\r\n", "\n")
	if os.Getenv("UPDATE_GOLDEN") == "1" {
		require.NoError(t, os.WriteFile(path, []byte(got), 0o644))
		return
	}
	want, err := os.ReadFile(path)
	require.NoError(t, err, "missing snapshot (run with UPDATE_GOLDEN=1)")
	assert.Equal(t, strings.ReplaceAll(string(want), "\r\n", "\n"), got, "snapshot %s", name)
}

type syncScheduler struct{}

func (syncScheduler) Schedule(task func()) { task() }

type logger struct {
	config.Logger
	lines []string
}

func (l *logger) add(level, format string, a ...any) {
	msg := strings.ReplaceAll(fmt.Sprintf(format, a...), "\\", "/")
	// Strip the checkout-specific directory wherever it appears.
	if wd, err := os.Getwd(); err == nil {
		msg = strings.ReplaceAll(msg, strings.ReplaceAll(wd, "\\", "/")+"/", "")
	}
	l.lines = append(l.lines, level+": "+msg)
}
func (l *logger) Errorf(f string, a ...any)   { l.add("error", f, a...) }
func (l *logger) Warningf(f string, a ...any) { l.add("warning", f, a...) }

func loadFixture(t *testing.T, options *flags.GenerateBindingsOptions) (*Collector, *PackageInfo, *logger) {
	t.Helper()
	roots, err := packages.Load(&packages.Config{Mode: packages.LoadAllSyntax}, fixturePath)
	require.NoError(t, err)
	require.Len(t, roots, 1)
	require.Empty(t, roots[0].Errors)
	var all []*packages.Package
	packages.Visit(roots, nil, func(p *packages.Package) { all = append(all, p) })
	log := &logger{Logger: config.NullLogger}
	collector := NewCollector(all, nil, &config.SystemPaths{
		ContextPackage:     "context",
		TimePackage:        "time",
		ApplicationPackage: config.WailsAppPkgPath,
		InternalPackage:    config.WailsInternalPkgPath,
	}, options, syncScheduler{}, log)
	return collector, collector.Package(roots[0].Types), log
}

func typeName(t *testing.T, pkg *PackageInfo, name string) *types.TypeName {
	t.Helper()
	obj, ok := pkg.Types.Scope().Lookup(name).(*types.TypeName)
	require.True(t, ok, name)
	return obj
}

func str(typ types.Type) string {
	if typ == nil {
		return "<nil>"
	}
	return types.TypeString(typ, func(p *types.Package) string { return p.Name() })
}

func doc(group *ast.CommentGroup) string {
	if group == nil {
		return ""
	}
	var lines []string
	for _, c := range group.List {
		lines = append(lines, c.Text)
	}
	return " doc=" + fmt.Sprintf("%q", lines)
}

func dumpImports(b *strings.Builder, imports *ImportMap) {
	var lines []string
	for path, info := range imports.External {
		lines = append(lines, fmt.Sprintf("  import %s => %s$%d %s", path, info.Name, info.Index, info.RelPath))
	}
	slices.Sort(lines)
	for _, l := range lines {
		b.WriteString(l + "\n")
	}
}

func dumpModel(b *strings.Builder, m *ModelInfo) {
	fmt.Fprintf(b, "model %s alias=%v internal=%v type=%s typeparams=%v%s\n  predicates %+v\n",
		m.Name, m.Alias, m.Internal, str(m.Type), m.TypeParams, doc(m.Doc), m.Predicates)
	for i, decl := range m.Fields {
		for _, f := range decl {
			fmt.Fprintf(b, "  field[%d] %s json=%q type=%s optional=%v quoted=%v blank=%v%s\n",
				i, f.Name, f.JsonName, str(f.StructField.Type), f.Optional, f.Quoted, f.Blank, doc(f.Decl.Doc))
		}
	}
	for i, decl := range m.Values {
		for j, spec := range decl {
			for _, c := range spec {
				fmt.Fprintf(b, "  value[%d][%d] %s=%v decl%s spec%s\n", i, j, c.Name, c.Value, doc(c.Decl.Doc), doc(c.Spec.Doc))
			}
		}
	}
	dumpImports(b, m.Imports)
}

func dumpService(b *strings.Builder, s *ServiceInfo) {
	fmt.Fprintf(b, "service %s internal=%v hasInternalMethods=%v empty=%v injections=%q%s\n",
		s.Name, s.Internal, s.HasInternalMethods, s.IsEmpty(), s.Injections, doc(s.Doc))
	for _, m := range s.Methods {
		fmt.Fprintf(b, "  method %s id=%s fqn=%s internal=%v abstract=%v%s\n",
			m.Name, m.ID, strings.TrimPrefix(m.FQN, fixturePath), m.Internal, m.Abstract, doc(m.Doc))
		for _, p := range m.Params {
			fmt.Fprintf(b, "    param %q %s blank=%v variadic=%v\n", p.Name, str(p.Type), p.Blank, p.Variadic)
		}
		for _, r := range m.Results {
			fmt.Fprintf(b, "    result %s\n", str(r))
		}
	}
	dumpImports(b, s.Imports)
}

func TestCollectFixture(t *testing.T) {
	for _, config := range []struct {
		name    string
		options flags.GenerateBindingsOptions
	}{
		{"classes_js", flags.GenerateBindingsOptions{NoEvents: true}},
		{"interfaces_ts_names", flags.GenerateBindingsOptions{NoEvents: true, TS: true, UseInterfaces: true, UseNames: true}},
	} {
		t.Run(config.name, func(t *testing.T) {
			collector, pkg, log := loadFixture(t, &config.options)
			assert.Nil(t, collector.EventMap())
			assert.Nil(t, pkg.Stats())
			pkg.Collect()

			service := pkg.recordService(typeName(t, pkg, "Service")).Collect()
			for _, name := range []string{"Colour", "ID", "Alias", "Base", "Person", "Box", "Text", "Custom", "Secret", "Abstract"} {
				model, present := pkg.recordModel(typeName(t, pkg, name))
				if !present {
					model.Collect()
				}
			}
			index := pkg.Index(config.options.TS)

			var b strings.Builder
			fmt.Fprintf(&b, "package %s importsApp=%v%s\n", pkg.Name, pkg.IsOrImportsApp, doc(nil))
			for _, d := range pkg.Docs {
				b.WriteString(doc(d) + "\n")
			}
			var includes []string
			for name, path := range pkg.Includes {
				includes = append(includes, name+" <- "+filepath.Base(path))
			}
			slices.Sort(includes)
			fmt.Fprintf(&b, "includes %q\ninjections %q\n", includes, pkg.Injections)
			fmt.Fprintf(&b, "index empty=%v exportedServices=%v exportedModels=%v\n", index.IsEmpty(), index.HasExportedServices, index.HasExportedModels)
			stats := index.Package.Stats()
			fmt.Fprintf(&b, "stats %d %d %d %d %d\n", stats.NumPackages, stats.NumServices, stats.NumMethods, stats.NumEnums, stats.NumModels)
			dumpService(&b, service)
			for _, m := range index.Models {
				dumpModel(&b, m.Collect())
			}
			slices.Sort(log.lines)
			b.WriteString(strings.Join(log.lines, "\n") + "\n")
			snapshot(t, config.name+".txt", b.String())
		})
	}
}

func TestInfoAccessors(t *testing.T) {
	collector, pkg, _ := loadFixture(t, &flags.GenerateBindingsOptions{NoEvents: true})
	person := typeName(t, pkg, "Person")
	strct := person.Type().Underlying().(*types.Struct)
	red := pkg.Types.Scope().Lookup("Red").(*types.Const)
	greet := typeName(t, pkg, "Service").Type().(*types.Named)
	var method *types.Func
	for m := range greet.Methods() {
		if m.Name() == "Greet" {
			method = m
		}
	}
	require.NotNil(t, method)
	field := strct.Field(2)

	for _, test := range []struct {
		info Info
		obj  types.Object
		typ  types.Type
	}{
		{collector.Const(red), red, red.Type()},
		{collector.Type(person), person, person.Type()},
		{collector.Method(method), method, method.Type()},
		{collector.Field(field), field, field.Type()},
		{collector.Struct(strct), nil, strct},
	} {
		assert.Equal(t, test.obj, test.info.Object())
		assert.Equal(t, test.typ, test.info.Type())
		_ = test.info.Node()
	}
	assert.NotNil(t, collector.Const(red).Node())
	assert.NotNil(t, collector.Type(person).Node())
	assert.NotNil(t, collector.Method(method).Node())
	assert.NotNil(t, collector.Field(field).Node())
	assert.Nil(t, collector.Struct(strct).Node())

	group := newGroupInfo(&ast.GenDecl{})
	assert.Nil(t, group.Object())
	assert.Nil(t, group.Type())
	assert.NotNil(t, group.Node())

	var nilGroup *GroupInfo
	var nilConst *ConstInfo
	var nilService *ServiceInfo
	var nilPackage *PackageInfo
	assert.Nil(t, nilGroup.Collect())
	assert.Nil(t, nilConst.Collect())
	assert.Nil(t, nilService.Collect())
	assert.Nil(t, nilPackage.Collect())

	visited := 0
	collector.Iterate(func(*PackageInfo) bool { visited++; return false })
	assert.Equal(t, 1, visited)

	assert.Panics(t, func() { collector.fromCache("nonsense") })
	assert.Panics(t, func() {
		collector.fromCache(types.NewVar(0, pkg.Types, "v", types.Typ[types.Int]))
	})
}
