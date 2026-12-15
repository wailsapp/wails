package fluidui

import (
	"fmt"
	"strconv"
	"strings"
)

// UnifiedPatch is a conventional unified diff for one or more text files.
// Content lines retain their exact line endings, so LF and CRLF files can be
// parsed, applied, and serialized without normalization.
type UnifiedPatch struct {
	Files []UnifiedFilePatch
}

// UnifiedFilePatch is the header and hunks for one file. OldPath or NewPath is
// "/dev/null" for a created or deleted file.
type UnifiedFilePatch struct {
	OldPath, NewPath string
	Hunks            []UnifiedHunk

	line int
}

// UnifiedHunk is one "@@ -old +new @@" section. Section retains the optional
// trailing context label, such as a function name.
type UnifiedHunk struct {
	OldStart, OldCount int
	NewStart, NewCount int
	Section            string
	Lines              []UnifiedLine

	line int
}

// UnifiedLine is one hunk row. Text includes the source line ending when the
// line has one; rows from the patch's "\ No newline at end of file" marker do
// not.
type UnifiedLine struct {
	Kind DiffKind
	Text string

	line int
}

// PatchError reports malformed patch input at a one-based line and optional
// one-based column.
type PatchError struct {
	Line, Column int
	Message      string
}

func (e *PatchError) Error() string {
	if e.Column > 0 {
		return fmt.Sprintf("patch:%d:%d: %s", e.Line, e.Column, e.Message)
	}
	return fmt.Sprintf("patch:%d: %s", e.Line, e.Message)
}

func patchError(line int, format string, args ...any) error {
	return &PatchError{Line: line, Message: fmt.Sprintf(format, args...)}
}

// ParseUnifiedPatch parses conventional unified diffs. It accepts plain
// "---"/"+++" file headers and git-style metadata surrounding them, supports
// multiple files, and preserves every hunk content byte. Binary patches are
// rejected.
func ParseUnifiedPatch(text string) (UnifiedPatch, error) {
	raw := diffLines(text)
	var patch UnifiedPatch
	for i := 0; i < len(raw); {
		body := patchLineBody(raw[i])
		switch {
		case body == "":
			i++
		case strings.HasPrefix(body, "diff --git "):
			i++
		case isPatchMetadata(body):
			i++
		case strings.HasPrefix(body, "--- "):
			oldPath, err := parsePatchPath(body, "--- ")
			if err != nil {
				return UnifiedPatch{}, patchError(i+1, "%v", err)
			}
			if i+1 >= len(raw) {
				return UnifiedPatch{}, patchError(i+1, "missing +++ file header")
			}
			next := patchLineBody(raw[i+1])
			if !strings.HasPrefix(next, "+++ ") {
				return UnifiedPatch{}, patchError(i+2, "expected +++ file header")
			}
			newPath, err := parsePatchPath(next, "+++ ")
			if err != nil {
				return UnifiedPatch{}, patchError(i+2, "%v", err)
			}
			file := UnifiedFilePatch{OldPath: oldPath, NewPath: newPath, line: i + 1}
			i += 2
			for i < len(raw) {
				body = patchLineBody(raw[i])
				if body == "" || isPatchMetadata(body) || strings.HasPrefix(body, "diff --git ") || strings.HasPrefix(body, "--- ") {
					break
				}
				if !strings.HasPrefix(body, "@@ ") {
					return UnifiedPatch{}, patchError(i+1, "expected hunk header, got %q", body)
				}
				hunk, end, err := parsePatchHunk(raw, i)
				if err != nil {
					return UnifiedPatch{}, err
				}
				file.Hunks = append(file.Hunks, hunk)
				i = end
			}
			patch.Files = append(patch.Files, file)
		case strings.HasPrefix(body, "Binary files "), strings.HasPrefix(body, "GIT binary patch"):
			return UnifiedPatch{}, patchError(i+1, "binary patches are not supported")
		default:
			return UnifiedPatch{}, patchError(i+1, "expected unified file header, got %q", body)
		}
	}
	if len(patch.Files) == 0 {
		return UnifiedPatch{}, patchError(1, "patch contains no file headers")
	}
	return patch, nil
}

func parsePatchHunk(raw []string, start int) (UnifiedHunk, int, error) {
	hunk, err := parseHunkHeader(patchLineBody(raw[start]))
	if err != nil {
		return UnifiedHunk{}, 0, patchError(start+1, "%v", err)
	}
	hunk.line = start + 1
	oldLeft, newLeft := hunk.OldCount, hunk.NewCount
	last := -1
	i := start + 1
	for oldLeft > 0 || newLeft > 0 {
		if i >= len(raw) {
			return UnifiedHunk{}, 0, patchError(start+1, "hunk ends early: expected %d more old and %d more new lines", oldLeft, newLeft)
		}
		body := patchLineBody(raw[i])
		if body == "" {
			return UnifiedHunk{}, 0, patchError(i+1, "blank line inside hunk")
		}
		line := UnifiedLine{line: i + 1}
		switch body[0] {
		case ' ':
			if oldLeft == 0 || newLeft == 0 {
				return UnifiedHunk{}, 0, patchError(i+1, "context line exceeds hunk line counts")
			}
			line.Kind = DiffEqual
			oldLeft--
			newLeft--
		case '-':
			if oldLeft == 0 {
				return UnifiedHunk{}, 0, patchError(i+1, "deletion exceeds hunk old line count")
			}
			line.Kind = DiffDelete
			oldLeft--
		case '+':
			if newLeft == 0 {
				return UnifiedHunk{}, 0, patchError(i+1, "addition exceeds hunk new line count")
			}
			line.Kind = DiffInsert
			newLeft--
		case '\\':
			if last < 0 {
				return UnifiedHunk{}, 0, patchError(i+1, "no-newline marker has no preceding line")
			}
			hunk.Lines[last].Text = trimPatchLineEnding(hunk.Lines[last].Text)
			i++
			continue
		default:
			return UnifiedHunk{}, 0, patchError(i+1, "invalid hunk line prefix %q", body[0])
		}
		line.Text = raw[i][1:]
		hunk.Lines = append(hunk.Lines, line)
		last = len(hunk.Lines) - 1
		i++
	}
	if i < len(raw) && strings.HasPrefix(patchLineBody(raw[i]), "\\") {
		if last < 0 {
			return UnifiedHunk{}, 0, patchError(i+1, "no-newline marker has no preceding line")
		}
		hunk.Lines[last].Text = trimPatchLineEnding(hunk.Lines[last].Text)
		i++
	}
	return hunk, i, nil
}

func parseHunkHeader(line string) (UnifiedHunk, error) {
	if !strings.HasPrefix(line, "@@ ") {
		return UnifiedHunk{}, fmt.Errorf("invalid hunk header %q", line)
	}
	rest := strings.TrimPrefix(line, "@@ ")
	end := strings.Index(rest, " @@")
	if end < 0 {
		return UnifiedHunk{}, fmt.Errorf("invalid hunk header %q", line)
	}
	fields := strings.Fields(rest[:end])
	if len(fields) != 2 {
		return UnifiedHunk{}, fmt.Errorf("invalid hunk range %q", rest[:end])
	}
	oldStart, oldCount, err := parseHunkRange(fields[0], '-')
	if err != nil {
		return UnifiedHunk{}, err
	}
	newStart, newCount, err := parseHunkRange(fields[1], '+')
	if err != nil {
		return UnifiedHunk{}, err
	}
	return UnifiedHunk{
		OldStart: oldStart, OldCount: oldCount,
		NewStart: newStart, NewCount: newCount,
		Section: strings.TrimSpace(rest[end+3:]),
	}, nil
}

func parseHunkRange(field string, sign byte) (int, int, error) {
	if len(field) < 2 || field[0] != sign {
		return 0, 0, fmt.Errorf("invalid hunk range %q", field)
	}
	parts := strings.Split(field[1:], ",")
	if len(parts) > 2 {
		return 0, 0, fmt.Errorf("invalid hunk range %q", field)
	}
	start, err := strconv.Atoi(parts[0])
	if err != nil || start < 0 {
		return 0, 0, fmt.Errorf("invalid hunk start %q", field)
	}
	count := 1
	if len(parts) == 2 {
		count, err = strconv.Atoi(parts[1])
		if err != nil || count < 0 {
			return 0, 0, fmt.Errorf("invalid hunk count %q", field)
		}
	}
	return start, count, nil
}

func parsePatchPath(line, prefix string) (string, error) {
	path := strings.TrimPrefix(line, prefix)
	if tab := strings.IndexByte(path, '\t'); tab >= 0 {
		path = path[:tab]
	}
	path = strings.TrimSpace(path)
	if path == "" {
		return "", fmt.Errorf("empty path in %q", prefix)
	}
	return path, nil
}

func patchLineBody(line string) string {
	line = strings.TrimSuffix(line, "\n")
	return strings.TrimSuffix(line, "\r")
}

func trimPatchLineEnding(text string) string {
	text = strings.TrimSuffix(text, "\n")
	return strings.TrimSuffix(text, "\r")
}

func isPatchMetadata(line string) bool {
	for _, prefix := range []string{
		"index ", "old mode ", "new mode ", "deleted file mode ", "new file mode ",
		"similarity index ", "dissimilarity index ", "rename from ", "rename to ",
		"copy from ", "copy to ",
	} {
		if strings.HasPrefix(line, prefix) {
			return true
		}
	}
	return false
}

// UnifiedPatchFromDiff converts a computed TextDiff into a unified patch with
// three lines of context. It validates that every diff row is a single source
// line with a known kind.
func UnifiedPatchFromDiff(oldPath, newPath string, diff TextDiff) (UnifiedPatch, error) {
	if oldPath == "" {
		oldPath = "/dev/null"
	}
	if newPath == "" {
		newPath = "/dev/null"
	}
	for i, line := range diff.Lines {
		if line.Kind > DiffInsert {
			return UnifiedPatch{}, fmt.Errorf("diff line %d has unknown kind %d", i+1, line.Kind)
		}
		if strings.Contains(strings.TrimSuffix(line.Text, "\n"), "\n") {
			return UnifiedPatch{}, fmt.Errorf("diff line %d spans multiple lines", i+1)
		}
	}
	file := UnifiedFilePatch{OldPath: oldPath, NewPath: newPath}
	changed := make([]int, 0, diff.Insertions+diff.Deletions)
	for i, line := range diff.Lines {
		if line.Kind != DiffEqual {
			changed = append(changed, i)
		}
	}
	if len(changed) == 0 {
		return UnifiedPatch{Files: []UnifiedFilePatch{file}}, nil
	}
	oldBefore := make([]int, len(diff.Lines)+1)
	newBefore := make([]int, len(diff.Lines)+1)
	for i, line := range diff.Lines {
		oldBefore[i+1] = oldBefore[i]
		newBefore[i+1] = newBefore[i]
		if line.Kind != DiffInsert {
			oldBefore[i+1]++
		}
		if line.Kind != DiffDelete {
			newBefore[i+1]++
		}
	}
	const context = 3
	for _, span := range patchSpans(changed, len(diff.Lines), context) {
		start, end := span[0], span[1]
		oldCount := oldBefore[end] - oldBefore[start]
		newCount := newBefore[end] - newBefore[start]
		hunk := UnifiedHunk{
			OldStart: oldBefore[start], NewStart: newBefore[start],
			OldCount: oldCount, NewCount: newCount,
		}
		hunk.Lines = make([]UnifiedLine, 0, end-start)
		for _, line := range diff.Lines[start:end] {
			hunk.Lines = append(hunk.Lines, UnifiedLine{Kind: line.Kind, Text: line.Text})
		}
		if oldCount > 0 {
			hunk.OldStart++
		}
		if newCount > 0 {
			hunk.NewStart++
		}
		file.Hunks = append(file.Hunks, hunk)
	}
	return UnifiedPatch{Files: []UnifiedFilePatch{file}}, nil
}

func patchSpans(changed []int, length, context int) [][2]int {
	var spans [][2]int
	for _, index := range changed {
		start := max(0, index-context)
		end := min(length, index+context+1)
		if n := len(spans); n > 0 && start <= spans[n-1][1] {
			if end > spans[n-1][1] {
				spans[n-1][1] = end
			}
			continue
		}
		spans = append(spans, [2]int{start, end})
	}
	return spans
}

// FormatUnifiedPatch serializes a computed diff into a unified patch that
// ParseUnifiedPatch can read back. Content bytes, including CRLF endings, are
// preserved; file and hunk headers use LF.
func FormatUnifiedPatch(path string, diff TextDiff) (string, error) {
	patch, err := UnifiedPatchFromDiff(path, path, diff)
	if err != nil {
		return "", err
	}
	return patch.String(), nil
}

// String serializes the patch in conventional unified-diff form.
func (p UnifiedPatch) String() string {
	var out strings.Builder
	for _, file := range p.Files {
		fmt.Fprintf(&out, "--- %s\n+++ %s\n", file.OldPath, file.NewPath)
		for _, hunk := range file.Hunks {
			fmt.Fprintf(&out, "@@ -%s +%s @@", formatHunkRange(hunk.OldStart, hunk.OldCount), formatHunkRange(hunk.NewStart, hunk.NewCount))
			if hunk.Section != "" {
				out.WriteByte(' ')
				out.WriteString(hunk.Section)
			}
			out.WriteByte('\n')
			for _, line := range hunk.Lines {
				switch line.Kind {
				case DiffEqual:
					out.WriteByte(' ')
				case DiffDelete:
					out.WriteByte('-')
				case DiffInsert:
					out.WriteByte('+')
				default:
					continue
				}
				out.WriteString(line.Text)
				if !strings.HasSuffix(line.Text, "\n") {
					out.WriteString("\n\\ No newline at end of file\n")
				}
			}
		}
	}
	return out.String()
}

func formatHunkRange(start, count int) string {
	if count == 1 {
		return strconv.Itoa(start)
	}
	return fmt.Sprintf("%d,%d", start, count)
}

// PatchConflictKind classifies why a patch could not be applied.
type PatchConflictKind uint8

const (
	PatchConflictMissingFile PatchConflictKind = iota + 1
	PatchConflictContext
	PatchConflictInvalidHunk
)

func (k PatchConflictKind) String() string {
	switch k {
	case PatchConflictMissingFile:
		return "missing source file"
	case PatchConflictContext:
		return "context does not match"
	case PatchConflictInvalidHunk:
		return "invalid hunk"
	}
	return "unknown conflict"
}

// PatchConflict identifies a hunk that did not apply. Hunk is one-based within
// its file, and Line is the one-based patch line when the patch was parsed.
// Expected and Actual describe the first mismatching old line.
type PatchConflict struct {
	File             string
	Hunk, Line       int
	Kind             PatchConflictKind
	Expected, Actual string
}

func (c PatchConflict) Error() string {
	target := c.File
	if c.Hunk > 0 {
		target = fmt.Sprintf("%s hunk %d", target, c.Hunk)
	}
	if c.Line > 0 {
		target = fmt.Sprintf("%s (patch line %d)", target, c.Line)
	}
	message := target + ": " + c.Kind.String()
	if c.Kind == PatchConflictContext {
		message += fmt.Sprintf(": expected %q, found %q", c.Expected, c.Actual)
	}
	return message
}

// Apply applies the patch to an in-memory set of files keyed by path. It is
// all-or-nothing: every hunk must match its source context exactly. On any
// conflict the input map is left untouched, the returned map is nil, and every
// detected conflict is reported. File paths may use "a/"/"b/" git prefixes
// when the map uses the unprefixed path.
func (p UnifiedPatch) Apply(files map[string]string) (map[string]string, []PatchConflict) {
	result := make(map[string]string, len(files))
	for path, text := range files {
		result[path] = text
	}
	var conflicts []PatchConflict
	for _, file := range p.Files {
		source, oldKey, found := lookupPatchSource(files, file.OldPath)
		if file.OldPath == "/dev/null" {
			source, oldKey, found = "", "", true
		}
		if !found {
			conflicts = append(conflicts, PatchConflict{
				File: file.OldPath, Line: file.line, Kind: PatchConflictMissingFile,
			})
			continue
		}
		lines := diffLines(source)
		delta := 0
		ok := true
		for index, hunk := range file.Hunks {
			oldLines, newLines := patchHunkSides(hunk)
			if len(oldLines) != hunk.OldCount || len(newLines) != hunk.NewCount {
				conflicts = append(conflicts, PatchConflict{
					File: file.OldPath, Hunk: index + 1, Line: hunk.line, Kind: PatchConflictInvalidHunk,
				})
				ok = false
				continue
			}
			at := hunk.OldStart - 1 + delta
			if hunk.OldCount == 0 {
				at = hunk.OldStart + delta
			}
			if expected, actual, mismatch, matched := matchPatchLines(lines, at, oldLines); !matched {
				conflicts = append(conflicts, PatchConflict{
					File: file.OldPath, Hunk: index + 1, Line: patchOldLine(hunk, mismatch),
					Kind: PatchConflictContext, Expected: expected, Actual: actual,
				})
				ok = false
				continue
			}
			replaced := make([]string, 0, len(lines)-len(oldLines)+len(newLines))
			replaced = append(replaced, lines[:at]...)
			replaced = append(replaced, newLines...)
			replaced = append(replaced, lines[at+len(oldLines):]...)
			lines = replaced
			delta += len(newLines) - len(oldLines)
		}
		if !ok {
			continue
		}
		if file.NewPath == "/dev/null" {
			if oldKey != "" {
				delete(result, oldKey)
			}
			continue
		}
		key := patchResultKey(files, file.NewPath, oldKey, file.OldPath)
		if oldKey != "" && oldKey != key {
			delete(result, oldKey)
		}
		result[key] = strings.Join(lines, "")
	}
	if len(conflicts) > 0 {
		return nil, conflicts
	}
	return result, nil
}

func patchHunkSides(hunk UnifiedHunk) (oldLines, newLines []string) {
	for _, line := range hunk.Lines {
		if line.Kind != DiffInsert {
			oldLines = append(oldLines, line.Text)
		}
		if line.Kind != DiffDelete {
			newLines = append(newLines, line.Text)
		}
	}
	return oldLines, newLines
}

func matchPatchLines(source []string, at int, expected []string) (want, got string, mismatch int, matched bool) {
	if at < 0 || at+len(expected) > len(source) {
		if at < 0 {
			return "", "", 0, false
		}
		if at < len(source) {
			return expected[0], source[at], 0, false
		}
		return "", "", len(expected), false
	}
	for i, line := range expected {
		if source[at+i] != line {
			return line, source[at+i], i, false
		}
	}
	return "", "", -1, true
}

func patchOldLine(hunk UnifiedHunk, index int) int {
	if index < 0 {
		return hunk.line
	}
	for _, line := range hunk.Lines {
		if line.Kind == DiffInsert {
			continue
		}
		if index == 0 {
			return line.line
		}
		index--
	}
	return hunk.line
}

func lookupPatchSource(files map[string]string, path string) (string, string, bool) {
	if text, ok := files[path]; ok {
		return text, path, true
	}
	clean := stripPatchPrefix(path)
	if clean != path {
		if text, ok := files[clean]; ok {
			return text, clean, true
		}
	}
	return "", "", false
}

func patchResultKey(files map[string]string, path, oldKey, oldPath string) string {
	if oldKey != "" {
		if path == oldPath || stripPatchPrefix(path) == oldKey || stripPatchPrefix(path) == stripPatchPrefix(oldPath) {
			return oldKey
		}
	}
	if _, ok := files[path]; ok {
		return path
	}
	return stripPatchPrefix(path)
}

func stripPatchPrefix(path string) string {
	if strings.HasPrefix(path, "a/") || strings.HasPrefix(path, "b/") {
		return path[2:]
	}
	return path
}
