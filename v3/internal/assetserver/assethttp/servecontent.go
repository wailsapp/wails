package assethttp

import (
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"
)

// TimeFormat is the time format to use when generating HTTP header timestamps.
const TimeFormat = "Mon, 02 Jan 2006 15:04:05 GMT"

var timeFormats = []string{
	TimeFormat,
	time.RFC850,
	time.ANSIC,
}

func parseTime(text string) (t time.Time, err error) {
	for _, layout := range timeFormats {
		t, err = time.Parse(layout, text)
		if err == nil {
			return
		}
	}
	return
}

var unixEpochTime = time.Unix(0, 0)

func isZeroTime(t time.Time) bool {
	return t.IsZero() || t.Equal(unixEpochTime)
}

type httpRange struct {
	start, length int64
}

func (r httpRange) contentRange(size int64) string {
	return fmt.Sprintf("bytes %d-%d/%d", r.start, r.start+r.length-1, size)
}

var errNoOverlap = errors.New("invalid range: failed to overlap")

func parseRange(s string, size int64) ([]httpRange, error) {
	if s == "" {
		return nil, nil
	}
	const b = "bytes="
	if !strings.HasPrefix(s, b) {
		return nil, errors.New("invalid range")
	}
	var ranges []httpRange
	noOverlap := false
	for ra := range strings.SplitSeq(s[len(b):], ",") {
		ra = strings.TrimSpace(ra)
		if ra == "" {
			continue
		}
		start, end, ok := strings.Cut(ra, "-")
		if !ok {
			return nil, errors.New("invalid range")
		}
		start, end = strings.TrimSpace(start), strings.TrimSpace(end)
		var r httpRange
		if start == "" {
			if end == "" || end[0] == '-' {
				return nil, errors.New("invalid range")
			}
			i, err := strconv.ParseInt(end, 10, 64)
			if i < 0 || err != nil {
				return nil, errors.New("invalid range")
			}
			if i > size {
				i = size
			}
			r.start = size - i
			r.length = size - r.start
		} else {
			i, err := strconv.ParseInt(start, 10, 64)
			if err != nil || i < 0 {
				return nil, errors.New("invalid range")
			}
			if i >= size {
				noOverlap = true
				continue
			}
			r.start = i
			if end == "" {
				r.length = size - r.start
			} else {
				i, err := strconv.ParseInt(end, 10, 64)
				if err != nil || r.start > i {
					return nil, errors.New("invalid range")
				}
				if i >= size {
					i = size - 1
				}
				r.length = i - r.start + 1
			}
		}
		ranges = append(ranges, r)
	}
	if noOverlap && len(ranges) == 0 {
		return nil, errNoOverlap
	}
	return ranges, nil
}

// ServeContent replies to the request using the content in the provided ReadSeeker.
// It supports Last-Modified / If-Modified-Since conditional requests, HEAD requests,
// and single byte Range requests for media seeking.
func ServeContent(w ResponseWriter, req *Request, _ string, modtime time.Time, content io.ReadSeeker) {
	if !isZeroTime(modtime) {
		w.Header().Set("Last-Modified", modtime.UTC().Format(TimeFormat))
	}

	if checkIfModifiedSince(req, modtime) {
		h := w.Header()
		h.Del("Content-Type")
		h.Del("Content-Length")
		h.Del("Content-Encoding")
		w.WriteHeader(StatusNotModified)
		return
	}

	size, err := content.Seek(0, io.SeekEnd)
	if err != nil {
		Error(w, "seeker can't seek", StatusInternalServerError)
		return
	}
	if _, err := content.Seek(0, io.SeekStart); err != nil {
		Error(w, "seeker can't seek", StatusInternalServerError)
		return
	}

	// Detect Content-Type if not already set.
	if _, haveType := w.Header()["Content-Type"]; !haveType {
		var buf [512]byte
		n, _ := io.ReadFull(content, buf[:])
		w.Header().Set("Content-Type", DetectContentType(buf[:n]))
		if _, err := content.Seek(0, io.SeekStart); err != nil {
			Error(w, "seeker can't seek", StatusInternalServerError)
			return
		}
	}

	code := StatusOK
	sendSize := size
	var sendContent io.Reader = content

	rangeReq := req.Header.Get("Range")
	if rangeReq != "" && size > 0 {
		ranges, err := parseRange(rangeReq, size)
		if err != nil {
			if errors.Is(err, errNoOverlap) {
				w.Header().Set("Content-Range", fmt.Sprintf("bytes */%d", size))
			}
			Error(w, err.Error(), StatusRequestedRangeNotSatisfiable)
			return
		}
		if len(ranges) == 1 {
			ra := ranges[0]
			if _, err := content.Seek(ra.start, io.SeekStart); err != nil {
				Error(w, err.Error(), StatusRequestedRangeNotSatisfiable)
				return
			}
			sendSize = ra.length
			code = StatusPartialContent
			w.Header().Set("Content-Range", ra.contentRange(size))
			sendContent = io.LimitReader(content, sendSize)
		}
	}

	w.Header().Set("Accept-Ranges", "bytes")
	if w.Header().Get("Content-Encoding") == "" {
		w.Header().Set("Content-Length", strconv.FormatInt(sendSize, 10))
	}
	w.WriteHeader(code)

	if req.Method != MethodHead {
		_, _ = io.CopyN(w, sendContent, sendSize)
	}
}

func checkIfModifiedSince(r *Request, modtime time.Time) bool {
	if r.Method != MethodGet && r.Method != MethodHead {
		return false
	}
	ims := r.Header.Get("If-Modified-Since")
	if ims == "" || isZeroTime(modtime) {
		return false
	}
	t, err := parseTime(ims)
	if err != nil {
		return false
	}
	// Truncate modtime to seconds as HTTP dates only have second precision.
	return modtime.Truncate(time.Second).Compare(t) <= 0
}
