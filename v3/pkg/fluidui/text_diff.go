package fluidui

import (
	"context"
	"strings"
)

type DiffKind uint8

const (
	DiffEqual DiffKind = iota
	DiffDelete
	DiffInsert
)

// DiffLine retains exact source bytes, including its line ending. Line numbers
// are one-based; zero indicates that the line is absent on that side.
type DiffLine struct {
	Kind          DiffKind
	Text          string
	Before, After int
}

type TextDiff struct {
	Lines                 []DiffLine
	Insertions, Deletions int
	// Coarse reports a large unmatched block shown as deletions then insertions.
	// All text remains represented; matching is bounded to four million cells.
	Coarse bool
}

// CompareText computes a line diff without normalising line endings. It can run
// on a worker goroutine. Context cancellation bounds the matching phase; large
// unmatched inputs use a complete replacement instead of quadratic work.
func CompareText(ctx context.Context, before, after string) (TextDiff, error) {
	if err := ctx.Err(); err != nil {
		return TextDiff{}, err
	}
	a, b := diffLines(before), diffLines(after)
	prefix := 0
	for prefix < min(len(a), len(b)) && a[prefix] == b[prefix] {
		prefix++
	}
	suffix := 0
	for suffix < min(len(a), len(b))-prefix && a[len(a)-1-suffix] == b[len(b)-1-suffix] {
		suffix++
	}
	result := TextDiff{}
	left, right := 1, 1
	emit := func(kind DiffKind, text string) {
		row := DiffLine{Kind: kind, Text: text}
		if kind != DiffInsert {
			row.Before = left
			left++
		}
		if kind != DiffDelete {
			row.After = right
			right++
		}
		if kind == DiffInsert {
			result.Insertions++
		}
		if kind == DiffDelete {
			result.Deletions++
		}
		result.Lines = append(result.Lines, row)
	}
	for _, line := range a[:prefix] {
		emit(DiffEqual, line)
	}
	x, y := a[prefix:len(a)-suffix], b[prefix:len(b)-suffix]
	if len(x) > 0 && len(y) > 0 && len(x)+1 > 4_000_000/(len(y)+1) {
		result.Coarse = true
		for _, line := range x {
			emit(DiffDelete, line)
		}
		for _, line := range y {
			emit(DiffInsert, line)
		}
	} else {
		if err := matchDiff(ctx, x, y, emit); err != nil {
			return TextDiff{}, err
		}
	}
	for _, line := range a[len(a)-suffix:] {
		emit(DiffEqual, line)
	}
	if err := ctx.Err(); err != nil {
		return TextDiff{}, err
	}
	return result, nil
}

func diffLines(text string) []string {
	if text == "" {
		return nil
	}
	lines := strings.SplitAfter(text, "\n")
	if lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	return lines
}

func matchDiff(ctx context.Context, a, b []string, emit func(DiffKind, string)) error {
	if len(a) == 0 {
		for _, line := range b {
			emit(DiffInsert, line)
		}
		return ctx.Err()
	}
	if len(b) == 0 {
		for _, line := range a {
			emit(DiffDelete, line)
		}
		return ctx.Err()
	}
	stride := len(b) + 1
	table := make([]uint32, (len(a)+1)*stride)
	for i := len(a) - 1; i >= 0; i-- {
		if err := ctx.Err(); err != nil {
			return err
		}
		for j := len(b) - 1; j >= 0; j-- {
			if a[i] == b[j] {
				table[i*stride+j] = 1 + table[(i+1)*stride+j+1]
			} else {
				table[i*stride+j] = max(table[(i+1)*stride+j], table[i*stride+j+1])
			}
		}
	}
	i, j := 0, 0
	for i < len(a) || j < len(b) {
		switch {
		case i < len(a) && j < len(b) && a[i] == b[j]:
			emit(DiffEqual, a[i])
			i++
			j++
		case i < len(a) && (j == len(b) || table[(i+1)*stride+j] >= table[i*stride+j+1]):
			emit(DiffDelete, a[i])
			i++
		default:
			emit(DiffInsert, b[j])
			j++
		}
	}
	return nil
}
