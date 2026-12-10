package generator

import (
	"os"
	"strings"
	"testing"
	"updater/generator/idlreader"
	"updater/generator/types"
)

func generateFixture(t testing.TB, source []byte) []*types.GeneratedFile {
	t.Helper()
	idl, err := idlreader.Parse(source)
	if err != nil {
		t.Fatal(err)
	}
	if err := idl.Process(); err != nil {
		t.Fatal(err)
	}
	files, err := idl.Generate()
	if err != nil {
		t.Fatal(err)
	}
	// The fixtures cover declarations; com.go and abi_*.go are the shared
	// runtime preamble.
	var declarations []*types.GeneratedFile
	for _, f := range files {
		if f.FileName != "com.go" && !strings.HasPrefix(f.FileName, "abi_") {
			declarations = append(declarations, f)
		}
	}
	return declarations
}

// updatingFixtures is set by UPDATE_FIXTURES=1: checkGeneratedFiles then
// rewrites testfiles/ from the generator's output instead of comparing.
var updatingFixtures = os.Getenv("UPDATE_FIXTURES") == "1"

func checkGeneratedFiles(t testing.TB, got, want []*types.GeneratedFile) {
	t.Helper()
	if updatingFixtures {
		for _, f := range got {
			if err := os.WriteFile("testfiles/"+f.FileName+".txt", f.Content.Bytes(), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		return
	}
	if len(got) != len(want) {
		t.Fatalf("generated %d files, want %d", len(got), len(want))
	}
	type output struct{ name, packageName, content string }
	remaining := make(map[output]int, len(want))
	for _, file := range want {
		remaining[output{file.FileName, file.Package, file.Content.String()}]++
	}
	for _, file := range got {
		key := output{file.FileName, file.Package, file.Content.String()}
		if remaining[key] == 0 {
			t.Fatalf("unexpected generated file %s (package %s):\n%s", file.FileName, file.Package, key.content)
		}
		remaining[key]--
	}
}
