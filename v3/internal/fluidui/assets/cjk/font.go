// Package cjk provides an optional, portable CJK fallback. Importing the main
// assets package does not include this larger font in an application's binary.
package cjk

import _ "embed"

// Regular contains unmodified Noto Sans CJK SC Regular 2.004. It includes Han,
// kana and Hangul; shared Han characters use Simplified Chinese glyph forms.
// Applications needing another regional form can supply their own fallback.
// Treat these bytes as immutable. See SOURCE.txt and OFL.txt for provenance.
//
//go:embed NotoSansCJKsc-Regular.otf
var Regular []byte

// License contains the SIL Open Font License distributed with Regular.
//
//go:embed OFL.txt
var License string
