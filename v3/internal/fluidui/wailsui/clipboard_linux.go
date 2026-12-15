//go:build linux && (cgo || purego || fluidui) && !gtk3 && !android && !server && !gpuview

package wailsui

import (
	"fmt"
	"log"
	"strings"
)

// clipboardReads holds the reads in progress. It belongs to the GTK main thread, and it
// is here rather than on the surface as a read can outlive a window.
var (
	clipboardReads    = map[uintptr]func(string, []byte, error){}
	lastClipboardRead uintptr
)

func readClipboard(start func(id uintptr), done func(string, []byte, error)) {
	lastClipboardRead++
	id := lastClipboardRead
	clipboardReads[id] = func(format string, data []byte, err error) {
		if err != nil {
			log.Printf("clipboard: %v", err)
		}
		done(format, data, err)
	}
	start(id)
}

// finishClipboardRead reports a read the host started, once.
func finishClipboardRead(id uintptr, mime string, data []byte, message string, failed bool) {
	done := clipboardReads[id]
	delete(clipboardReads, id)
	switch {
	case done == nil:
	case failed:
		done("", nil, fmt.Errorf("GTK clipboard: %s", message))
	default:
		done(mime, data, nil)
	}
}

// ReadTextAsync implements fluidui.AsyncClipboard. See clipboard_linux.c for why it is the way
// to read here: a read that waits inside a frame cannot finish on X11.
func (s *surface) ReadTextAsync(done func(string, error)) {
	readClipboard(s.native.readText,
		func(_ string, data []byte, err error) { done(string(data), err) })
}

// ReadFormatsAsync implements fluidui.AsyncRichClipboard.
func (s *surface) ReadFormatsAsync(preferred []string, done func(string, []byte, error)) {
	if len(preferred) == 0 {
		done("", nil, nil)
		return
	}
	for _, name := range preferred {
		if strings.ContainsAny(name, "\x00\n\r") {
			done("", nil, fmt.Errorf("invalid clipboard format"))
			return
		}
	}
	names := strings.Join(preferred, "\n")
	readClipboard(func(id uintptr) { s.native.readFormats(id, names) }, done)
}

// waitForClipboard runs a read to its end for a caller that cannot be told later. The
// read's own deadline bounds the wait.
func (s *surface) waitForClipboard(read func(finished func())) error {
	waitClipboard(read)
	// Another area's toolkit render callback can bind its FBO even when our
	// global reentry guard skips drawing. Restore this area's attachment and
	// invalidate cached GL bindings before the suspended game update resumes.
	if s.renderer != nil {
		return s.restoreGraphicsState()
	}
	return nil
}

func (s *surface) ReadText() (text string, err error) {
	if restore := s.waitForClipboard(func(finished func()) {
		s.ReadTextAsync(func(value string, failure error) {
			text, err = value, failure
			finished()
		})
	}); restore != nil {
		return "", restore
	}
	return text, err
}

func (s *surface) ReadFormats(preferred []string) (format string, data []byte, err error) {
	if restore := s.waitForClipboard(func(finished func()) {
		s.ReadFormatsAsync(preferred, func(name string, value []byte, failure error) {
			format, data, err = name, value, failure
			finished()
		})
	}); restore != nil {
		return "", nil, restore
	}
	return format, data, err
}

func (s *surface) WriteFormats(formats map[string][]byte) error {
	// Validate everything before replacing the current clipboard owner.
	for name, data := range formats {
		if strings.ContainsAny(name, "\x00\n\r") || len(data) > 32<<20 {
			return fmt.Errorf("invalid clipboard format or oversized payload")
		}
	}
	if !s.native.writeFormats(formats) {
		return fmt.Errorf("GTK clipboard unavailable")
	}
	return nil
}
