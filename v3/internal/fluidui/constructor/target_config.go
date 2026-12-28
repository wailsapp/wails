package constructor

import (
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"

	"github.com/wailsapp/wails/v3/internal/deploytargets"
	"gopkg.in/yaml.v3"
)

// What a target's settings say is read with a YAML parser, because a value may be
// written in many ways, and changed a line at a time, because the file is someone's.
// Everything but the value in hand stays as it was, comments included.

// readTargetValues is wails.yaml as data. A file that does not parse is reported, and
// nothing is written to it.
func readTargetValues(path string) (map[string]any, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var document map[string]any
	if err := yaml.Unmarshal(data, &document); err != nil {
		return nil, fmt.Errorf("%s: %w", wakeConfigName, firstLineError(err))
	}
	return document, nil
}

func firstLineError(err error) error { return fmt.Errorf("%s", firstLine(err.Error())) }

// placeValue finds one value in a document. A key with nothing after it is not one.
func placeValue(document map[string]any, place deploytargets.Place) (any, bool) {
	level := document
	for _, name := range place.Block {
		next, ok := level[name].(map[string]any)
		if !ok {
			return nil, false
		}
		level = next
	}
	value, ok := level[place.Key]
	return value, ok && value != nil
}

// projectValue is what a project says for a field, from the first place that says.
func projectValue(document map[string]any, field deploytargets.Field) (string, bool) {
	for _, place := range field.Places {
		if value, set := placeValue(document, place); set {
			return deploytargets.TextOf(field.Kind, value), true
		}
	}
	return "", false
}

// yamlScalar writes one value of a field as it goes in the file. Quoted text stays
// text, and a whole number or a switch is written as what it is.
func yamlScalar(kind deploytargets.Kind, value string) string {
	switch kind {
	case deploytargets.Number, deploytargets.Switch:
		return value
	case deploytargets.Choice:
		if _, err := strconv.Atoi(value); err == nil {
			return value // a number offered by name, such as GTK 3
		}
	}
	return strconv.Quote(value)
}

// setTargetValue writes a field to wherever the project keeps it. An empty Pairs or a
// Text with nothing in it goes back to inheriting, which a form means by clearing it.
func setTargetValue(path string, field deploytargets.Field, text string) error {
	value, err := deploytargets.ValueOf(field.Kind, text)
	if err != nil {
		return err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	lines := strings.Split(string(data), "\n")
	for _, place := range field.Places {
		target := wakeField{place.Block, place.Key}
		switch typed := value.(type) {
		case []string:
			items := make([]string, len(typed))
			for i, item := range typed {
				items[i] = strconv.Quote(item)
			}
			lines, err = setYAMLFlow(lines, target, "["+strings.Join(items, ", ")+"]")
		case map[string]string:
			lines, err = setYAMLMapping(lines, target, typed)
		default:
			lines, err = setYAMLFlow(lines, target, yamlScalar(field.Kind, strings.TrimSpace(text)))
		}
		if err != nil {
			return err
		}
	}
	return replaceFile(path, []byte(strings.Join(lines, "\n")))
}

// entryEnd is the line after everything that belongs to an entry.
func entryEnd(lines []string, scope yamlScope, at int) int {
	end := at + 1
	for i := at + 1; i < scope.end; i++ {
		if skippedLine(lines[i]) {
			continue
		}
		trimmed := strings.TrimSpace(lines[i])
		if indentOf(lines[i]) > scope.indent || strings.HasPrefix(trimmed, "- ") && indentOf(lines[i]) == scope.indent {
			end = i + 1
			continue
		}
		break
	}
	return end
}

// dropBelow takes away what an entry has on the lines beneath it. A comment among them
// is someone's, and stays.
func dropBelow(lines []string, scope yamlScope, at int) []string {
	end := entryEnd(lines, scope, at)
	kept := slices.Clone(lines[:at+1])
	for _, line := range lines[at+1 : end] {
		if skippedLine(line) {
			kept = append(kept, line)
		}
	}
	return append(kept, lines[end:]...)
}

// setYAMLFlow is setYAMLValue for a value on one line, replacing one written over
// several, as a list may be.
func setYAMLFlow(lines []string, field wakeField, text string) ([]string, error) {
	if scope, found := findBlock(lines, field.block); found {
		if entry, found := findEntry(lines, scope, field.key); found {
			lines = dropBelow(lines, scope, entry)
			colon := strings.Index(lines[entry], ":")
			ending := ""
			if strings.HasSuffix(lines[entry], "\r") {
				ending = "\r"
			}
			comment := trailingComment(lines[entry])
			lines[entry] = strings.TrimRight(lines[entry][:colon+1], " \t") + " " + text + comment + ending
			return lines, nil
		}
	}
	return setYAMLValue(lines, field, text, true)
}

// trailingComment is what follows a value on its line, with the space before it.
func trailingComment(line string) string {
	content := strings.TrimRight(line, "\r")
	_, rest, found := strings.Cut(content, ":")
	if !found {
		return ""
	}
	rest = strings.TrimLeft(rest, " \t")
	if strings.HasPrefix(rest, "#") {
		return " " + rest
	}
	if _, length, supported := splitInfoValue(rest); supported {
		// A flow list is not one value to splitInfoValue, which reads up to a comment.
		tail := rest[min(length, len(rest)):]
		if strings.HasPrefix(strings.TrimLeft(tail, " \t"), "#") {
			return tail
		}
	}
	return ""
}

// findEntry is entryIn for an entry of any shape.
func findEntry(lines []string, scope yamlScope, key string) (int, bool) {
	for i := scope.first; i < scope.end; i++ {
		if skippedLine(lines[i]) {
			continue
		}
		match := yamlEntry.FindStringSubmatch(strings.TrimRight(lines[i], "\r"))
		if match != nil && len(match[1]) == scope.indent && match[2] == key {
			return i, true
		}
	}
	return 0, false
}

// setYAMLMapping writes a mapping as a block, a name to a line, in order.
func setYAMLMapping(lines []string, field wakeField, values map[string]string) ([]string, error) {
	var names []string
	for name := range values {
		names = append(names, name)
	}
	slices.Sort(names)
	ending := lineEnding(lines)
	lines, err := setYAMLFlow(lines, field, "{}")
	if err != nil {
		return nil, err
	}
	scope, found := findBlock(lines, field.block)
	if !found {
		return nil, fmt.Errorf("%s did not take %s", wakeConfigName, field.key)
	}
	at, found := findEntry(lines, scope, field.key)
	if !found {
		return nil, fmt.Errorf("%s did not take %s", wakeConfigName, field.key)
	}
	if len(values) == 0 {
		return lines, nil
	}
	comment := trailingComment(lines[at])
	colon := strings.Index(lines[at], ":")
	lines[at] = lines[at][:colon+1] + comment + ending
	added := make([]string, len(names))
	for i, name := range names {
		added[i] = strings.Repeat(" ", scope.indent+2) + name + ": " + strconv.Quote(values[name]) + ending
	}
	return slices.Insert(lines, at+1, added...), nil
}

// clearTargetValue takes a field out of the project, so that it inherits again, and
// any block that leaves with nothing in it. Comments stay.
func clearTargetValue(path string, field deploytargets.Field) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	lines := strings.Split(string(data), "\n")
	for _, place := range field.Places {
		lines = removeYAMLValue(lines, place.Block, place.Key)
	}
	document := strings.Join(lines, "\n")
	var parsed map[string]any
	if err := yaml.Unmarshal([]byte(document), &parsed); err != nil {
		return fmt.Errorf("%s would not read after taking out %s: %w", wakeConfigName, field.Label, firstLineError(err))
	}
	for _, place := range field.Places {
		if _, still := placeValue(parsed, place); still {
			return fmt.Errorf("%s in %s is written on one line, so it has to be taken out there", place.Key, wakeConfigName)
		}
	}
	return replaceFile(path, []byte(document))
}

func removeYAMLValue(lines []string, block []string, key string) []string {
	scope, found := findBlock(lines, block)
	if !found {
		return lines
	}
	at, found := findEntry(lines, scope, key)
	if !found {
		return lines
	}
	lines = dropBelow(lines, scope, at)
	lines = slices.Delete(lines, at, at+1)
	if len(block) == 0 {
		return lines
	}
	inner, found := findBlock(lines, block)
	if !found {
		return lines
	}
	for i := inner.first; i < inner.end; i++ {
		if !skippedLine(lines[i]) {
			return lines
		}
	}
	// Nothing is left in the block. Its comments stay where they are.
	return removeYAMLValue(lines, block[:len(block)-1], block[len(block)-1])
}
