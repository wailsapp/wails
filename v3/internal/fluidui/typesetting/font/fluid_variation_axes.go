// Copyright 2026 The fluidui Authors
// SPDX-License-Identifier: Apache-2.0

package font

import "github.com/wailsapp/wails/v3/internal/fluidui/typesetting/font/opentype/tables"

// AppendVariationAxes appends a copy of the font's variation-axis records to dst,
// in font order. Modifying the returned records does not change the font.
func (f *Font) AppendVariationAxes(dst []tables.VariationAxisRecord) []tables.VariationAxisRecord {
	return append(dst, f.fvar...)
}
