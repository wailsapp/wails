package view

import (
	"os/exec"
	"strings"
	"testing"
)

// TestProductionLinksNoRecorder holds trace_production.go to its word for everything
// a view links.
func TestProductionLinksNoRecorder(t *testing.T) {
	if testing.Short() {
		t.Skip("runs the go tool")
	}
	output, err := exec.Command("go", "list", "-tags", "production", "-deps", ".").CombinedOutput()
	if err != nil {
		t.Fatalf("go list: %v\n%s", err, output)
	}
	if strings.Contains(string(output), "viewtrace") {
		t.Fatal("a production build links the recorder")
	}
}

// TestViewsLinkTheCompilerAndNotTheEditor keeps Constructor out of an application:
// a view needs the document, the catalogue and the compiler, which are viewdoc.
func TestViewsLinkTheCompilerAndNotTheEditor(t *testing.T) {
	if testing.Short() {
		t.Skip("runs the go tool")
	}
	output, err := exec.Command("go", "list", "-deps", ".").CombinedOutput()
	if err != nil {
		t.Fatalf("go list: %v\n%s", err, output)
	}
	for _, line := range strings.Fields(string(output)) {
		if strings.HasSuffix(line, "/fluidui/constructor") || strings.HasSuffix(line, "/fluidui/projecthost") || line == "go/format" {
			t.Errorf("a view links %s", line)
		}
	}
}
