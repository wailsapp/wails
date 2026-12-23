// Copyright 2026 The fluidui Authors
// SPDX-License-Identifier: Apache-2.0

package font

import (
	"fmt"

	ot "github.com/wailsapp/wails/v3/internal/fluidui/typesetting/font/opentype"
	"github.com/wailsapp/wails/v3/internal/fluidui/typesetting/font/opentype/tables"
)

// MorxError reports a nonfatal error reading or parsing a present morx table.
// It returns nil when the optional table is absent or valid. NewFont retains
// completed chains on a parse error; the diagnostic does not change usability
// of the font's other tables. The stored diagnostic is safe for concurrent use.
func (f *Font) MorxError() error { return f.morxError }

// loadMorx runs only during NewFont, before the immutable Font is published.
func (f *Font) loadMorx(ld *ot.Loader) {
	tag := ot.MustNewTag("morx")
	if !ld.HasTable(tag) {
		return
	}
	raw, err := ld.RawTable(tag)
	if err != nil {
		f.morxError = fmt.Errorf("font: reading morx: %w", err)
		return
	}
	morx, _, err := tables.ParseMorx(raw, f.nGlyphs)
	f.Morx = newMorx(morx)
	if err != nil {
		f.morxError = fmt.Errorf("font: parsing morx: %w", err)
	}
}
