package render

import (
	"fmt"
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"math/big"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/wailsapp/wails/v3/internal/flags"
	"github.com/wailsapp/wails/v3/internal/generator/collect"
	"github.com/wailsapp/wails/v3/internal/generator/config"
	"golang.org/x/tools/go/packages"
)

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

const typeMatrix = `package p
type Str string
type Num int
type Cls struct{ A int }
type G[A any] struct{ A A }
type Slice []int
type M struct{}
func (M) MarshalJSON() ([]byte, error) { return nil, nil }
type AliasStr = Str
type AliasInt = int
type Cyc struct{ P *Cyc }
func F[T comparable](
	b bool, i int, u8 uint8, f float64, s string, c complex64, e error, a any,
	bs []byte, sl []int, ssl [][]*int, arr0 [0]int, arr [3]Str, ptr *int, pp **int,
	ms map[string]int, mi map[int]string, mb map[bool]int, mn map[Num]int, mstr map[Str]int,
	mptr map[*Str]int, mas map[AliasStr]*Cls,
	str Str, num Num, cls Cls, pcls *Cls, g G[int], gt G[T], named Slice, m M,
	as AliasStr, ai AliasInt, cyc Cyc, tp T, ch chan int, fn func(),
	st0 struct{}, st struct{ A int ` + "`json:\"a,omitempty\"`" + `; B *Str; C int ` + "`json:\",string\"`" + ` },
) {}
`

func matrixModule(t *testing.T, options flags.GenerateBindingsOptions) (*module, *types.Tuple) {
	t.Helper()
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "p.go", typeMatrix, 0)
	require.NoError(t, err)
	info := &types.Info{Defs: map[*ast.Ident]types.Object{}, Types: map[ast.Expr]types.TypeAndValue{}}
	pkg, err := (&types.Config{Importer: importer.Default()}).Check("p", fset, []*ast.File{file}, info)
	require.NoError(t, err)
	options.NoEvents = true
	collector := collect.NewCollector([]*packages.Package{{
		PkgPath: "p", Name: "p", Types: pkg, TypesInfo: info, Fset: fset, Syntax: []*ast.File{file},
	}}, nil, &config.SystemPaths{TimePackage: "time", ApplicationPackage: "app"}, &options, syncScheduler{}, config.NullLogger)
	m := &module{
		Renderer:                NewRenderer(collector, &options),
		GenerateBindingsOptions: &options,
		Imports:                 &collect.ImportMap{Self: "p", ImportModels: true},
	}
	return m, pkg.Scope().Lookup("F").Type().(*types.Signature).Params()
}

func TestTypeRenderingMatrix(t *testing.T) {
	for _, test := range []struct {
		name    string
		options flags.GenerateBindingsOptions
	}{
		{"classes", flags.GenerateBindingsOptions{TimeType: "string"}},
		{"interfaces", flags.GenerateBindingsOptions{TimeType: "string", UseInterfaces: true, TS: true}},
	} {
		t.Run(test.name, func(t *testing.T) {
			m, params := matrixModule(t, test.options)
			var b strings.Builder
			for v := range params.Variables() {
				typ := v.Type()
				quoted := &collect.StructField{Type: typ, Quoted: true}
				fmt.Fprintf(&b, "%s: type=%q quoted=%q", v.Name(), m.JSType(typ), m.JSFieldType(quoted))
				if _, isParam := typ.(*types.TypeParam); isParam {
					assert.Panics(t, func() { m.JSDefault(typ, false) })
				} else {
					fmt.Fprintf(&b, " default=%q qdefault=%q", m.JSDefault(typ, false), m.JSDefault(typ, true))
				}
				fmt.Fprintf(&b, " create=%v\n", m.NeedsCreate(typ))
			}
			snapshot(t, "types_"+test.name+".txt", b.String())
		})
	}
}

func TestTemplateHelpers(t *testing.T) {
	assert.Equal(t, "a/b.js", fixext("a/b.ts"))
	assert.Equal(t, "a/b.js", fixext("a/b.js"))
	assert.Equal(t, "n$2", jsimport(collect.ImportInfo{Name: "n", Index: 2}))
	assert.Equal(t, "$3", jsparam(3, &collect.ParamInfo{Name: "x", Blank: true}))
	assert.Equal(t, "$$1", typeparam(1, ""))
	assert.Equal(t, "$$1", typeparam(1, "_"))
	assert.Equal(t, "T", typeparam(1, "T"))
	assert.False(t, istpalias(types.Typ[types.Int]))

	for _, test := range []struct {
		in   any
		want string
	}{
		{true, "true"},
		{false, "false"},
		{"a\"<b>\n", `"a\"\u003Cb\u003E\u000A"`},
		{int64(-4), "-4"},
		{new(big.Int).Lsh(big.NewInt(1), 70), "1180591620717411303424"},
		{big.NewFloat(1.5), "1.5e+00"},
		{big.NewRat(1, 3), "1/3"},
		{nil, "(void(0))"},
		{1.5, "(void(0))"},
	} {
		assert.Equal(t, test.want, jsvalue(test.in), "%#v", test.in)
	}

	assert.False(t, hasdoc(nil))
	assert.False(t, hasdoc(&ast.CommentGroup{List: []*ast.Comment{{Text: "//"}}}))
	assert.True(t, hasdoc(&ast.CommentGroup{List: []*ast.Comment{{Text: "// x"}}}))
	assert.Equal(t, "a * / b c", jsdocline(" a */ b\n\n c "))
	assert.Panics(t, func() { jsdocline("") })
	assert.Equal(t, Newline+"  * a * /"+Newline+"  * ", jsdoc("a */\r\n\n", " "))

	for name, want := range map[string]bool{"a": true, "$a_1": true, "_": true, "": true, "1a": false, "a-b": false, "a b": false, "é": true} {
		assert.Equal(t, want, isjsdocid(name), "%q", name)
	}

	assert.False(t, isjsdocobj(&collect.ModelInfo{}))
	field := func(name string) [][]*collect.ModelFieldInfo {
		return [][]*collect.ModelFieldInfo{{{StructField: &collect.StructField{JsonName: name}}}}
	}
	assert.True(t, isjsdocobj(&collect.ModelInfo{Fields: field("ok")}))
	assert.False(t, isjsdocobj(&collect.ModelInfo{Fields: field("not ok")}))
}

func TestRendererNamesAndRuntime(t *testing.T) {
	js := NewRenderer(nil, &flags.GenerateBindingsOptions{ModelsFilename: "m", IndexFilename: "i"})
	ts := NewRenderer(nil, &flags.GenerateBindingsOptions{ModelsFilename: "m", IndexFilename: "i", TS: true})
	for _, test := range []struct {
		renderer *Renderer
		ext      string
	}{{js, ".js"}, {ts, ".ts"}} {
		r := test.renderer
		assert.Equal(t, "greetservice"+test.ext, r.ServiceFile("GreetService"))
		assert.Equal(t, "m"+test.ext, r.ModelsFile())
		assert.Equal(t, "i"+test.ext, r.IndexFile())
		assert.Equal(t, "eventcreate"+test.ext, r.EventCreateFile())
		assert.Equal(t, "eventdata.d.ts", r.EventDataFile())
		assert.Equal(t, "events/i"+test.ext, r.EventNamesFile())
	}
	m := &module{GenerateBindingsOptions: &flags.GenerateBindingsOptions{}}
	assert.Equal(t, "@wailsio/runtime", m.Runtime())
	m.UseBundledRuntime = true
	assert.Equal(t, "/wails/runtime.js", m.Runtime())
}

func TestEventIdentifierAndCollisions(t *testing.T) {
	for name, want := range map[string]string{
		"user:login": "UserLogin",
		"a--b__c":    "ABC",
		"":           "Event",
		"::":         "Event",
		"1st":        "Event1st",
		"ünit":       "Ünit",
		"undefined":  "Undefined",
	} {
		assert.Equal(t, want, eventIdentifier(name), "%q", name)
	}

	var b strings.Builder
	renderer := NewRenderer(nil, &flags.GenerateBindingsOptions{IndexFilename: "index", TS: true})
	require.NoError(t, renderer.EventNames(&b, &collect.EventMap{
		Imports: &collect.ImportMap{Self: "x"},
		Defs:    []*collect.EventInfo{{Name: "a:b"}, {Name: "a-b"}, {Name: "a b"}, {Name: "q\"\\"}},
	}))
	snapshot(t, "eventnames_collisions.txt", b.String())
}

func TestStructDefaultWithOptionalFields(t *testing.T) {
	const src = `package p
type Envelope struct {
	Inline struct {
		Optional int    ` + "`json:\"optional,omitempty\"`" + `
		Name     string ` + "`json:\"name\"`" + `
		Count    int    ` + "`json:\"count\"`" + `
	} ` + "`json:\"inline\"`" + `
}
func F(
	firstOpt struct{ A int ` + "`json:\"a,omitempty\"`" + `; B string ` + "`json:\"b\"`" + `; C int ` + "`json:\"c\"`" + ` },
	twoLeadingOpts struct{ A int ` + "`json:\"a,omitempty\"`" + `; B string ` + "`json:\"b,omitzero\"`" + `; C bool ` + "`json:\"c\"`" + ` },
	middleOpt struct{ A int ` + "`json:\"a\"`" + `; B string ` + "`json:\"b,omitempty\"`" + `; C bool ` + "`json:\"c\"`" + ` },
	allOpts struct{ A int ` + "`json:\"a,omitempty\"`" + `; B string ` + "`json:\"b,omitzero\"`" + ` },
) {}
`
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "p.go", src, 0)
	require.NoError(t, err)
	info := &types.Info{Defs: map[*ast.Ident]types.Object{}, Types: map[ast.Expr]types.TypeAndValue{}}
	pkg, err := (&types.Config{Importer: importer.Default()}).Check("p", fset, []*ast.File{file}, info)
	require.NoError(t, err)

	want := map[string]string{"firstOpt": `{"b": "", "c": 0}`, "twoLeadingOpts": `{"c": false}`, "middleOpt": `{"a": 0, "c": false}`, "allOpts": `{}`}
	for _, tsMode := range []bool{false, true} {
		opts := flags.GenerateBindingsOptions{ModelsFilename: "models", IndexFilename: "index", UseBundledRuntime: true, TimeType: "string", TS: tsMode, NoEvents: true}
		collector := collect.NewCollector([]*packages.Package{{PkgPath: "p", Name: "p", Types: pkg, TypesInfo: info, Fset: fset, Syntax: []*ast.File{file}}}, nil, &config.SystemPaths{TimePackage: "time", ApplicationPackage: "app"}, &opts, syncScheduler{}, config.NullLogger)
		renderer := NewRenderer(collector, &opts)
		m := &module{Renderer: renderer, GenerateBindingsOptions: &opts, Imports: &collect.ImportMap{Self: "p", ImportModels: true}}
		for v := range pkg.Scope().Lookup("F").Type().(*types.Signature).Params().Variables() {
			assert.Equal(t, want[v.Name()], m.JSDefault(v.Type(), false), v.Name())
		}
		model := collector.Model(pkg.Scope().Lookup("Envelope").(*types.TypeName)).Collect()
		var rendered strings.Builder
		require.NoError(t, renderer.Models(&rendered, &collect.ImportMap{Self: "p"}, []*collect.ModelInfo{model}))
		assert.Contains(t, rendered.String(), `this["inline"] = {"name": "", "count": 0};`)
		if node, err := exec.LookPath("node"); !tsMode && err == nil {
			script := strings.Replace(rendered.String(), `import { Create as $Create } from "/wails/runtime.js";`, "const $Create = {};", 1) + "\nconst env = new Envelope();\nif (JSON.stringify(env.inline) !== '{\"name\":\"\",\"count\":0}') throw new Error(JSON.stringify(env.inline));\n"
			mjs := filepath.Join(t.TempDir(), "models.mjs")
			require.NoError(t, os.WriteFile(mjs, []byte(script), 0o600))
			out, runErr := exec.Command(node, mjs).CombinedOutput()
			require.NoErrorf(t, runErr, "node execution failed:\n%s", out)
		}
	}
}
