package viewgen

import (
	"cmp"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// FileSource is a whole Go file of the project. Name is what was asked for, and
// Line where it is. Problem says what is wrong with a file that does not parse, or
// that was written without the project catching up with it.
type FileSource struct {
	MemberLocation
	Source  string `json:"source"`
	Hash    string `json:"hash"`
	Problem string `json:"problem,omitempty"`
}

var generatedLine = regexp.MustCompile(`(?m)^// Code generated .* DO NOT EDIT\.$`)

// ReadFile returns a whole Go file, whatever state it is in. target is a file, by
// name in the views directory or by path from the project, or <model> or
// <model>.<Name> for the file that declares it.
func ReadFile(dir, target string) (FileSource, error) {
	path, line, err := resolveFile(dir, target)
	if err != nil {
		return FileSource{}, err
	}
	f, err := loadSource(path)
	if err != nil {
		return FileSource{}, err
	}
	result := FileSource{MemberLocation{target, filepath.ToSlash(f.path), line}, string(f.text), f.hash(), ""}
	if err := f.parse(); err != nil {
		// The problem names the file as the result does.
		result.Problem = strings.ReplaceAll(firstError(err).Error(), f.path, result.File)
	}
	return result, nil
}

// WriteFile replaces a whole Go file with source. hash is what ReadFile returned:
// anything else means the file changed, and nothing is written. Text that parses
// is formatted, gets its imports and is synced. Text that does not is someone part
// way through a fix, so it is written as it stands and Problem says what is wrong.
func WriteFile(dir, target, source, hash string) (FileSource, error) {
	path, _, err := resolveFile(dir, target)
	if err != nil {
		return FileSource{}, err
	}
	f, err := loadSource(path)
	if err != nil {
		return FileSource{}, err
	}
	if hash != f.hash() {
		return FileSource{}, fmt.Errorf("%s %w", f.path, errChanged)
	}
	if filepath.Base(path) == GeneratedFile || generatedLine.Match(f.text) {
		return FileSource{}, fmt.Errorf("%s is generated, so it cannot be edited here; nothing was written", f.path)
	}
	f.text = []byte(strings.TrimRight(strings.ReplaceAll(source, "\r\n", "\n"), " \t\n") + "\n")
	problem := ""
	if err := f.parse(); err != nil {
		if err := f.store(); err != nil {
			return FileSource{}, err
		}
		return ReadFile(dir, target)
	}
	f.tidy = true // the text came from a field, which does not keep tabs
	f.noteTypedImports()
	f.fixImports()
	if err := f.commit(func(*sourceFile) error { return nil }); err != nil {
		return FileSource{}, err
	}
	if _, err := Sync(dir); err != nil {
		problem = fmt.Sprintf("%s was written, but sync failed: %s", f.path, err)
	}
	result, err := ReadFile(dir, target)
	result.Problem = cmp.Or(result.Problem, problem)
	return result, err
}

func resolveFile(dir, target string) (string, int, error) {
	path, line := target, 1
	if strings.HasSuffix(target, ".go") {
		if !filepath.IsAbs(path) {
			base := dir
			if filepath.Base(path) != path || !isFile(filepath.Join(dir, path)) {
				base = filepath.Dir(dir)
			}
			path = filepath.Join(base, path)
		}
	} else {
		var err error
		if path, line, err = declaringFile(dir, target); err != nil {
			return "", 0, err
		}
	}
	return path, line, insideProject(dir, path)
}

// insideProject follows symbolic links, as a write would, so one pointing out of
// the project does not lead there.
func insideProject(dir, path string) error {
	absolute, err := filepath.Abs(dir)
	if err != nil {
		return err
	}
	root, err := filepath.EvalSymlinks(filepath.Dir(absolute))
	if err != nil {
		return err
	}
	target, err := filepath.Abs(path)
	if err != nil {
		return err
	}
	resolved, err := filepath.EvalSymlinks(target)
	if err != nil {
		return err
	}
	rel, err := filepath.Rel(root, resolved)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return fmt.Errorf("%s is outside the project, so it cannot be used here", path)
	}
	return nil
}

// declaringFile finds a model or member by reading the text, because a file with a
// syntax error is the one most worth opening, and gives nothing else to go on. The
// file named after the model is looked at first.
func declaringFile(dir, target string) (string, int, error) {
	model, member, _ := strings.Cut(target, ".")
	if model == "" {
		return "", 0, fmt.Errorf("%q must be a .go file, <model> or <model>.<Name>", target)
	}
	model, member = upperFirst(model), upperFirst(member)
	if err := requireView(dir, model); err != nil {
		return "", 0, err
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return "", 0, err
	}
	var files []string
	for _, entry := range entries {
		name := entry.Name()
		if !entry.IsDir() && strings.HasSuffix(name, ".go") && !strings.HasSuffix(name, "_test.go") && name != GeneratedFile {
			files = append(files, filepath.Join(dir, name))
		}
	}
	own := filepath.Join(dir, lowerFirst(model)+".go")
	if at := slices.Index(files, own); at > 0 {
		files[0], files[at] = files[at], files[0]
	}
	typed := regexp.MustCompile(`(?m)^type\s+` + regexp.QuoteMeta(model) + `\b`)
	method := regexp.MustCompile(`(?m)^func\s*\(\s*(?:\w+\s+)?\*?` + regexp.QuoteMeta(model) + `\s*\)\s*` + regexp.QuoteMeta(member) + `\s*\(`)
	field := regexp.MustCompile(`(?m)^[ \t]+(` + regexp.QuoteMeta(member) + `)[ \t]`)
	found, line := "", 0
	for _, path := range files {
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		if at := method.FindIndex(data); member != "" && at != nil {
			return path, lineAt(data, at[0]), nil
		}
		if at := typed.FindIndex(data); at != nil && found == "" {
			found, line = path, lineAt(data, at[0])
			if at := field.FindSubmatchIndex(data); member != "" && at != nil {
				line = lineAt(data, at[2])
			}
		}
	}
	if found == "" {
		for _, path := range files {
			if path == own {
				return path, 1, nil
			}
		}
		return "", 0, fmt.Errorf("%s has no Go file yet: add a property or an action first", model)
	}
	return found, line, nil
}

func lineAt(data []byte, offset int) int {
	return 1 + strings.Count(string(data[:offset]), "\n")
}
