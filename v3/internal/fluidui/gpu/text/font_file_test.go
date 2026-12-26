// Copyright 2026 The fluidui Authors
// SPDX-License-Identifier: Apache-2.0

package text_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/text"
)

func TestFontAtPathSnapshotSurvivesReplacementAndChdir(t *testing.T) {
	data, err := os.ReadFile("testdata/Roboto-Regular.ttf")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "font.ttf")
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}

	t.Chdir(dir)
	src, err := text.NewGoTextFaceSourceAtPath("font.ttf", 0)
	if err != nil {
		t.Fatal(err)
	}

	// A later working-directory change plus replacing the file must not affect
	// glyph decoding: the font owns its glyf snapshot.
	t.Chdir(t.TempDir())
	if err := os.WriteFile(path, []byte("replaced"), 0o644); err != nil {
		t.Fatal(err)
	}

	face := &text.GoTextFace{Source: src, Size: 24}
	for _, glyph := range text.AppendLazyGlyphs(nil, "Hello", face, nil) {
		if glyph.ImageBounds.Empty() {
			t.Fatal("glyph has empty bounds after source file was replaced")
		}
	}
}
