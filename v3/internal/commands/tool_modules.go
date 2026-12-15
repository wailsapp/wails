package commands

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"slices"
)

// toolModules is where a toolkit command keeps its copy of the project's module files.
// .wails is ignored by git and by wails3 dev.
const toolModules = ".wails/tool"

// toolModuleFlags are the flags a toolkit command is run with in the project at root. The
// toolkit's commands link more than an application does, such as the database, and
// resolving those writes them to go.sum, which leaves a project just made showing as
// changed. Given a copy, go writes there instead. Replace lines are still read from the
// copy relative to the project, so they go on choosing the toolkit.
func toolModuleFlags(root string) ([]string, error) {
	root, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	modules, err := os.ReadFile(filepath.Join(root, "go.mod"))
	if err != nil {
		return nil, err
	}
	sums, err := os.ReadFile(filepath.Join(root, "go.sum"))
	if err != nil && !os.IsNotExist(err) {
		return nil, err
	}
	folder := filepath.Join(root, filepath.FromSlash(toolModules))
	if err := os.MkdirAll(folder, 0o755); err != nil {
		return nil, fmt.Errorf("make %s: %w", toolModules, err)
	}
	file := filepath.Join(folder, "tool.mod")
	if err := os.WriteFile(file, modules, 0o644); err != nil {
		return nil, err
	}
	// What was fetched before stays, or every run asks the checksum database again.
	sumFile := filepath.Join(folder, "tool.sum")
	kept, err := os.ReadFile(sumFile)
	if err != nil && !os.IsNotExist(err) {
		return nil, err
	}
	if err := os.WriteFile(sumFile, mergeSums(kept, sums), 0o644); err != nil {
		return nil, err
	}
	return []string{"-mod=mod", "-modfile=" + file}, nil
}

// mergeSums is two go.sum files as one, sorted as go keeps them.
func mergeSums(first, second []byte) []byte {
	lines := bytes.Split(append(bytes.TrimSpace(first), append([]byte("\n"), bytes.TrimSpace(second)...)...), []byte("\n"))
	lines = slices.DeleteFunc(lines, func(line []byte) bool { return len(line) == 0 })
	slices.SortFunc(lines, bytes.Compare)
	lines = slices.CompactFunc(lines, bytes.Equal)
	if len(lines) == 0 {
		return nil
	}
	return append(bytes.Join(lines, []byte("\n")), '\n')
}
