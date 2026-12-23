package media

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"os/exec"
	"strings"
	"time"
)

// A YouTube address is a page, not a video. It plays through yt-dlp, which
// reads the page and finds its stream. YouTube serves picture and sound apart;
// the one address that carries both is the video's HLS playlist, which
// GStreamer and AVFoundation play, choosing the quality as they go. An older
// video may also have a single file with both, which is used when there is no
// playlist.

// ErrNoYouTube is returned for a YouTube address when yt-dlp is not installed.
var ErrNoYouTube = errors.New("playing a YouTube address needs yt-dlp on PATH: see https://github.com/yt-dlp/yt-dlp")

var youTubeHosts = map[string]bool{
	"youtube.com": true, "www.youtube.com": true, "m.youtube.com": true, "music.youtube.com": true,
	"youtu.be": true, "www.youtube-nocookie.com": true, "youtube-nocookie.com": true,
}

func isYouTube(u *url.URL) bool { return youTubeHosts[strings.ToLower(u.Hostname())] }

// resolveYouTube finds the stream behind a YouTube page. It is a variable so
// tests can stand in for yt-dlp.
var resolveYouTube = func(page string) (string, error) {
	ytdlp, err := exec.LookPath("yt-dlp")
	if err != nil {
		return "", ErrNoYouTube
	}
	var failure error
	for _, args := range [][]string{
		{"--format", "bv*[protocol^=m3u8]/b[protocol^=m3u8]", "--print", "manifest_url"},
		{"--format", "b[vcodec!=none][acodec!=none]", "--get-url"},
	} {
		ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
		command := append([]string{"--quiet", "--no-warnings", "--no-playlist"}, args...)
		out, err := exec.CommandContext(ctx, ytdlp, append(command, "--", page)...).Output()
		cancel()
		if err != nil {
			failure = err
			continue
		}
		if stream := strings.TrimSpace(strings.SplitN(string(out), "\n", 2)[0]); strings.HasPrefix(stream, "https://") {
			return stream, nil
		}
	}
	return "", fmt.Errorf("yt-dlp found no stream for %s: %v", page, failure)
}
