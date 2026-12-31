//go:build linux && (cgo || purego || fluidui) && !gtk3 && !android && !server

package wailsui

import "github.com/wailsapp/wails/v3/internal/fluidui/gpu"

// key reports a key to the UI. base is what the same key types with no modifiers
// held, or 0 if that is unknown.
func (s *surface) key(keyval, base, state uint32, down bool) {
	defer s.schedule.wake()
	// GDK's state mask describes the state before this modifier transition.
	// Correct it before synthesizing the shared modifier keys, so releasing
	// right Ctrl/Shift cannot leave the corresponding left key stuck down.
	mask := linuxModifierMask(keyval)
	if down {
		state |= mask
	} else {
		state &^= mask
	}
	// The masks are GDK_SHIFT_MASK, GDK_CONTROL_MASK, GDK_ALT_MASK and GDK_SUPER_MASK.
	for _, modifier := range []struct {
		mask uint32
		key  gpu.Key
	}{
		{1 << 0, gpu.KeyShiftLeft}, {1 << 2, gpu.KeyControlLeft},
		{1 << 3, gpu.KeyAltLeft}, {1 << 26, gpu.KeyMetaLeft},
	} {
		s.input = append(s.input, gpu.HostInput{Kind: "key", Key: int(modifier.key), Down: state&modifier.mask != 0})
	}
	if key, ok := linuxPressedKey(keyvalToLower(keyval), base, state); ok {
		s.input = append(s.input, gpu.HostInput{Kind: "key", Key: int(key), Down: down})
	}
}

// Keys reach the UI whether or not the input method takes them: the host offers
// each to the input method itself, between beginKeyFilter and endKeyFilter. A key
// controller given the input method would never report a key that types a
// character, so Space could not press a button, nor OnKey hear a letter.
type keyFilter struct {
	mark             int
	composed, commit bool
}

// beginKeyFilter is called before the input method is offered a key press.
func (s *surface) beginKeyFilter() {
	s.filter = keyFilter{mark: len(s.input), composed: s.composing}
}

// endKeyFilter is told whether the input method took the press. A press it took
// still reaches the UI when all it did was type at once. One that belongs to a
// composition does not, nor one the input method is still holding: an
// asynchronous method sends that one again if it has no use for it.
func (s *surface) endKeyFilter(keyval, base, state uint32, taken bool) {
	if taken && (s.filter.composed || s.composing || !s.filter.commit) {
		return
	}
	// The key goes ahead of the text it typed, as on the other desktops.
	typed := append([]gpu.HostInput(nil), s.input[s.filter.mark:]...)
	s.input = s.input[:s.filter.mark]
	s.key(keyval, base, state, true)
	s.input = append(s.input, typed...)
}

func linuxModifierMask(keyval uint32) uint32 {
	switch keyval {
	case 0xffe1, 0xffe2:
		return 1 << 0
	case 0xffe3, 0xffe4:
		return 1 << 2
	case 0xffe9, 0xffea:
		return 1 << 3
	case 0xffeb, 0xffec:
		return 1 << 26
	default:
		return 0
	}
}

// linuxPressedKey finds the key behind a keyval. Shift changes what most digit
// and punctuation keys type, so Shift+1 arrives as "!": the key is then the one
// base names, or, where the layout has no unshifted sign of its own for it, the
// key a US layout types that sign with.
func linuxPressedKey(keyval, base, state uint32) (gpu.Key, bool) {
	if key, ok := linuxKey(keyval); ok || state&(1<<0) == 0 {
		return key, ok
	}
	if key, ok := linuxKey(base); ok {
		return key, true
	}
	key, ok := linuxShiftedKeys[keyval]
	return key, ok
}

var linuxShiftedKeys = map[uint32]gpu.Key{
	'!': gpu.KeyDigit1, '@': gpu.KeyDigit2, '#': gpu.KeyDigit3, '$': gpu.KeyDigit4, '%': gpu.KeyDigit5,
	'^': gpu.KeyDigit6, '&': gpu.KeyDigit7, '*': gpu.KeyDigit8, '(': gpu.KeyDigit9, ')': gpu.KeyDigit0,
	'_': gpu.KeyMinus, '{': gpu.KeyBracketLeft, '}': gpu.KeyBracketRight, '|': gpu.KeyBackslash,
	':': gpu.KeySemicolon, '"': gpu.KeyQuote, '~': gpu.KeyBackquote,
	'<': gpu.KeyComma, '>': gpu.KeyPeriod, '?': gpu.KeySlash,
}

func linuxKey(keyval uint32) (gpu.Key, bool) {
	if keyval >= 'a' && keyval <= 'z' {
		return gpu.KeyA + gpu.Key(keyval-'a'), true
	}
	if keyval >= '0' && keyval <= '9' {
		return gpu.KeyDigit0 + gpu.Key(keyval-'0'), true
	}
	if keyval >= 0xffbe && keyval <= 0xffd5 {
		return gpu.KeyF1 + gpu.Key(keyval-0xffbe), true
	}
	key, ok := linuxKeys[keyval]
	return key, ok
}

var linuxKeys = map[uint32]gpu.Key{
	0xff08: gpu.KeyBackspace, 0xff09: gpu.KeyTab, 0xfe20: gpu.KeyTab, 0xff0d: gpu.KeyEnter, 0xff1b: gpu.KeyEscape,
	0xff50: gpu.KeyHome, 0xff51: gpu.KeyArrowLeft, 0xff52: gpu.KeyArrowUp, 0xff53: gpu.KeyArrowRight, 0xff54: gpu.KeyArrowDown,
	0xff55: gpu.KeyPageUp, 0xff56: gpu.KeyPageDown, 0xff57: gpu.KeyEnd, 0xff63: gpu.KeyInsert, 0xffff: gpu.KeyDelete,
	0xffe1: gpu.KeyShiftLeft, 0xffe2: gpu.KeyShiftRight, 0xffe3: gpu.KeyControlLeft, 0xffe4: gpu.KeyControlRight,
	0xffe9: gpu.KeyAltLeft, 0xffea: gpu.KeyAltRight, 0xffeb: gpu.KeyMetaLeft, 0xffec: gpu.KeyMetaRight,
	' ': gpu.KeySpace, '-': gpu.KeyMinus, '=': gpu.KeyEqual, '+': gpu.KeyEqual, '[': gpu.KeyBracketLeft, ']': gpu.KeyBracketRight,
	'\\': gpu.KeyBackslash, ';': gpu.KeySemicolon, '\'': gpu.KeyQuote, '`': gpu.KeyBackquote,
	',': gpu.KeyComma, '.': gpu.KeyPeriod, '/': gpu.KeySlash,
	0xff8d: gpu.KeyNumpadEnter, 0xffaa: gpu.KeyNumpadMultiply, 0xffab: gpu.KeyNumpadAdd, 0xffad: gpu.KeyNumpadSubtract,
	0xffae: gpu.KeyNumpadDecimal, 0xffaf: gpu.KeyNumpadDivide,
	0xffb0: gpu.KeyNumpad0, 0xffb1: gpu.KeyNumpad1, 0xffb2: gpu.KeyNumpad2, 0xffb3: gpu.KeyNumpad3, 0xffb4: gpu.KeyNumpad4,
	0xffb5: gpu.KeyNumpad5, 0xffb6: gpu.KeyNumpad6, 0xffb7: gpu.KeyNumpad7, 0xffb8: gpu.KeyNumpad8, 0xffb9: gpu.KeyNumpad9,
}
