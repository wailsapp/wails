package commands

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestRefuseGTK3(t *testing.T) {
	directory := t.TempDir()
	native := filepath.Join(directory, "native.yml")
	web := filepath.Join(directory, "web.yml")
	if err := os.WriteFile(native, []byte("native: true\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(web, []byte("version: 3\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		name, tags, extra, config string
		refused                   bool
	}{
		{name: "the tag on a native project", tags: "gtk3", config: native, refused: true},
		{name: "among other tags", tags: "mcp,gtk3", config: native, refused: true},
		{name: "from the environment", extra: "gtk3", config: native, refused: true},
		{name: "no tag", tags: "mcp", config: native},
		{name: "a tag that only starts the same", tags: "gtk34", config: native},
		{name: "a web project keeps GTK 3", tags: "gtk3", config: web},
		{name: "no config", tags: "gtk3", config: filepath.Join(directory, "missing.yml")},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Setenv("EXTRA_TAGS", test.extra)
			if err := refuseGTK3(test.tags, test.config); errors.Is(err, errGPUNeedsGTK4) != test.refused {
				t.Fatalf("refuseGTK3 = %v, want refused %v", err, test.refused)
			}
		})
	}
}
