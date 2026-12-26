// Copyright 2026 The fluidui Authors
// SPDX-License-Identifier: Apache-2.0

package text

import (
	"fmt"
	"os"

	"github.com/wailsapp/wails/v3/internal/fluidui/typesetting/font"
	"github.com/wailsapp/wails/v3/internal/fluidui/typesetting/font/opentype"
)

// NewFontAtPath parses the selected face of a font file. Non-variable glyf
// fonts keep an owned snapshot of the glyf table and decode glyph outlines on
// demand, so unused glyphs cost no heap memory. The file is read completely
// before NewFontAtPath returns and is never reopened, so later working
// directory changes or file replacement cannot affect glyph lookups.
func NewFontAtPath(path string, index int) (*font.Font, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	loaders, err := opentype.NewLoaders(file)
	if err != nil {
		return nil, err
	}
	if index < 0 || index >= len(loaders) {
		return nil, fmt.Errorf("text: font collection index %d outside %d faces", index, len(loaders))
	}
	return font.NewFontLazy(loaders[index])
}

// NewGoTextFaceSourceAtPath loads the selected face of a font file with lazy
// glyph decoding.
func NewGoTextFaceSourceAtPath(path string, index int) (*GoTextFaceSource, error) {
	parsed, err := NewFontAtPath(path, index)
	if err != nil {
		return nil, err
	}
	return NewGoTextFaceSourceFromFont(parsed)
}
