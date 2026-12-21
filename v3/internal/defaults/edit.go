package defaults

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"slices"

	"gopkg.in/yaml.v3"
)

// Value reads one value by where it sits in the file, such as "signing", "darwin",
// "identity", and is nil when there is none. An empty value counts as none.
func (d GlobalDefaults) Value(path ...string) any {
	data, err := yaml.Marshal(&d)
	if err != nil {
		return nil
	}
	var value any
	if err := yaml.Unmarshal(data, &value); err != nil {
		return nil
	}
	for _, key := range path {
		level, ok := value.(map[string]any)
		if !ok {
			return nil
		}
		value = level[key]
	}
	if text, ok := value.(string); ok && text == "" {
		return nil
	}
	return value
}

// SetValue changes one value in the file and leaves the rest as it found it, comments
// and anything this version does not know included. A nil value removes it, with any
// section that leaves empty. A file that cannot be read is left alone and reported,
// because writing over it would lose what is in it.
func SetValue(value any, path ...string) error {
	if len(path) == 0 {
		return fmt.Errorf("defaults: no value named")
	}
	target, err := GetDefaultsPath()
	if err != nil {
		return err
	}
	var document yaml.Node
	data, err := os.ReadFile(target)
	switch {
	case os.IsNotExist(err):
	case err != nil:
		return err
	default:
		if err := yaml.Unmarshal(data, &document); err != nil {
			return fmt.Errorf("%s cannot be read, so it was left as it is: %w", target, err)
		}
	}
	if document.Kind == 0 {
		document = yaml.Node{Kind: yaml.DocumentNode, Content: []*yaml.Node{{Kind: yaml.MappingNode, Tag: "!!map"}}}
	}
	root := document.Content[0]
	if root.Kind != yaml.MappingNode {
		return fmt.Errorf("%s is not a set of sections, so it was left as it is", target)
	}
	if value == nil {
		removeNode(root, path)
	} else {
		var encoded yaml.Node
		if err := encoded.Encode(value); err != nil {
			return err
		}
		if err := setNode(root, path, &encoded); err != nil {
			return fmt.Errorf("%s: %w", target, err)
		}
	}
	var out bytes.Buffer
	encoder := yaml.NewEncoder(&out)
	encoder.SetIndent(2)
	if err := encoder.Encode(&document); err != nil {
		return err
	}
	if err := encoder.Close(); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return err
	}
	return writeAtomic(target, out.Bytes())
}

func nodeEntry(mapping *yaml.Node, key string) int {
	for i := 0; i+1 < len(mapping.Content); i += 2 {
		if mapping.Content[i].Value == key {
			return i
		}
	}
	return -1
}

func setNode(mapping *yaml.Node, path []string, value *yaml.Node) error {
	at := nodeEntry(mapping, path[0])
	if len(path) == 1 {
		if at >= 0 {
			old := mapping.Content[at+1]
			value.LineComment, value.HeadComment, value.FootComment = old.LineComment, old.HeadComment, old.FootComment
			mapping.Content[at+1] = value
			return nil
		}
		mapping.Content = append(mapping.Content, &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: path[0]}, value)
		return nil
	}
	if at < 0 {
		child := &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}
		mapping.Content = append(mapping.Content, &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: path[0]}, child)
		return setNode(child, path[1:], value)
	}
	child := mapping.Content[at+1]
	if child.Kind == yaml.ScalarNode && child.Tag == "!!null" {
		child.Kind, child.Tag, child.Value = yaml.MappingNode, "!!map", ""
	}
	if child.Kind != yaml.MappingNode {
		return fmt.Errorf("%s is not a section", path[0])
	}
	return setNode(child, path[1:], value)
}

func removeNode(mapping *yaml.Node, path []string) {
	at := nodeEntry(mapping, path[0])
	if at < 0 {
		return
	}
	if len(path) > 1 {
		child := mapping.Content[at+1]
		if child.Kind != yaml.MappingNode {
			return
		}
		removeNode(child, path[1:])
		if len(child.Content) > 0 {
			return
		}
	}
	mapping.Content = slices.Delete(mapping.Content, at, at+2)
}

// writeAtomic replaces a file in one step, so that a crash leaves the old one or the
// new one. A defaults file is often a link into someone's dotfiles, which stays a link.
func writeAtomic(path string, data []byte) error {
	if resolved, err := filepath.EvalSymlinks(path); err == nil {
		path = resolved
	}
	mode := os.FileMode(0o644)
	if info, err := os.Stat(path); err == nil {
		mode = info.Mode().Perm()
	}
	temporary, err := os.CreateTemp(filepath.Dir(path), ".defaults-*")
	if err != nil {
		// A folder that cannot take a new file may still hold a file that can be
		// written, as a folder of links or a locked-down config folder does; a
		// plain write is what was always done there.
		if _, statErr := os.Stat(path); statErr == nil {
			return os.WriteFile(path, data, mode)
		}
		return err
	}
	defer os.Remove(temporary.Name())
	if _, err := temporary.Write(data); err != nil {
		temporary.Close()
		return err
	}
	if err := temporary.Chmod(mode); err != nil {
		temporary.Close()
		return err
	}
	if err := temporary.Sync(); err != nil {
		temporary.Close()
		return err
	}
	if err := temporary.Close(); err != nil {
		return err
	}
	return os.Rename(temporary.Name(), path)
}
