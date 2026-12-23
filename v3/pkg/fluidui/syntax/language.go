// Package syntax names the languages the toolkit can highlight. Pass one to
// Element.WithSyntax, TextViewOptions or DiffViewOptions.
package syntax

import (
	"path/filepath"
	"strings"
)

// Language selects a highlighter. The zero value is plain text.
type Language string

const (
	Plain      Language = ""
	Go         Language = "go"
	JSON       Language = "json"
	JavaScript Language = "javascript"
	TypeScript Language = "typescript"
	Python     Language = "python"
	Shell      Language = "shell"
	SQL        Language = "sql"
	// Diff is a unified diff, as git diff, diff -u and patch files write it: file
	// headers, hunk headers, added, removed and context lines. Lines starting with
	// + or - outside any hunk, as in a snippet with no headers, are added and
	// removed lines too.
	Diff Language = "diff"
)

// Valid reports whether the toolkit can highlight l.
func (l Language) Valid() bool {
	switch l {
	case Plain, Go, JSON, JavaScript, TypeScript, Python, Shell, SQL, Diff:
		return true
	}
	return false
}

// ForFilename selects a language by extension, falling back to plain text.
func ForFilename(name string) Language {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".go":
		return Go
	case ".json", ".jsonl":
		return JSON
	case ".js", ".mjs", ".cjs", ".jsx":
		return JavaScript
	case ".ts", ".mts", ".cts", ".tsx":
		return TypeScript
	case ".py", ".pyw":
		return Python
	case ".sh", ".bash", ".zsh":
		return Shell
	case ".sql":
		return SQL
	case ".diff", ".patch":
		return Diff
	}
	switch filepath.Base(name) {
	case ".bashrc", ".zshrc", ".profile":
		return Shell
	}
	return Plain
}
