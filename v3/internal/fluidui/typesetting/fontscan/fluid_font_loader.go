// Copyright 2026 The fluidui Authors
// SPDX-License-Identifier: Apache-2.0

package fontscan

import (
	"fmt"

	"github.com/wailsapp/wails/v3/internal/fluidui/typesetting/font"
)

// NewFontMapWithFontLoader creates a font map with an optional loader for
// uncached system font locations. A nil loader uses the ordinary disk loader.
// The loader must return an initialized, immutable Font; each map creates its
// own mutable Face. Sharing a loader across maps requires a thread-safe loader.
// Font matching, manually added faces, and per-map caches retain their behavior.
func NewFontMapWithFontLoader(logger Logger, loader func(Location) (*font.Font, error)) *FontMap {
	fm := NewFontMap(logger)
	fm.loadParsedFont = loader
	return fm
}

func (fm *FontMap) loadParsedFace(fp Footprint) (*font.Face, error) {
	if fm.loadParsedFont == nil {
		return fp.loadFromDisk()
	}
	parsed, err := fm.loadParsedFont(fp.Location)
	if err != nil {
		return nil, err
	}
	if parsed == nil {
		return nil, fmt.Errorf("fontscan: font loader returned nil for %q (index %d, instance %d)",
			fp.Location.File, fp.Location.Index, fp.Location.Instance)
	}
	return font.NewFace(parsed), nil
}
