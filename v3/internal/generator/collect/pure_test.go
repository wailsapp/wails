package collect

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/wailsapp/wails/v3/internal/flags"
)

func TestDirectiveParsing(t *testing.T) {
	assert.True(t, IsDirective("//wails:internal", "internal"))
	assert.True(t, IsDirective("//wails:inject x", "inject"))
	assert.False(t, IsDirective("//wails:internalx", "internal"))
	assert.False(t, IsDirective("// wails:internal", "internal"))
	assert.Equal(t, "a b", ParseDirective("//wails:include   a b  ", "include"))
	// inject keeps all but the single separating space.
	assert.Equal(t, "  a  ", ParseDirective("//wails:inject   a  ", "inject"))
}

func TestParseCondition(t *testing.T) {
	all := Condition{JS: true, TS: true, Classes: true, Interfaces: true}
	tests := []struct {
		in, out string
		cond    Condition
		err     bool
	}{
		{"file", "file", all, false},
		{"**:file", "file", all, false},
		{"j*:a:b", "a:b", Condition{JS: true, Classes: true, Interfaces: true}, false},
		{"t*:x", "x", Condition{TS: true, Classes: true, Interfaces: true}, false},
		{"*c:x", "x", Condition{JS: true, TS: true, Classes: true}, false},
		{"*i:x", "x", Condition{JS: true, TS: true, Interfaces: true}, false},
		{"x*:y", "x*:y", all, true},
		{"*x:y", "*x:y", all, true},
		{"j:y", "j:y", all, true},
	}
	for _, test := range tests {
		out, cond, err := ParseCondition(test.in)
		assert.Equal(t, test.out, out, test.in)
		assert.Equal(t, test.cond, cond, test.in)
		assert.Equal(t, test.err, err != nil, test.in)
	}
}

func TestConditionSatisfied(t *testing.T) {
	for mask := range 16 {
		c := Condition{JS: mask&1 != 0, TS: mask&2 != 0, Classes: mask&4 != 0, Interfaces: mask&8 != 0}
		for _, ts := range []bool{false, true} {
			for _, interfaces := range []bool{false, true} {
				lang := c.JS
				if ts {
					lang = c.TS
				}
				style := c.Classes
				if interfaces {
					style = c.Interfaces
				}
				got := c.Satisfied(&flags.GenerateBindingsOptions{TS: ts, UseInterfaces: interfaces})
				assert.Equal(t, lang && style, got)
			}
		}
	}
}

// TestTypePredicates pins the predicate results over a matrix of type shapes.
func TestTypePredicates(t *testing.T) {
	const src = `package p
type Str string
type Num int
type G[A, B any] struct{ a A; b B }
type M struct{}
func (M) MarshalJSON() ([]byte, error) { return nil, nil }
type PT struct{}
func (*PT) MarshalText() ([]byte, error) { return nil, nil }
type Wrong struct{}
func (Wrong) MarshalJSON() {}
type I interface{ MarshalText() ([]byte, error) }
type AliasStr = Str
func F[T comparable, U interface{ ~string }](
	t T, u U, gt G[T, int], gi G[int, int], gu G[int, T],
	arr [2]T, ptr *T, sl []int, ch chan T, mp map[T]int, mv map[int]T, mi map[int]int,
	sig func(T), sigr func(int) T, st0 struct{}, st struct{ a T; b int }, st2 struct{ a int; b T },
	iface interface{ X(T) }, iface0 interface{},
	s Str, n Num, m M, pm *M, pt PT, ppt *PT, w Wrong, i I, as AliasStr, b bool, c complex64, f func(), gopen G[T, U],
) {}
`
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "p.go", src, 0)
	require.NoError(t, err)
	info := &types.Info{}
	pkg, err := (&types.Config{Importer: importer.Default()}).Check("p", fset, []*ast.File{file}, info)
	require.NoError(t, err)

	params := pkg.Scope().Lookup("F").Type().(*types.Signature).Params()
	var out string
	for v := range params.Variables() {
		typ := v.Type()
		out += v.Name() + " " + str(typ)
		for _, p := range []struct {
			name string
			ok   bool
		}{
			{"parametric", IsParametric(typ)},
			{"class", IsClass(typ)},
			{"any", IsAny(typ)},
			{"stringAlias", IsStringAlias(typ)},
			{"numberAlias", IsNumberAlias(typ)},
			{"typeParam", IsTypeParam(typ)},
			{"mapKey", IsMapKey(typ)},
		} {
			if p.ok {
				out += " " + p.name
			}
		}
		out += "\n"
	}
	snapshot(t, "predicates.txt", out)
}

func TestJSONv2Compat(t *testing.T) {
	jsonPkg, err := importer.ForCompiler(token.NewFileSet(), "source", nil).Import("encoding/json")
	require.NoError(t, err)
	raw := jsonPkg.Scope().Lookup("RawMessage").Type()
	_, isAlias := raw.(*types.Alias)
	assert.Equal(t, isAlias, IsJSONv2CompatAlias(raw))
	assert.False(t, IsJSONv2CompatAlias(types.Typ[types.Int]))

	local := types.NewAlias(types.NewTypeName(0, nil, "A", nil), types.Typ[types.Int])
	outer := types.NewAlias(types.NewTypeName(0, nil, "B", nil), local)
	assert.False(t, IsJSONv2CompatAlias(local))
	assert.Equal(t, types.Typ[types.Int], UnaliasJSONv2Compat(outer))
	assert.Equal(t, raw, UnaliasJSONv2Compat(raw))
}
