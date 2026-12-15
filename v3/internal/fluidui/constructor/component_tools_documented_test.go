package constructor

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// An agent learns the component tools from the views AGENTS.md and a person from the
// guide, so both name every one.
func TestEveryComponentToolIsDocumented(t *testing.T) {
	for _, path := range []string{
		filepath.Join("..", "..", "templates", "_views", "AGENTS.md"),
		filepath.Join("..", "..", "..", "..", "docs", "mpress", "content", "experimental", "constructor", "agents.md"),
	} {
		text, err := os.ReadFile(path)
		if errors.Is(err, os.ErrNotExist) {
			t.Logf("%s is not in this checkout", path)
			continue
		}
		if err != nil {
			t.Fatal(err)
		}
		for _, tool := range ComponentTools() {
			if !strings.Contains(string(text), "`"+tool.Name+"`") {
				t.Errorf("%s does not name %s", path, tool.Name)
			}
		}
	}
}
