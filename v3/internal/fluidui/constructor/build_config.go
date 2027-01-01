package constructor

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// A project's identity lives in wails.yaml, or in a project made before Wake in the
// info section of build/config.yml, which packaging reads. It is read and edited a line at a time, because the file is
// someone's: a YAML library would take its comments and layout with it. Only the
// shape of an info section is understood, one "key: value" to a line.

var infoEntry = regexp.MustCompile(`^(\s+)([A-Za-z][A-Za-z0-9_-]*):([ \t]*)(.*)$`)

// infoLine is where a value sits in its line.
type infoLine struct {
	index      int // of the line
	key, value string
	start, end int // of the value's text, including any quotes
}

// splitInfoValue separates a value from what follows it on its line. A value that
// continues on later lines reads as unsupported.
func splitInfoValue(text string) (value string, length int, supported bool) {
	switch {
	case strings.HasPrefix(text, `"`):
		for i := 1; i < len(text); i++ {
			switch text[i] {
			case '\\':
				i++
			case '"':
				unquoted, err := strconv.Unquote(text[:i+1])
				if err != nil {
					return text[1:i], i + 1, true
				}
				return unquoted, i + 1, true
			}
		}
		return "", 0, false
	case strings.HasPrefix(text, "'"):
		for i := 1; i < len(text); i++ {
			if text[i] != '\'' {
				continue
			}
			if i+1 < len(text) && text[i+1] == '\'' {
				i++
				continue
			}
			return strings.ReplaceAll(text[1:i], "''", "'"), i + 1, true
		}
		return "", 0, false
	case strings.HasPrefix(text, "|"), strings.HasPrefix(text, ">"):
		return "", 0, false
	}
	plain := strings.TrimRight(text, "\r")
	if comment := strings.Index(plain, " #"); comment >= 0 {
		plain = plain[:comment]
	} else if strings.HasPrefix(plain, "#") {
		plain = ""
	}
	plain = strings.TrimRight(plain, " \t")
	return plain, len(plain), true
}

// configSection finds a top-level section's entries. after is the line a new entry
// would follow, and indent what it would be indented by.
func configSection(lines []string, name string) (entries []infoLine, after int, indent string, found bool) {
	header := -1
	for i, line := range lines {
		if rest, ok := strings.CutPrefix(line, name+":"); ok {
			if rest = strings.TrimSpace(rest); rest == "" || strings.HasPrefix(rest, "#") {
				header = i
				break
			}
		}
	}
	if header < 0 {
		return nil, 0, "", false
	}
	after, indent = header, "  "
	for i := header + 1; i < len(lines); i++ {
		line := strings.TrimRight(lines[i], "\r")
		trimmed := strings.TrimLeft(line, " \t")
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		if trimmed == line {
			break // the next section
		}
		match := infoEntry.FindStringSubmatchIndex(lines[i])
		if match == nil {
			continue
		}
		space := lines[i][match[2]:match[3]]
		if len(entries) > 0 && space != indent {
			continue // nested beneath an entry
		}
		indent = space
		after = i
		start := match[8]
		value, length, supported := splitInfoValue(lines[i][start:])
		entry := infoLine{index: i, key: lines[i][match[4]:match[5]], value: value, start: start, end: start + length}
		if !supported {
			entry.start = -1
		}
		entries = append(entries, entry)
	}
	return entries, after, indent, true
}

// readBuildInfo returns the values of the info section.
func readBuildInfo(path string) (map[string]string, error) {
	if wakeConfig(path) {
		return readWakeInfo(path)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	entries, _, _, found := configSection(strings.Split(string(data), "\n"), "info")
	if !found {
		return nil, fmt.Errorf("%s has no info section", filepath.Base(path))
	}
	values := make(map[string]string, len(entries))
	for _, entry := range entries {
		values[entry.key] = entry.value
	}
	return values, nil
}

// writeBuildInfo changes one value, and every other byte of the file stays as it
// was. A key that is not there joins the end of the section.
func writeBuildInfo(path, key, value string) error {
	if wakeConfig(path) {
		return writeWakeInfo(path, key, value)
	}
	return writeConfigValue(path, "info", key, value)
}

// writeConfigValue is writeBuildInfo for any section, which the end of the file gains if
// it has no such section.
func writeConfigValue(path, section, key, value string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	lines := strings.Split(string(data), "\n")
	entries, after, indent, found := configSection(lines, section)
	if !found {
		if section == "info" {
			return fmt.Errorf("%s has no info section", filepath.Base(path))
		}
		text := strings.TrimRight(string(data), "\r\n") + "\n\n" + section + ":\n  " + key + ": " + strconv.Quote(value) + "\n"
		return replaceFile(path, []byte(text))
	}
	quoted := strconv.Quote(value)
	written := false
	for _, entry := range entries {
		if entry.key != key {
			continue
		}
		if entry.start < 0 {
			return fmt.Errorf("%s in %s runs over several lines, so it has to be edited there", key, filepath.Base(path))
		}
		line, space := lines[entry.index], ""
		if line[entry.start-1] == ':' {
			space = " "
		}
		lines[entry.index] = line[:entry.start] + space + quoted + line[entry.end:]
		written = true
	}
	if !written {
		ending := ""
		if strings.HasSuffix(lines[after], "\r") {
			ending = "\r"
		}
		added := indent + key + ": " + quoted + ending
		lines = append(lines[:after+1], append([]string{added}, lines[after+1:]...)...)
	}
	return replaceFile(path, []byte(strings.Join(lines, "\n")))
}

// replaceFile writes beside path and renames, so nothing reads half a file.
func replaceFile(path string, data []byte) error {
	mode := os.FileMode(0o644)
	if info, err := os.Stat(path); err == nil {
		mode = info.Mode().Perm()
	}
	temporary, err := os.CreateTemp(filepath.Dir(path), ".constructor-*")
	if err != nil {
		return err
	}
	defer os.Remove(temporary.Name())
	if _, err := temporary.Write(data); err != nil {
		temporary.Close()
		return err
	}
	if err := temporary.Close(); err != nil {
		return err
	}
	if err := os.Chmod(temporary.Name(), mode); err != nil {
		return err
	}
	return os.Rename(temporary.Name(), path)
}

// buildConfigPath is the open view's project configuration, or "" when it is not
// a view in a project that has one. A wails.yaml is the one that counts: Wake ignores
// build/config.yml.
func buildConfigPath(view string) string {
	if !viewdoc.IsViewFile(view) {
		return ""
	}
	project := filepath.Dir(filepath.Dir(view))
	if WakeProject(project) {
		return filepath.Join(project, wakeConfigName)
	}
	path := filepath.Join(project, "build", "config.yml")
	if _, err := os.Stat(path); errors.Is(err, os.ErrNotExist) {
		return ""
	}
	return path
}

// identityField is a value of the app's identity, where it lives in each kind of
// project: a view's project keeps it in build/config.yml, and a constructor.json
// in itself.
type identityField struct {
	id, label, undo, key string
	kind                 fluidui.Kind
	value                func(*viewdoc.AppIdentity) *string
}

var identityFields = []identityField{
	{"settings:productName", "Product name", "Set product name", "productName", fluidui.InputKind, func(i *viewdoc.AppIdentity) *string { return &i.ProductName }},
	{"settings:companyName", "Company", "Set company", "companyName", fluidui.InputKind, func(i *viewdoc.AppIdentity) *string { return &i.CompanyName }},
	{"settings:productIdentifier", "Application ID", "Set application ID", "productIdentifier", fluidui.InputKind, func(i *viewdoc.AppIdentity) *string { return &i.ProductIdentifier }},
	{"settings:version", "Version", "Set version", "version", fluidui.InputKind, func(i *viewdoc.AppIdentity) *string { return &i.Version }},
	{"settings:description", "Description", "Set description", "description", fluidui.TextareaKind, func(i *viewdoc.AppIdentity) *string { return &i.Description }},
}
