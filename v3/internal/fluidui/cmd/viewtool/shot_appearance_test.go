package main

import (
	"testing"
	"testing/fstest"

	"github.com/wailsapp/wails/v3/pkg/fluidui/view"
)

// A shot is the same picture on a light Mac and a dark one.
func TestShotAppearanceDoesNotFollowTheComputer(t *testing.T) {
	files := fstest.MapFS{
		"system.view.json": {Data: []byte(`{"theme":{"family":"borealis","mode":"system"}}`)},
		"unset.view.json":  {Data: []byte(`{}`)},
		"light.view.json":  {Data: []byte(`{"theme":{"mode":"light"}}`)},
		"dark.view.json":   {Data: []byte(`{"theme":{"mode":"dark"}}`)},
	}
	for _, tc := range []struct {
		file string
		dark bool
		want view.Appearance
	}{
		{"system.view.json", false, view.AppearanceLight},
		{"system.view.json", true, view.AppearanceDark},
		{"unset.view.json", false, view.AppearanceLight},
		{"light.view.json", true, view.AppearanceDark},
		{"dark.view.json", false, view.AppearanceDark},
	} {
		got, err := shotAppearance(files, tc.file, tc.dark)
		if err != nil || got != tc.want {
			t.Errorf("%s dark=%v: got %v, %v; want %v", tc.file, tc.dark, got, err, tc.want)
		}
	}
}
