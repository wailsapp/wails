package automation

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// An agent learns these tools from the project's AGENTS.md and a person from the guide,
// so both name every one.
func TestEveryToolIsDocumented(t *testing.T) {
	names := []string{windowsTool, selectWindowTool, traceTool}
	for _, tool := range automationTools() {
		names = append(names, tool.name)
	}
	for _, path := range []string{
		filepath.Join("..", "..", "templates", "fluid-starter", "AGENTS.md"),
		filepath.Join("..", "..", "..", "..", "docs", "mpress", "content", "experimental", "fluidui", "agents.md"),
	} {
		text, err := os.ReadFile(path)
		if errors.Is(err, os.ErrNotExist) {
			t.Logf("%s is not in this checkout", path)
			continue
		}
		if err != nil {
			t.Fatal(err)
		}
		for _, name := range names {
			if !strings.Contains(string(text), "`"+name+"`") {
				t.Errorf("%s does not name %s", path, name)
			}
		}
	}
}
