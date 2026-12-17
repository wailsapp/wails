package skia

import "testing"

func TestWindowsProfileSurvivesSibling(t *testing.T) {
	s := profileTestSurface(t, 32, 32, "")
	if s.Profile() != ChromiumWindows {
		t.Fatalf("default Windows surface is labelled %q", s.Profile())
	}
	layer, err := s.NewSibling(32, 32)
	if err != nil {
		t.Fatal(err)
	}
	defer layer.Close()
	if layer.Profile() != ChromiumWindows {
		t.Fatalf("sibling lost its Windows profile: %q", layer.Profile())
	}
}
