package constructor

import (
	"bytes"
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui/skins"
)

const formatTemplates = "WAILS_FORMAT_TEMPLATES"

// A template's view, component and theme files are as Constructor writes them, so
// that the first save in a new project changes only what was edited.
func TestTemplateViewFilesAreAsConstructorSavesThem(t *testing.T) {
	previous := viewdoc.CurrentProjectComponents()
	t.Cleanup(func() { viewdoc.UseProjectComponents(previous) })
	root := filepath.Join("..", "..", "templates")
	checked := 0
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		var saved []byte
		switch name := entry.Name(); {
		case viewdoc.IsViewFile(path):
			saved, err = savedView(t, path)
		case strings.HasSuffix(name, viewdoc.ComponentExtension):
			saved, err = savedComponent(path, strings.TrimSuffix(name, viewdoc.ComponentExtension))
		case strings.HasSuffix(name, skins.ThemeExtension):
			saved, err = savedTheme(t, path)
		default:
			return nil
		}
		if err != nil {
			t.Errorf("%s: %v", path, err)
			return nil
		}
		checked++
		data, err := os.ReadFile(path)
		if err != nil || bytes.Equal(data, saved) {
			return err
		}
		if os.Getenv(formatTemplates) == "" {
			t.Errorf("%s is not as Constructor saves it. Run\n\t%s=1 go test ./internal/fluidui/constructor -run %s\nand commit what it rewrites.", path, formatTemplates, t.Name())
			return nil
		}
		if !sameJSON(data, saved) {
			t.Errorf("%s: Constructor's save changes what the file says, so it is left as it is", path)
			return nil
		}
		t.Logf("rewrote %s", path)
		return os.WriteFile(path, saved, 0o644)
	})
	if err != nil {
		t.Fatal(err)
	}
	if checked == 0 {
		t.Fatalf("no template files under %s", root)
	}
}

// savedView is a view as Save all writes it with nothing changed.
func savedView(t *testing.T, path string) ([]byte, error) {
	components, err := viewdoc.LoadProjectComponents(os.DirFS(filepath.Dir(path)), ".")
	if err != nil {
		return nil, err
	}
	viewdoc.UseProjectComponents(components)
	doc, err := Load(path)
	if err != nil {
		return nil, err
	}
	out := filepath.Join(t.TempDir(), filepath.Base(path))
	if err := doc.Save(out); err != nil {
		return nil, err
	}
	return os.ReadFile(out)
}

// savedComponent is a component as its editor writes it with nothing changed. The
// editor gives an ID to a node that has none, a slot as a rule, and that is left out:
// it would be a change to the file, not to its layout.
func savedComponent(path, name string) ([]byte, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	component, err := viewdoc.ParseProjectComponent(name, data)
	if err != nil {
		return nil, err
	}
	doc, err := newComponentDocument(component, nil)
	if err != nil {
		return nil, err
	}
	saved, err := doc.componentFile()
	if err != nil {
		return nil, err
	}
	var named viewdoc.ProjectComponent
	if err := json.Unmarshal(saved, &named); err != nil {
		return nil, err
	}
	for _, id := range givenIDs(component.Root, named.Root) {
		saved = regexp.MustCompile(`\n *"id": "`+regexp.QuoteMeta(id)+`",`).ReplaceAll(saved, nil)
	}
	return saved, nil
}

// givenIDs lists the IDs saved has for the nodes that have none in file.
func givenIDs(file, saved *viewdoc.Node) []string {
	var ids []string
	if file.ID == "" && saved.ID != "" {
		ids = append(ids, saved.ID)
	}
	for i, child := range file.Children {
		ids = append(ids, givenIDs(child, saved.Children[i])...)
	}
	return ids
}

// savedTheme is a theme after each section the Inspector writes to has had a token
// set to the value it has.
func savedTheme(t *testing.T, path string) ([]byte, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	out := filepath.Join(t.TempDir(), filepath.Base(path))
	if err := os.WriteFile(out, data, 0o644); err != nil {
		return nil, err
	}
	var file map[string]json.RawMessage
	if err := json.Unmarshal(data, &file); err != nil {
		return nil, err
	}
	for _, section := range []string{"tokens", "light", "dark"} {
		var tokens map[string]any
		if json.Unmarshal(file[section], &tokens) != nil {
			continue
		}
		for token, value := range tokens {
			if text, ok := value.(string); ok {
				if err := writeThemeToken(out, section, token, text); err != nil {
					return nil, err
				}
				break
			}
		}
	}
	return os.ReadFile(out)
}

// sameJSON reports whether two files say the same, whatever their layout.
func sameJSON(a, b []byte) bool {
	return canonicalJSON(a) != "" && canonicalJSON(a) == canonicalJSON(b)
}

func canonicalJSON(data []byte) string {
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	var value any
	if decoder.Decode(&value) != nil {
		return ""
	}
	out, _ := json.Marshal(value)
	return string(out)
}
