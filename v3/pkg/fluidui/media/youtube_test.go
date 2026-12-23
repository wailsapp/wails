package media

import (
	"errors"
	"net/url"
	"testing"
)

func TestYouTubeAddressesResolveToTheirStream(t *testing.T) {
	asked := ""
	resolve := resolveYouTube
	resolveYouTube = func(page string) (string, error) { asked = page; return "https://stream.example/master.m3u8", nil }
	defer func() { resolveYouTube = resolve }()
	for _, page := range []string{
		"https://www.youtube.com/watch?v=873g5wS7ltM",
		"https://youtu.be/873g5wS7ltM",
		"https://m.youtube.com/watch?v=873g5wS7ltM",
	} {
		got, err := sourceURL(page)
		if err != nil || got != "https://stream.example/master.m3u8" || asked != page {
			t.Errorf("%s: got %q, %v (asked for %q)", page, got, err, asked)
		}
	}
	asked = ""
	if got, err := sourceURL("https://example.com/youtube.com/video.mp4"); err != nil || got != "https://example.com/youtube.com/video.mp4" || asked != "" {
		t.Errorf("an ordinary address was resolved: %q %v", got, err)
	}
}

func TestAYouTubeAddressWithoutYtDlpSaysWhatIsMissing(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	if _, err := resolveYouTube("https://www.youtube.com/watch?v=873g5wS7ltM"); !errors.Is(err, ErrNoYouTube) {
		t.Fatalf("got %v, want ErrNoYouTube", err)
	}
	u, _ := url.Parse("https://www.youtube-nocookie.com/embed/x")
	if !isYouTube(u) {
		t.Fatal("an embed address is YouTube")
	}
}
