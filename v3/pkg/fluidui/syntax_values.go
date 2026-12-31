package fluidui

import (
	"image/color"
	"unicode"
	"unicode/utf8"
)

// syntaxSpans colours the one-line preview of a JavaScript value, as a console
// prints it: quoted strings, numbers, keywords, <element> tags, ƒ functions,
// [Circular], and the names before a colon in {a: 1}. Offsets are bytes.
func syntaxSpans(text string, pal MarkupPalette) []TextSpan {
	var spans []TextSpan
	add := func(start, end int, c color.NRGBA) {
		spans = append(spans, TextSpan{Start: start, End: end, Color: c})
	}
	isWord := func(r rune) bool { return r == '_' || r == '$' || unicode.IsLetter(r) || unicode.IsDigit(r) }
	i := 0
	for i < len(text) {
		r, w := utf8.DecodeRuneInString(text[i:])
		switch {
		case r == '"':
			j := i + 1
			for j < len(text) && text[j] != '"' {
				if text[j] == '\\' && j+1 < len(text) {
					j++
				}
				j++
			}
			j = min(j+1, len(text))
			add(i, j, pal.String)
			i = j
		case r == '<' && i+1 < len(text) && (unicode.IsLetter(rune(text[i+1])) || text[i+1] == '#' || text[i+1] == '!'):
			j := i + 1
			quoted := false
			for j < len(text) && (quoted || text[j] != '>') {
				if text[j] == '"' {
					quoted = !quoted
				}
				j++
			}
			j = min(j+1, len(text))
			add(i, j, pal.Tag)
			i = j
		case r == '[' && len(text) >= i+10 && text[i:i+10] == "[Circular]":
			add(i, i+10, pal.Comment)
			i += 10
		case r == 'ƒ':
			add(i, i+w, pal.Keyword)
			i += w
		case unicode.IsDigit(r) || r == '-' && i+1 < len(text) && unicode.IsDigit(rune(text[i+1])) && (i == 0 || !isWord(rune(text[i-1]))):
			if i > 0 && isWord(rune(text[i-1])) {
				i += w
				continue
			}
			j := i + w
			for j < len(text) && (text[j] >= '0' && text[j] <= '9' || text[j] == '.' || text[j] == 'e' || text[j] == 'n' && (j+1 == len(text) || !isWord(rune(text[j+1])))) {
				j++
			}
			add(i, j, pal.Number)
			i = j
		case isWord(r):
			j := i
			for j < len(text) {
				c, cw := utf8.DecodeRuneInString(text[j:])
				if !isWord(c) {
					break
				}
				j += cw
			}
			word := text[i:j]
			switch {
			case word == "null" || word == "undefined" || word == "true" || word == "false" || word == "NaN" || word == "Infinity":
				add(i, j, pal.Keyword)
			case j < len(text) && text[j] == ':':
				add(i, j, pal.Property)
			}
			i = j
		default:
			i += w
		}
	}
	return spans
}
