package constructor

import (
	"image/color"
	"testing"
)

func TestTheWordmarkDrawsItselfAndStops(t *testing.T) {
	letters, guides, err := parseWordmark()
	if err != nil {
		t.Fatal(err)
	}
	if len(letters) != wordmarkLetterCount || len(guides) == 0 {
		t.Fatalf("%d letters and %d guides", len(letters), len(guides))
	}
	if _, err := buildWordmark(160, 30, true, color.NRGBA{R: 255, G: 255, B: 255, A: 255}); err != nil {
		t.Fatal(err)
	}
	last := wordmarkLetterCount - 1
	if wordmarkTrace(0, 0) != 0 || wordmarkFill(last, 0) != 0 {
		t.Fatal("it starts part way")
	}
	if wordmarkTrace(last, logoDone) != 1 || wordmarkFill(last, logoDone) < .999 {
		t.Fatalf("the last letter ends at %v traced and %v filled", wordmarkTrace(last, logoDone), wordmarkFill(last, logoDone))
	}
	if wordmarkGuidesShown(logoDone) > .001 {
		t.Fatalf("the guides are still at %v", wordmarkGuidesShown(logoDone))
	}
}
