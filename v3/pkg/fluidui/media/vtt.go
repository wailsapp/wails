package media

import (
	"bufio"
	"errors"
	"fmt"
	"html"
	"io"
	"strconv"
	"strings"
	"time"
)

// Cue contains plain text and a half-open presentation interval. Captions and
// chapter navigation share this format; decoding and HTML are not involved.
type Cue struct {
	Start, End time.Duration
	Text       string
}

// ParseWebVTT reads plain-text WebVTT captions/chapters, capped at 1 MiB.
// Cue positioning, regions and styles are ignored; inline markup becomes text.
func ParseWebVTT(r io.Reader) ([]Cue, error) {
	data, err := io.ReadAll(io.LimitReader(r, 1<<20+1))
	if err != nil {
		return nil, err
	}
	if len(data) > 1<<20 {
		return nil, errors.New("WebVTT exceeds 1 MiB")
	}
	scanner := bufio.NewScanner(strings.NewReader(strings.ReplaceAll(string(data), "\r\n", "\n")))
	scanner.Buffer(make([]byte, 4096), 1<<20)
	if !scanner.Scan() {
		return nil, errors.New("missing WEBVTT header")
	}
	header := strings.TrimPrefix(scanner.Text(), "\ufeff")
	if header != "WEBVTT" && !strings.HasPrefix(header, "WEBVTT ") && !strings.HasPrefix(header, "WEBVTT\t") {
		return nil, errors.New("missing WEBVTT header")
	}
	var cues []Cue
	var block []string
	inHeader := true
	flush := func() error {
		if len(block) == 0 {
			return nil
		}
		defer func() { block = nil }()
		if block[0] == "NOTE" || strings.HasPrefix(block[0], "NOTE ") || block[0] == "STYLE" || block[0] == "REGION" {
			return nil
		}
		line := 0
		if !strings.Contains(block[0], "-->") {
			line++
		}
		if line >= len(block) {
			return errors.New("WebVTT cue has no timing")
		}
		timing := strings.Fields(block[line])
		if len(timing) < 3 || timing[1] != "-->" {
			return errors.New("invalid WebVTT timing")
		}
		start, err := cueTime(timing[0])
		if err != nil {
			return err
		}
		end, err := cueTime(timing[2])
		if err != nil {
			return err
		}
		if end <= start {
			return errors.New("WebVTT cue must end after it starts")
		}
		cues = append(cues, Cue{Start: start, End: end, Text: cueText(strings.Join(block[line+1:], "\n"))})
		return nil
	}
	for scanner.Scan() {
		line := scanner.Text()
		if strings.TrimSpace(line) == "" {
			if inHeader {
				inHeader = false
				continue
			}
			if err := flush(); err != nil {
				return nil, err
			}
		} else if !inHeader {
			block = append(block, line)
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	if err := flush(); err != nil {
		return nil, err
	}
	return cues, nil
}
func cueTime(text string) (time.Duration, error) {
	parts := strings.Split(text, ":")
	if len(parts) != 2 && len(parts) != 3 {
		return 0, fmt.Errorf("invalid WebVTT timestamp %q", text)
	}
	seconds := strings.Split(parts[len(parts)-1], ".")
	if len(seconds) != 2 || len(seconds[0]) != 2 || len(seconds[1]) != 3 {
		return 0, fmt.Errorf("invalid WebVTT timestamp %q", text)
	}
	values := append(append([]string{}, parts[:len(parts)-1]...), seconds...)
	var n []int64
	for _, part := range values {
		for _, r := range part {
			if r < '0' || r > '9' {
				return 0, fmt.Errorf("invalid WebVTT timestamp %q", text)
			}
		}
		v, err := strconv.ParseInt(part, 10, 64)
		if err != nil {
			return 0, err
		}
		n = append(n, v)
	}
	if len(n) == 3 {
		n = append([]int64{0}, n...)
	}
	if n[0] > 100000 || n[1] >= 60 || n[2] >= 60 {
		return 0, fmt.Errorf("invalid WebVTT timestamp %q", text)
	}
	return time.Duration(((n[0]*60+n[1])*60+n[2])*1000+n[3]) * time.Millisecond, nil
}
func cueText(text string) string {
	var out strings.Builder
	inTag := false
	for _, r := range text {
		if r == '<' {
			inTag = true
			continue
		}
		if r == '>' && inTag {
			inTag = false
			continue
		}
		if !inTag {
			out.WriteRune(r)
		}
	}
	return html.UnescapeString(out.String())
}
