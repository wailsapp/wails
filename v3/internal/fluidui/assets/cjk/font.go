// Package cjk locates an optional, portable CJK fallback font. The font is not
// embedded: it is about 16 MB, so it is fetched on first use from a pinned URL
// and verified against a pinned SHA-256 before use. Importing this package adds
// no font data to an application's binary.
package cjk

import (
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"fmt"
)

// FileName is the cache file name of the font.
const FileName = "NotoSansCJKsc-Regular.otf"

// SHA256 is the hex digest of the unmodified Noto Sans CJK SC Regular 2.004
// font. Every source, including a self-hosted override of URL, must serve
// exactly these bytes.
const SHA256 = "2c76254f6fc379fddfce0a7e84fb5385bb135d3e399294f6eeb6680d0365b74b"

// Size is the font's length in bytes.
const Size = 16437364

// DefaultURL serves the font from the pinned Sans2.004 tag of notofonts/noto-cjk
// through jsDelivr, which sends permissive CORS headers for browsers.
const DefaultURL = "https://cdn.jsdelivr.net/gh/notofonts/noto-cjk@Sans2.004/Sans/OTF/SimplifiedChinese/NotoSansCJKsc-Regular.otf"

// URL is where Fetch and Download get the font. Self-hosters may replace it
// before the first load; the content must still match SHA256. Set it from the
// application's UI goroutine or before starting goroutines that load fonts.
var URL = DefaultURL

// License contains the SIL Open Font License that covers the font.
//
//go:embed OFL.txt
var License string

// Verify reports whether data is exactly the pinned font.
func Verify(data []byte) error {
	sum := sha256.Sum256(data)
	if got := hex.EncodeToString(sum[:]); got != SHA256 {
		return fmt.Errorf("cjk font: SHA-256 mismatch: got %s, want %s", got, SHA256)
	}
	return nil
}
