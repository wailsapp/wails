package syntax

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/wailsapp/wails/v3/internal/fluidui/syntaxscan"
)

type state struct {
	// diff is where a diff is: in a hunk, with the old and new lines left.
	diff        diffState
	block       bool
	quote       byte
	triple, raw bool
	here        string
	stripTabs   bool
}

type lexer struct {
	text     string
	language Language
	state    state
	pos      int
}

func scanLine(text string, language Language, in state) ([]Span, state) {
	if language == Plain || !language.Valid() {
		return nil, state{}
	}
	if language == Diff {
		return scanDiffLine(text, in)
	}
	if in.here != "" {
		return scanHereLine(text, in)
	}
	l := lexer{text: text, language: language, state: in}
	var spans []Span
	for l.pos < len(text) {
		start := l.pos
		kind := l.next()
		if kind != 0 {
			if spans == nil {
				spans = make([]Span, 0, min(16, max(1, len(text)/4)))
			}
			spans = append(spans, Span{start, l.pos, kind})
		}
	}
	// Ordinary unfinished strings stop at the line; language-defined multiline
	// strings keep their state so editing a delimiter updates subsequent lines.
	s := &l.state
	if s.quote != 0 && !(s.triple || s.quote == '`' || language == Shell || language == SQL) {
		s.quote, s.raw = 0, false
	}
	return spans, l.state
}

func scanHereLine(text string, s state) ([]Span, state) {
	line := text
	if s.stripTabs {
		line = strings.TrimLeft(line, "\t")
	}
	if strings.TrimSuffix(line, "\r") == s.here {
		s.here = ""
	}
	if len(text) == 0 {
		return nil, s
	}
	return []Span{{0, len(text), String}}, s
}

func (l *lexer) next() Kind {
	if l.language == SQL {
		return l.nextSQL()
	}
	text, i := l.text, l.pos
	if l.state.block {
		l.pos, l.state.block = blockEnd(text, i)
		return Comment
	}
	if l.state.quote != 0 {
		l.pos = quotedEnd(text, i, &l.state)
		return String
	}
	c := text[i]
	if c == ' ' || c == '\t' || c == '\r' {
		l.pos++
		return 0
	}
	if l.lineComment() {
		l.pos = len(text)
		return Comment
	}
	if cComments(l.language) && strings.HasPrefix(text[i:], "/*") {
		l.pos, l.state.block = blockEnd(text, i+2)
		return Comment
	}
	if quoteAllowed(l.language, c) {
		return l.startQuote()
	}
	if c >= '0' && c <= '9' || c == '.' && i+1 < len(text) && text[i+1] >= '0' && text[i+1] <= '9' {
		l.pos = numberEnd(text, i)
		return Number
	}
	if c == '$' && l.language == Shell {
		l.pos = variableEnd(text, i)
		return Variable
	}
	if end := identifierEnd(text, i); end > i {
		l.pos = end
		if keyword(l.language, text[i:end]) {
			return Keyword
		}
		if l.language != JSON && strings.HasPrefix(strings.TrimLeft(text[end:], " \t"), "(") {
			return Function
		}
		return 0
	}
	if l.language == Shell && strings.HasPrefix(text[i:], "<<") && !strings.HasPrefix(text[i:], "<<<") {
		end, delimiter, strip := hereDelimiter(text, i+2)
		if delimiter != "" {
			l.state.here, l.state.stripTabs, l.pos = delimiter, strip, end
			return Operator
		}
	}
	_, n := utf8.DecodeRuneInString(text[i:])
	l.pos += n
	if strings.IndexByte("+-*/%=!<>&|^~?:.,;()[]{}", c) >= 0 {
		return Operator
	}
	return 0
}

func (l *lexer) lineComment() bool {
	if cComments(l.language) {
		return strings.HasPrefix(l.text[l.pos:], "//")
	}
	if l.text[l.pos] != '#' {
		return false
	}
	if l.language == Python {
		return true
	}
	return l.language == Shell && (l.pos == 0 || strings.IndexByte(" \t;|&()", l.text[l.pos-1]) >= 0)
}

func (l *lexer) startQuote() Kind {
	c, i, text := l.text[l.pos], l.pos, l.text
	s := &l.state
	s.quote, s.raw = c, c == '`' && l.language == Go || c == '\'' && l.language == Shell
	s.triple = l.language == Python && i+2 < len(text) && text[i+1] == c && text[i+2] == c
	i++
	if s.triple {
		i += 2
	}
	l.pos = quotedEnd(text, i, s)
	if l.language == JSON && s.quote == 0 && strings.HasPrefix(strings.TrimLeft(text[l.pos:], " \t\r"), ":") {
		return Property
	}
	return String
}

func variableEnd(text string, start int) int {
	i := start + 1
	if i < len(text) && text[i] == '{' {
		i += 1 + syntaxscan.IndexAny(text[i+1:], '}', '}', '}')
		if i < len(text) {
			i++
		}
		return i
	}
	i = identifierEnd(text, i)
	if i == start+1 && i < len(text) {
		i++
	}
	return i
}

func cComments(l Language) bool { return l == Go || l == JavaScript || l == TypeScript }

func quoteAllowed(l Language, c byte) bool {
	return c == '"' || c == '\'' && l != JSON || c == '`' && (l == Go || l == JavaScript || l == TypeScript || l == Shell)
}

func blockEnd(s string, i int) (int, bool) {
	for i < len(s) {
		i += syntaxscan.IndexAny(s[i:], '*', '*', '*')
		if i+1 < len(s) && s[i+1] == '/' {
			return i + 2, false
		}
		if i < len(s) {
			i++
		}
	}
	return i, true
}

func quotedEnd(text string, i int, s *state) int {
	for i < len(text) {
		escape := byte('\\')
		if s.raw {
			escape = s.quote
		}
		i += syntaxscan.IndexAny(text[i:], s.quote, escape, escape)
		if i == len(text) {
			break
		}
		if text[i] == '\\' && !s.raw {
			i = min(len(text), i+2)
			continue
		}
		if s.triple {
			if i+2 >= len(text) || text[i+1] != s.quote || text[i+2] != s.quote {
				i++
				continue
			}
			i += 2
		}
		s.quote, s.triple, s.raw = 0, false, false
		return i + 1
	}
	return i
}

func identifierEnd(s string, i int) int {
	for i < len(s) {
		c := s[i]
		if c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '_' || c == '$' {
			i++
			continue
		}
		if c < utf8.RuneSelf {
			break
		}
		r, n := utf8.DecodeRuneInString(s[i:])
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) && !unicode.IsMark(r) {
			break
		}
		i += n
	}
	return i
}

func numberEnd(s string, i int) int {
	hex := i+1 < len(s) && s[i] == '0' && (s[i+1] == 'x' || s[i+1] == 'X')
	if i+1 < len(s) && s[i] == '0' && strings.IndexByte("xXbBoO", s[i+1]) >= 0 {
		i += 2
	}
	for i < len(s) {
		c := s[i]
		if c >= '0' && c <= '9' || c == '_' || c == '.' || hex && (c >= 'a' && c <= 'f' || c >= 'A' && c <= 'F') {
			i++
			continue
		}
		if !hex && (c == 'e' || c == 'E') || hex && (c == 'p' || c == 'P') {
			i++
			if i < len(s) && (s[i] == '+' || s[i] == '-') {
				i++
			}
			continue
		}
		break
	}
	if i < len(s) && (s[i] == 'i' || s[i] == 'j' || s[i] == 'n') {
		i++
	}
	return i
}

func hereDelimiter(s string, i int) (int, string, bool) {
	strip := i < len(s) && s[i] == '-'
	if strip {
		i++
	}
	for i < len(s) && (s[i] == ' ' || s[i] == '\t') {
		i++
	}
	if i < len(s) && (s[i] == '\'' || s[i] == '"') {
		quote, start := s[i], i+1
		i = start + syntaxscan.IndexAny(s[start:], quote, quote, quote)
		if i < len(s) {
			return i + 1, s[start:i], strip
		}
		return i, "", strip
	}
	start := i
	i = identifierEnd(s, i)
	return i, s[start:i], strip
}
