package syntax

import (
	"strconv"
	"strings"
)

// diffState follows a unified diff from line to line. A hunk header says how
// many old and new lines follow, so that a removed line that starts "-- " is
// not mistaken for the next file's "--- " header. A header that cannot be read
// leaves the counts unknown, and the hunk then lasts until a line that cannot
// belong to one.
type diffState struct {
	hunk     bool
	old, new int // lines left in the hunk; -1 is unknown
}

// diffMeta are the extended header lines git writes between "diff --git" and
// the "---" header.
var diffMeta = []string{"index ", "new file mode ", "deleted file mode ", "old mode ", "new mode ",
	"similarity index ", "dissimilarity index ", "rename from ", "rename to ", "copy from ", "copy to ", "Binary files ", "GIT binary patch"}

// scanDiffLine colours one line of a unified diff as a whole: one span per
// line, two for a hunk header with a function name after it.
func scanDiffLine(text string, in state) ([]Span, state) {
	s := in.diff
	line := strings.TrimSuffix(text, "\r")
	whole := func(kind Kind) []Span {
		if len(line) == 0 {
			return nil
		}
		return []Span{{0, len(line), kind}}
	}
	out := func(spans []Span) ([]Span, state) { return spans, state{diff: s} }
	if s.hunk {
		switch {
		case line == "" || line[0] == ' ':
			s.take(true, true)
			return out(nil)
		case line[0] == '-':
			s.take(true, false)
			return out(whole(Deleted))
		case line[0] == '+':
			s.take(false, true)
			return out(whole(Inserted))
		case line[0] == '\\':
			return out(whole(Comment))
		}
		s = diffState{}
	}
	switch {
	case strings.HasPrefix(line, "@@"):
		end := strings.Index(line[2:], "@@")
		if end < 0 {
			s = diffState{hunk: true, old: -1, new: -1}
			return out(whole(Section))
		}
		end += 4
		s = hunkCounts(line[2 : end-2])
		spans := []Span{{0, end, Section}}
		if end < len(line) {
			spans = append(spans, Span{end, len(line), Comment})
		}
		return out(spans)
	case strings.HasPrefix(line, "diff ") || strings.HasPrefix(line, "--- ") || strings.HasPrefix(line, "+++ ") ||
		strings.HasPrefix(line, "Index: ") || line == "---" || line == "+++":
		return out(whole(Heading))
	case strings.HasPrefix(line, "+"):
		return out(whole(Inserted))
	case strings.HasPrefix(line, "-"):
		return out(whole(Deleted))
	case strings.HasPrefix(line, "\\"):
		return out(whole(Comment))
	}
	for _, prefix := range diffMeta {
		if strings.HasPrefix(line, prefix) {
			return out(whole(Comment))
		}
	}
	return out(nil)
}

// take counts one line of a hunk, which ends when both sides are used up.
func (s *diffState) take(old, new bool) {
	if old && s.old > 0 {
		s.old--
	}
	if new && s.new > 0 {
		s.new--
	}
	if s.old == 0 && s.new == 0 {
		*s = diffState{}
	}
}

// hunkCounts reads " -l,s +l,s " from a hunk header. A missing count is one.
func hunkCounts(ranges string) diffState {
	s := diffState{hunk: true, old: -1, new: -1}
	for _, field := range strings.Fields(ranges) {
		if len(field) < 2 || field[0] != '-' && field[0] != '+' {
			continue
		}
		count := 1
		if _, size, found := strings.Cut(field[1:], ","); found {
			n, err := strconv.Atoi(size)
			if err != nil || n < 0 {
				continue
			}
			count = n
		} else if _, err := strconv.Atoi(field[1:]); err != nil {
			continue
		}
		if field[0] == '-' {
			s.old = count
		} else {
			s.new = count
		}
	}
	if s.old == 0 && s.new == 0 {
		return diffState{}
	}
	if s.old < 0 || s.new < 0 {
		s.old, s.new = -1, -1
	}
	return s
}
