package componentref

import (
	"os/exec"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// TestEveryPictureCanBeOpened builds each page's example as the picture does, mounts
// it where it is mounted, and puts it in the state the picture shows: an example whose
// control has lost the ID its Mount or Open names leaves the reference without its
// pictures.
func TestEveryPictureCanBeOpened(t *testing.T) {
	for _, entry := range Entries() {
		t.Run(entry.ID, func(t *testing.T) {
			if entry.ID == "video" {
				// It plays a YouTube address, through yt-dlp and the network.
				if _, err := exec.LookPath("yt-dlp"); err != nil || testing.Short() {
					t.Skip("the video example needs yt-dlp and the network")
				}
			}
			u := fluidui.NewUI()
			width := entry.Width
			if width == 0 {
				width = 600
			}
			example := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Grow: 1}).ID("example-host")
			if entry.Mount == nil {
				example = entry.Example()
			}
			root := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Width: fluidui.Px(width)}, example).ID("reference-page")
			if err := u.AddTree(root); err != nil {
				t.Fatal(err)
			}
			if entry.Mount != nil {
				if err := entry.Mount(u, "example-host"); err != nil {
					t.Fatalf("mount: %v", err)
				}
			}
			if err := u.Layout(fluidui.Rect{W: width, H: 2000}); err != nil {
				t.Fatal(err)
			}
			if entry.Open == nil {
				return
			}
			if err := entry.Open(u); err != nil {
				t.Fatalf("open: %v", err)
			}
		})
	}
}
