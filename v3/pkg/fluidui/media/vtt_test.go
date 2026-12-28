package media

import (
	"strings"
	"testing"
	"time"
)

func TestWebVTTCaptionsAndChapters(t *testing.T) {
	cues, err := ParseWebVTT(strings.NewReader("\ufeffWEBVTT\r\n\r\nNOTE comment\r\nignored\r\n\r\nfirst\r\n00:01.250 --> 00:03.500 align:start\r\n<v Lea>Hello <b>world</b> &amp; all\r\nsecond line\r\n\r\n00:00:03.500 --> 00:01:01.000\r\nNext chapter\r\n"))
	if err != nil {
		t.Fatal(err)
	}
	if len(cues) != 2 || cues[0].Start != 1250*time.Millisecond || cues[0].End != 3500*time.Millisecond || cues[0].Text != "Hello world & all\nsecond line" || cues[1].End != 61*time.Second {
		t.Fatal(cues)
	}
}
func TestWebVTTRejectsBadTimingAndOversize(t *testing.T) {
	for _, text := range []string{"", "no header", "WEBVTT\n\n00:03.000 --> 00:01.000\nreverse", "WEBVTT\n\n00:61.000 --> 01:05.000\nseconds", "WEBVTT\n\n00:00.000 --> 99:99:99.999\noverflow", "WEBVTT\n\nmissing timing", "WEBVTT\n\n" + strings.Repeat("x", 1<<20)} {
		if _, err := ParseWebVTT(strings.NewReader(text)); err == nil {
			t.Fatal("accepted malformed WebVTT")
		}
	}
}
