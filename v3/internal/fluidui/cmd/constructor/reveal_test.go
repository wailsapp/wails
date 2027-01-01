package main

import (
	"slices"
	"testing"
)

func TestRevealAsksForTheFileItself(t *testing.T) {
	got := fileManagerRequest("/home/a b/notes.AppImage")
	if !slices.Contains(got, "array:string:file:///home/a%20b/notes.AppImage") {
		t.Fatalf("got %v", got)
	}
}
