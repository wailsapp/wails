//go:build !production && darwin

package window

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

// TestLiveEveryStyleBecomesWhatItAsked opens each look a window can ask for and reads
// back from AppKit what the window turned into, so that an option cannot be copied
// across and do nothing. What a person would see of them, which AppKit cannot say, is a
// picture: run mixedcheck with MIXEDCHECK=style:NAME in a lab VM.
func TestLiveEveryStyleBecomesWhatItAsked(t *testing.T) {
	binary := buildMixedCheck(t)
	for _, test := range []struct{ style, wants string }{
		{"solid", "class=WebviewWindow mask=15"},
		{"transparent", "layerOpaque=false"},
		{"translucent", "layerOpaque=false"},
		{"liquidglass", "layerOpaque=false"},
		{"frameless", "mask=12"},
		{"rounded", "radius=24"},
		{"hiddeninset", "titlebarClear=true titleVisibility=1"},
		{"hidden", "titlebarClear=true titleVisibility=1"},
		{"dark", "appearance=NSAppearanceNameDarkAqua"},
		{"panel", "class=WebviewPanel"},
		{"floating", "level=3"},
		{"noshadow", "shadow=false"},
	} {
		t.Run(test.style, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
			defer cancel()
			app := exec.CommandContext(ctx, binary)
			app.Env = append(os.Environ(), "MIXEDCHECK=style:"+test.style, "MIXEDCHECK_SECONDS=2")
			output, _ := app.CombinedOutput()
			described := ""
			for line := range strings.Lines(string(output)) {
				if rest, found := strings.CutPrefix(line, "described "); found {
					described = rest
				}
			}
			if !strings.Contains(described, test.wants) {
				t.Fatal(fmt.Sprintf("wanted %s, and the window is: %s\n%s", test.wants, described, output))
			}
		})
	}
}
