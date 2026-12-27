package datacsv

import (
	"fmt"
	"strings"
)

// Report is what an import did: how many rows it added, and the rows it refused, each
// with its record number and the reason.
type Report struct {
	// Object is what the rows were imported into, as a person reads it.
	Object   string
	Imported int
	Problems []RowProblem
	// Failed is set when nothing was imported because the write itself failed, and
	// says why.
	Failed string
}

// RowProblem is a row the import refused.
type RowProblem struct {
	Line    int
	Problem string
}

func (p RowProblem) String() string { return fmt.Sprintf("row %d %s", p.Line, p.Problem) }

// Skipped is how many rows were refused.
func (r Report) Skipped() int { return len(r.Problems) }

// Summary is the report on one line, naming the first few refused rows:
// "42 imported, 3 skipped: row 7 Qty must be 0 or more; row 9 …".
func (r Report) Summary() string {
	if r.Failed != "" {
		return "Nothing imported: " + r.Failed
	}
	line := fmt.Sprintf("%d imported", r.Imported)
	if len(r.Problems) == 0 {
		return line
	}
	line += fmt.Sprintf(", %d skipped: ", len(r.Problems))
	shown := r.Problems
	if len(shown) > 3 {
		shown = shown[:3]
	}
	parts := make([]string, len(shown))
	for i, p := range shown {
		parts[i] = p.String()
	}
	line += strings.Join(parts, "; ")
	if len(r.Problems) > len(shown) {
		line += fmt.Sprintf("; and %d more", len(r.Problems)-len(shown))
	}
	return line
}

// Details lists every refused row, one a line.
func (r Report) Details() string {
	lines := make([]string, len(r.Problems))
	for i, p := range r.Problems {
		lines[i] = p.String()
	}
	return strings.Join(lines, "\n")
}

// Problem is a refusal's reason on one line, as a report says it.
func Problem(err error) string {
	return strings.Join(strings.Fields(err.Error()), " ")
}

// Taken finds the rows of an import that would give a unique field a value another
// record already has, or that an earlier row of the same file has, reading what the
// records hold once rather than once a row. held are the values the records hold now,
// by field; rows are what each row of the file gives, by field, already as stored text,
// with nil for a row refused already, which takes no value. It returns, for each row,
// the first field that clashes, or "".
func Taken(unique []string, held map[string][]string, rows []map[string]string) []string {
	seen := make(map[string]map[string]bool, len(unique))
	for _, field := range unique {
		index := map[string]bool{}
		for _, value := range held[field] {
			if value != "" {
				index[uniqueKey(value)] = true
			}
		}
		seen[field] = index
	}
	clashes := make([]string, len(rows))
	for i, row := range rows {
		for _, field := range unique {
			value := row[field]
			if value == "" {
				continue
			}
			if seen[field][uniqueKey(value)] {
				clashes[i] = field
				break
			}
		}
		if clashes[i] != "" {
			continue
		}
		// A row that does not clash takes its values from the rows after it.
		for _, field := range unique {
			if value := row[field]; value != "" {
				seen[field][uniqueKey(value)] = true
			}
		}
	}
	return clashes
}

// uniqueKey is a value as the store's unique check compares it: exactly.
func uniqueKey(value string) string { return value }
