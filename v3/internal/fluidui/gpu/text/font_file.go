// Copyright 2026 The fluidui Authors
// SPDX-License-Identifier: Apache-2.0

package text

import (
	"fmt"
	"os"

	"github.com/wailsapp/wails/v3/internal/fluidui/typesetting/font"
	"github.com/wailsapp/wails/v3/internal/fluidui/typesetting/font/opentype"
)

// readFontAt opens the font file for one lazy glyph read and closes it again,
// so idle fonts never keep file handles (or file locks on Windows) open.
func readFontAt(path string, p []byte, off int64) (int, error) {
	file, err := os.Open(path)
	if err != nil {
		return 0, err
	}
	defer file.Close()
	return file.ReadAt(p, off)
}

// NewFontAtPath parses the selected face of a font file. Non-variable glyf
// fonts decode glyph outlines on demand, so unused glyphs cost no heap memory.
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
	readAt := func(p []byte, off int64) (int, error) {
		return readFontAt(path, p, off)
	}
	return font.NewFontLazy(loaders[index], readAt)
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
