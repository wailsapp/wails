// Copyright 2016 The Chromium Authors. Portions adapted from Chromium's
// backspace_state_machine.cc; BSD licence in scripts/Chromium-LICENSE.
// Source: https://github.com/chromium/chromium/blob/2a22940a3d54c5aff38e996e4bce97dc4b1a3e02/third_party/blink/renderer/core/editing/state_machines/backspace_state_machine.cc

package fluidui

import "unicode"

//go:generate python3 ../../internal/fluidui/scripts/generate-text-unicode.py

func textBackspaceRange(w *Widget) (start, end int) {
	end = w.cursor
	if w.Kind == InputOTPKind {
		return max(0, end-1), end
	}
	// Browser editing resolves an interior programmatic caret to the trailing
	// grapheme edge before Backspace. Explicit nonempty selections stay exact.
	end = textCaretStop(w, end, true)
	return backwardDeletionStart(textBoundariesFor(w).runes, end), end
}

// backwardDeletionStart follows Chromium's backward-deletion policy, which
// differs from grapheme navigation: accents/Indic components delete separately,
// while emoji, flags, variation sequences and CRLF have contextual rules.
// It accepts rune offsets; malformed UTF-8 has already become replacement runes.
func backwardDeletionStart(text []rune, end int) int {
	if end == 0 {
		return 0
	}
	start := end - 1
	ch := text[start]
	switch {
	case ch == '\n':
		if start > 0 && text[start-1] == '\r' {
			start--
		}
	case unicode.Is(unicode.Variation_Selector, ch):
		base, join := backwardVariationStart(text, start)
		if join {
			return backwardJoinedEmojiStart(text, base)
		}
		return base
	case isRegionalIndicator(ch):
		count := 1
		for i := start - 1; i >= 0 && isRegionalIndicator(text[i]); i-- {
			count++
		}
		return end - 1 - (1 - count%2)
	case isEmojiModifier(ch):
		base, join := backwardModifierStart(text, start)
		if join {
			return backwardJoinedEmojiStart(text, base)
		}
		return base
	case unicode.Is(textEmojiJoinerBase, ch):
		return backwardJoinedEmojiStart(text, start)
	case ch == '\u20e3': // Combining enclosing keycap.
		base := start - 1
		if base >= 0 && unicode.Is(unicode.Variation_Selector, text[base]) {
			base--
		}
		if base >= 0 && (text[base] >= '0' && text[base] <= '9' || text[base] == '#' || text[base] == '*') {
			return base
		}
	case ch == '\U000e007f': // Cancel tag terminates an emoji tag sequence.
		return backwardTagStart(text, start)
	}
	return start
}

func isRegionalIndicator(ch rune) bool { return ch >= 0x1f1e6 && ch <= 0x1f1ff }
func isEmojiModifier(ch rune) bool     { return ch >= 0x1f3fb && ch <= 0x1f3ff }

func isEmojiTagCharacter(ch rune) bool {
	return ch >= 0xe0030 && ch <= 0xe0039 || ch >= 0xe0061 && ch <= 0xe007a
}

// The optional variation selector only joins the deletion if its preceding base
// is valid. Chromium stops a modifier sequence with a selector at that base.
func backwardModifierStart(text []rune, start int) (int, bool) {
	base := start - 1
	selector := base >= 0 && unicode.Is(unicode.Variation_Selector, text[base])
	if selector {
		base--
	}
	if base >= 0 && unicode.Is(textEmojiModifierBase, text[base]) {
		return base, !selector
	}
	return start, false
}

func backwardVariationStart(text []rune, start int) (int, bool) {
	base := start - 1
	if base < 0 {
		return start, false
	}
	if unicode.Is(textEmojiJoinerBase, text[base]) {
		return base, true
	}
	if !unicode.Is(unicode.Variation_Selector, text[base]) && !unicode.Is(textNonzeroCombiningClass, text[base]) {
		return base, false
	}
	return start, false
}

func backwardJoinedEmojiStart(text []rune, start int) int {
	for start >= 2 && text[start-1] == '\u200d' {
		base := start - 2
		if unicode.Is(textEmojiJoinerBase, text[base]) {
			start = base
			if isEmojiModifier(text[base]) {
				var join bool
				start, join = backwardModifierStart(text, base)
				if !join {
					return start
				}
			}
		} else if unicode.Is(unicode.Variation_Selector, text[base]) && base > 0 && unicode.Is(textEmojiJoinerBase, text[base-1]) {
			start = base - 1
		} else {
			break
		}
	}
	return start
}

func backwardTagStart(text []rune, start int) int {
	end := start
	for start > 0 && isEmojiTagCharacter(text[start-1]) {
		start--
	}
	if start == end || start == 0 {
		return start
	}
	base := start - 1
	switch {
	case isEmojiModifier(text[base]):
		start, _ = backwardModifierStart(text, base)
	case unicode.Is(unicode.Variation_Selector, text[base]):
		start, _ = backwardVariationStart(text, base)
	case unicode.Is(textEmojiJoinerBase, text[base]):
		start = base
	}
	return start
}
