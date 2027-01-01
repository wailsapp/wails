//go:build unix

package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func golden(t *testing.T, name string, got []byte) {
	t.Helper()
	path := filepath.Join("testdata", name)
	if os.Getenv("UPDATE_GOLDEN") == "1" {
		require.NoError(t, os.WriteFile(path, got, 0o644))
		return
	}
	want, err := os.ReadFile(path)
	require.NoError(t, err)
	assert.Equal(t, strings.ReplaceAll(string(want), "\r\n", "\n"), string(got))
}

func write(t *testing.T, dir, name, body string, mode os.FileMode) string {
	t.Helper()
	path := filepath.Join(dir, name)
	require.NoError(t, os.WriteFile(path, []byte(body), mode))
	return path
}

// fakeTool writes a shell script standing in for clang or pkg-config.
func fakeTool(t *testing.T, dir, name, script string) string {
	return write(t, dir, name, "#!/bin/sh\n"+script+"\n", 0o755)
}

const cannedAST = `{"kind":"TranslationUnitDecl","inner":[
 {"kind":"TypedefDecl","name":"gsize","type":{"qualType":"unsigned long"}},
 {"kind":"EnumDecl","name":"Mode"},
 {"kind":"FunctionDecl","name":"b_set","type":{"qualType":"void (Mode, enum Mode, short, _Bool, signed char, long long, unsigned short, unsigned int)"},"inner":[
  {"kind":"ParmVarDecl","type":{"qualType":"Mode"}},
  {"kind":"ParmVarDecl","type":{"qualType":"enum Mode"}},
  {"kind":"ParmVarDecl","type":{"qualType":"short"}},
  {"kind":"ParmVarDecl","type":{"qualType":"_Bool"}},
  {"kind":"ParmVarDecl","type":{"qualType":"signed char"}},
  {"kind":"ParmVarDecl","type":{"qualType":"long long"}},
  {"kind":"ParmVarDecl","type":{"qualType":"unsigned short"}},
  {"kind":"ParmVarDecl","type":{"qualType":"unsigned int"}}]},
 {"kind":"FunctionDecl","name":"a_name","type":{"qualType":"const char *(gsize)"},"inner":[
  {"kind":"ParmVarDecl","type":{"qualType":"gsize"}}]},
 {"kind":"FunctionDecl","name":"v","variadic":true,"type":{"qualType":"void (int, ...)"}}
]}`

func TestRunWithFakeToolchain(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "ast.json", cannedAST, 0o644)
	clang := fakeTool(t, dir, "clang", `cat >"`+dir+`/header.c"; echo "$@" >"`+dir+`/args"; cat "`+dir+`/ast.json"`)
	fakeTool(t, dir, "pkg-config", `echo "-I/fake -DX"`)
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))

	manifest := write(t, dir, "m.json", `{"package":"native","build":"linux","headers":["x.h"],"pkg_config":["x"],
	 "functions":[{"name":"b_set","library":"libB","optional":true},
	 {"name":"a_name","library":"libA","go_name":"aName","string_result":true}]}`, 0o644)
	output := filepath.Join(dir, "out.go")

	require.NoError(t, run(manifest, output, clang, false))
	data, err := os.ReadFile(output)
	require.NoError(t, err)
	golden(t, "bindings.go.golden", data)

	header, err := os.ReadFile(filepath.Join(dir, "header.c"))
	require.NoError(t, err)
	golden(t, "header.c.golden", header)
	args, err := os.ReadFile(filepath.Join(dir, "args"))
	require.NoError(t, err)
	assert.Equal(t, "-I/fake -DX -x c -fsyntax-only -Xclang -ast-dump=json -\n", string(args))

	assert.NoError(t, run(manifest, output, clang, true))
	require.NoError(t, os.WriteFile(output, []byte("stale"), 0o644))
	assert.ErrorContains(t, run(manifest, output, clang, true), "is stale; regenerate bindings")
	assert.Error(t, run(manifest, filepath.Join(dir, "missing.go"), clang, true))
}

func TestRunErrors(t *testing.T) {
	dir := t.TempDir()
	out := filepath.Join(dir, "out.go")
	manifest := func(body string) string { return write(t, dir, "m.json", body, 0o644) }
	ok := fakeTool(t, dir, "ok", `echo '{}'`)

	assert.EqualError(t, run("", out, ok, false), "-manifest and -out are required")
	assert.EqualError(t, run("x", "", ok, false), "-manifest and -out are required")
	assert.Error(t, run(filepath.Join(dir, "none"), out, ok, false))
	assert.ErrorContains(t, run(manifest(`{"unknown":1}`), out, ok, false), "unknown field")

	valid := manifest(`{"package":"p","functions":[{"name":"f","library":"l"}]}`)
	assert.EqualError(t, run(valid, out, ok, false), "f: declaration missing from headers")
	assert.Error(t, run(valid, out, filepath.Join(dir, "no-clang"), false))
	assert.ErrorContains(t, run(valid, out, fakeTool(t, dir, "fail", "echo boom >&2; exit 3"), false), "boom")
	assert.Error(t, run(valid, out, fakeTool(t, dir, "junk", "echo junk"), false))

	fakeTool(t, dir, "pkg-config", "exit 1")
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	assert.ErrorContains(t, run(manifest(`{"pkg_config":["x"]}`), out, ok, false), "pkg-config:")
}

func TestGenerateErrors(t *testing.T) {
	param := func(typ string) node { return node{Kind: "ParmVarDecl", Type: ctype{QualType: typ}} }
	fn := func(prototype string, params ...node) node {
		return node{Type: ctype{QualType: prototype}, Inner: params}
	}
	d := declarations{aliases: map[string]string{"loop": "loop2", "loop2": "loop"}, functions: map[string]node{
		"ok":       fn("void (void)"),
		"variadic": {Variadic: true},
		"param":    fn("void (struct S)", param("struct S")),
		"proto":    fn("nonsense"),
		"ret":      fn("struct S (void)"),
		"str":      fn("void (int)", param("int")),
	}}
	for _, test := range []struct {
		functions []function
		want      string
	}{
		{[]function{{Name: "ok"}, {Name: "ok"}}, "duplicate binding ok"},
		{[]function{{Name: "variadic"}}, "variadic functions require"},
		{[]function{{Name: "param"}}, "param parameter 0: unsupported C type"},
		{[]function{{Name: "proto"}}, "unrecognised prototype"},
		{[]function{{Name: "ret"}}, "ret return: unsupported C type"},
		{[]function{{Name: "str", Strings: []int{1}}}, "invalid string parameter 1"},
		{[]function{{Name: "str", Strings: []int{-1}}}, "invalid string parameter -1"},
		{[]function{{Name: "str", Strings: []int{0}}}, "string conversion requires char *"},
	} {
		_, err := generate(manifest{Package: "p", Functions: test.functions}, d)
		assert.ErrorContains(t, err, test.want)
	}
	assert.Contains(t, []string{"loop", "loop2"}, d.resolve("loop"))
	// An invalid package name is only caught by gofmt.
	_, err := generate(manifest{Package: "1"}, d)
	assert.Error(t, err)
}

func TestWriteGenerated(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "f.go")
	assert.ErrorContains(t, writeGenerated(path, []byte("not go"), false), "format")
	require.NoError(t, writeGenerated(path, []byte("package  p"), false))
	assert.NoError(t, writeGenerated(path, []byte("package p"), true))
	assert.ErrorContains(t, writeGenerated(path, []byte("package q"), true), "is stale")
	assert.Error(t, writeGenerated(filepath.Join(dir, "none"), []byte("package p"), true))
}

func TestPortCgo(t *testing.T) {
	cc, err := exec.Command("go", "env", "CC").Output()
	require.NoError(t, err)
	if _, err := exec.LookPath(strings.Fields(string(cc))[0]); err != nil {
		t.Skip("cgo extraction needs a C compiler")
	}
	wd, err := os.Getwd()
	require.NoError(t, err)
	dir := t.TempDir()
	// cgo records source paths, so run from the fixture directory.
	t.Setenv("TMPDIR", dir)
	fakeTool(t, dir, "pkg-config", "echo -DFAKE")
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Chdir(dir)

	write(t, dir, "native.go", `package native

/*
typedef struct handle handle;
typedef struct opaque opaque;
typedef void (*cb)(int);
#define FLAG 7
extern int counter;
#define ATOM (counter)
#define NAME "n"
static void helper(void) {}
extern void goCallback(int);
int native_open(int flags, handle *h, opaque *o);
void native_close(handle *h);
*/
import "C"

var fp = C.cb(C.goCallback)

func init() {}

func use(h *C.handle, o *C.opaque) C.int {
	C.helper()
	C.native_close(h)
	_ = C.ATOM
	_ = C.NAME
	return C.native_open(0, h, o) + C.FLAG
}

//export goCallback
func goCallback(data C.int) {}
`, 0o644)
	port := write(t, dir, "port.json", `{"build":"linux && purego","pkg_config":["x"],
	 "sources":{"native.go":"native_purego.go"},"bindings":"bindings.go",
	 "shims":["ATOM","helper"],"integer_handles":["handle"],
	 "integer_callback_data":["goCallback"],"guards":{"use":"requireNative"}}`, 0o644)

	require.NoError(t, portCgo(port, false))
	assert.NoError(t, portCgo(port, true))
	bindings, err := os.ReadFile("bindings.go")
	require.NoError(t, err)
	source, err := os.ReadFile("native_purego.go")
	require.NoError(t, err)
	t.Chdir(wd)
	golden(t, "port_bindings.go.golden", bindings)
	golden(t, "port_source.go.golden", source)
	t.Chdir(dir)

	require.NoError(t, os.WriteFile("bindings.go", []byte("stale"), 0o644))
	assert.ErrorContains(t, portCgo(port, true), "stale")

	// A macro without a shim is rejected.
	noShim := write(t, dir, "noshim.json", `{"pkg_config":["x"],"sources":{"native.go":"o.go"},"bindings":"b.go"}`, 0o644)
	assert.ErrorContains(t, portCgo(noShim, false), "requires an explicit Go shim")

	assert.Error(t, portCgo(filepath.Join(dir, "none"), false))
	assert.ErrorContains(t, portCgo(write(t, dir, "bad.json", `{"x":1}`, 0o644), false), "unknown field")
	missing := write(t, dir, "missing.json", `{"pkg_config":["x"],"sources":{"absent.go":"o.go"}}`, 0o644)
	assert.ErrorContains(t, portCgo(missing, false), "extract C ABI")
	fakeTool(t, dir, "pkg-config", "exit 1")
	assert.ErrorContains(t, portCgo(port, false), "pkg-config:")
}
