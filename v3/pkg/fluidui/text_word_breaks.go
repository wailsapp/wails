package fluidui

// Long words break at their punctuation. A word too wide for its
// line, such as an email or a web address in a narrow table column, would break
// after whichever letter filled the line ("katherine.johnson@exa" /
// "mple.com"). It breaks after the last "@" or "/" that fits on the
// line, else after the last ".", "-", "_", "?", "&", "=", "#" or "\\" that
// fits, and only past those at a letter, so "katherine.johnson@" /
// "example.com" reads as an address. Text that breaks between words is
// unchanged, and so is every word that fits its line: this only moves where
// an over-long word was already broken. Layout, paint and editing all wrap
// through lineBreak, so they agree.

// wordBreakMarks keeps, for the line lineBreak is filling, the offsets just
// after its last strong ("@", "/") and weak (other punctuation) break marks.
type wordBreakMarks struct{ strong, weak int }

// note records that the grapheme ending at offset ends with r.
func (m *wordBreakMarks) note(r rune, offset int) {
	switch r {
	case '@', '/':
		m.strong = offset
	case '.', '-', '_', '?', '&', '=', '#', '\\':
		m.weak = offset
	}
}

// best is where a word that doesn't fit should break: after its last
// strong mark, else its last weak one; start when it has neither past the
// line's first character, so a mark never leaves a line of itself alone
// ("@" / "handle…").
func (m wordBreakMarks) best(start int) int {
	if m.strong > start+1 {
		return m.strong
	}
	if m.weak > start+1 {
		return m.weak
	}
	return start
}
