package syntax

import (
	"strings"
	"unicode/utf8"
)

// nextSQL covers SQLite and ordinary SQL lexical forms. Quoted identifiers
// remain distinct from strings; doubled delimiters escape a quote. This is
// deliberately not a dialect parser (for example, PostgreSQL dollar strings).
func (l *lexer) nextSQL() Kind {
	text, i := l.text, l.pos
	if l.state.block {
		l.pos, l.state.block = blockEnd(text, i)
		return Comment
	}
	if l.state.quote != 0 {
		return l.sqlQuoted()
	}
	c := text[i]
	if c == ' ' || c == '\t' || c == '\r' {
		l.pos++
		return 0
	}
	if strings.HasPrefix(text[i:], "--") {
		l.pos = len(text)
		return Comment
	}
	if strings.HasPrefix(text[i:], "/*") {
		l.pos, l.state.block = blockEnd(text, i+2)
		return Comment
	}
	if c == '\'' || c == '"' || c == '`' || c == '[' {
		l.state.quote = c
		l.pos++
		return l.sqlQuoted()
	}
	if c >= '0' && c <= '9' || c == '.' && i+1 < len(text) && text[i+1] >= '0' && text[i+1] <= '9' {
		l.pos = numberEnd(text, i)
		return Number
	}
	if strings.IndexByte(":@$?", c) >= 0 {
		l.pos = identifierEnd(text, i+1)
		return Variable
	}
	if end := identifierEnd(text, i); end > i {
		l.pos = end
		if keyword(SQL, strings.ToLower(text[i:end])) {
			return Keyword
		}
		if strings.HasPrefix(strings.TrimLeft(text[end:], " \t"), "(") {
			return Function
		}
		return 0
	}
	_, n := utf8.DecodeRuneInString(text[i:])
	l.pos += n
	if strings.IndexByte("+-*/%=!<>&|^~.,;()", c) >= 0 {
		return Operator
	}
	return 0
}

func (l *lexer) sqlQuoted() Kind {
	quote, kind := l.state.quote, Property
	if quote == '\'' {
		kind = String
	}
	if quote == '[' {
		quote = ']'
	}
	for l.pos < len(l.text) {
		if l.text[l.pos] != quote {
			l.pos++
			continue
		}
		l.pos++
		if l.pos < len(l.text) && l.text[l.pos] == quote && l.state.quote != '[' {
			l.pos++
			continue
		}
		l.state.quote = 0
		break
	}
	return kind
}
