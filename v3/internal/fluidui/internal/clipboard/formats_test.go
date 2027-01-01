package clipboard

import (
	"bytes"
	"testing"
)

func TestWindowsHTMLClipboardOffsets(t *testing.T) {
	want := []byte("<h2>雪🙂</h2><p><b>formatted</b></p>")
	got, err := unwrapWindowsHTML(windowsHTML(want))
	if err != nil || !bytes.Equal(got, want) {
		t.Fatalf("roundtrip %q: %v", got, err)
	}
	for _, invalid := range []string{"", "StartFragment:-1\nEndFragment:3\n", "StartFragment:30\nEndFragment:9\n", "StartFragment:0\nEndFragment:99999999\n"} {
		if _, err := unwrapWindowsHTML([]byte(invalid)); err == nil {
			t.Fatalf("accepted invalid offsets %q", invalid)
		}
	}
}
