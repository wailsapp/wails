//go:build cef && !server

package application

import (
	"bytes"
	"context"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"sync"
)

// This file holds the part of a request that does not talk to C: what the
// handler writes, what the browser has read of it, and what happens when either
// side stops first. The handler runs on its own goroutine, and CEF asks for the
// response on threads of its own, so everything below can be called at the same
// time.

const (
	// cefResponseBuffer is how much of a body waits in memory for the browser.
	// A handler that gets further ahead than this is held up.
	cefResponseBuffer = 1 << 20

	// cefPageSearch is how much of an HTML page is held back to look for the
	// place where the bridge goes.
	cefPageSearch = 64 << 10
)

// What read returns besides a number of bytes. The C side has the same
// constants, in cef_shim_scheme.c.
const (
	cefReadEnd     = 0
	cefReadPending = -1
	cefReadFailed  = -2
)

// cefCallback is a CEF callback that waits for the handler. Exactly one of the
// two methods is called, once. Neither is called with the writer's lock held.
type cefCallback interface {
	// done tells CEF to go on. For a read, n is the number of bytes in its
	// buffer, and 0 the end of the body.
	done(n int)
	// drop gives the callback back unused, because the request was cancelled.
	drop()
}

// cefResponseWriter carries a handler's output to the browser, so a request the
// browser made can be answered from inside this process rather than over a
// socket. Deliberately kept out of the file that talks to C: that one cannot
// compile without cgo, and the bridge needs this type on every platform.
type cefResponseWriter struct {
	header http.Header // the handler's, until the response is committed
	isHead bool        // answers a HEAD request, which has no body

	mu     sync.Mutex
	space  *sync.Cond // the browser has read, or has gone
	status int
	// holding is set while an HTML page waits for the bridge to be put in it.
	holding bool
	body    []byte // what the browser has not read yet is body[read:]
	read    int

	// The response is committed when its status and headers can no longer
	// change: at the first byte, at a Flush, or when the handler returns.
	committed bool
	sent      http.Header
	length    int64

	finished  bool
	cancelled bool
	cancel    context.CancelFunc

	opening cefCallback // waits for the response to be committed
	reading cefCallback // waits for data in into
	into    []byte
}

// newCefResponseWriter makes the writer for one request. opening runs when the
// browser can ask for the status and headers; it can be nil.
func newCefResponseWriter(method string, opening cefCallback) *cefResponseWriter {
	w := &cefResponseWriter{header: http.Header{}, isHead: method == http.MethodHead, opening: opening}
	w.space = sync.NewCond(&w.mu)
	return w
}

func (w *cefResponseWriter) Header() http.Header { return w.header }

func (w *cefResponseWriter) WriteHeader(status int) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.writeHeader(status)
}

func (w *cefResponseWriter) writeHeader(status int) {
	// There is no way to send an informational response ahead of the real one.
	if w.status != 0 || status < 200 {
		return
	}
	w.status = status
	w.holding = !w.isHead && cefBridgeBelongsIn(status, w.header)
}

// bodyAllowed reports whether this response can have a body at all.
func (w *cefResponseWriter) bodyAllowed() bool {
	return w.status != http.StatusNoContent && w.status != http.StatusNotModified
}

// Write passes p to the browser. It waits while the browser is far behind, and
// fails once the request has been cancelled.
func (w *cefResponseWriter) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.writeHeader(http.StatusOK)
	if w.cancelled {
		return 0, context.Canceled
	}
	if w.isHead {
		return len(p), nil
	}
	if !w.bodyAllowed() {
		return 0, http.ErrBodyNotAllowed
	}

	if w.holding {
		w.body = append(w.body, p...)
		if len(w.body) >= cefPageSearch {
			w.addBridge()
			w.advance()
		}
		return len(p), nil
	}

	written := 0
	for len(p) > 0 {
		if len(w.body)-w.read >= cefResponseBuffer {
			// Wait for a good part of it to be read rather than for one byte, so
			// the data is not moved through the buffer in crumbs.
			for len(w.body)-w.read > cefResponseBuffer/2 && !w.cancelled {
				w.space.Wait()
			}
		}
		if w.cancelled {
			return written, context.Canceled
		}
		if w.read > 0 {
			w.body = w.body[:copy(w.body, w.body[w.read:])]
			w.read = 0
		}
		n := min(len(p), max(cefResponseBuffer-len(w.body), 0))
		w.body = append(w.body, p[:n]...)
		p = p[n:]
		written += n
		w.advance()
	}
	return written, nil
}

// Flush sends what has been written so far.
func (w *cefResponseWriter) Flush() {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.writeHeader(http.StatusOK)
	if w.holding {
		// The bridge has to go in first, and its place may not have been written.
		if !cefHeadIsDecided(w.body) {
			return
		}
		w.addBridge()
	}
	w.advance()
}

// finish ends the response. It is called when the handler has returned.
func (w *cefResponseWriter) finish() {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.writeHeader(http.StatusOK)
	if w.holding {
		w.addBridge()
	}
	w.finished = true
	w.advance()
}

// advance commits the response and answers whatever CEF is waiting for. It is
// called, with the lock held, when there is something new to tell. The lock is
// released while CEF is called.
func (w *cefResponseWriter) advance() {
	if w.cancelled {
		return
	}
	if !w.committed {
		w.committed = true
		w.sent = w.header.Clone()
		w.length = w.contentLength()
	}

	opening := w.opening
	w.opening = nil

	var reading cefCallback
	n := 0
	if w.reading != nil && (w.read < len(w.body) || w.finished) {
		reading = w.reading
		n = w.take(w.into)
		w.reading, w.into = nil, nil
	}

	if opening == nil && reading == nil {
		return
	}
	w.mu.Unlock()
	if opening != nil {
		opening.done(0)
	}
	if reading != nil {
		reading.done(n)
	}
	w.mu.Lock()
}

// contentLength is the length of the body, or -1 if it is not known.
func (w *cefResponseWriter) contentLength() int64 {
	if w.isHead || !w.bodyAllowed() {
		return 0
	}
	if w.finished {
		return int64(len(w.body) - w.read)
	}
	if n, err := strconv.ParseInt(w.sent.Get("Content-Length"), 10, 64); err == nil && n >= 0 {
		return n
	}
	return -1
}

// take moves waiting data into dst.
func (w *cefResponseWriter) take(dst []byte) int {
	n := copy(dst, w.body[w.read:])
	w.read += n
	if w.read == len(w.body) {
		w.body, w.read = w.body[:0], 0
	}
	w.space.Broadcast()
	return n
}

// readInto fills dst with data the handler has written. If there is none yet it
// returns cefReadPending, and fills dst and runs callback when there is. In any
// other case the callback is still the caller's.
func (w *cefResponseWriter) readInto(dst []byte, callback cefCallback) int {
	w.mu.Lock()
	defer w.mu.Unlock()
	switch {
	case w.cancelled:
		return cefReadFailed
	case w.read < len(w.body) && len(dst) > 0:
		return w.take(dst)
	case w.finished:
		return cefReadEnd
	case w.reading != nil:
		return cefReadFailed // CEF does not read twice at once
	}
	w.reading, w.into = callback, dst
	return cefReadPending
}

// response returns the status, headers and length of a committed response.
func (w *cefResponseWriter) response() (status int, header http.Header, length int64) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if !w.committed {
		return http.StatusInternalServerError, nil, 0
	}
	return w.status, w.sent, w.length
}

// abandon is called when the browser has no more use for the request. It stops
// the handler through its context. After a complete response that does nothing.
func (w *cefResponseWriter) abandon() {
	// First, so that a handler whose write fails can see why.
	if w.cancel != nil {
		w.cancel()
	}

	w.mu.Lock()
	opening, reading := w.opening, w.reading
	w.opening, w.reading, w.into = nil, nil, nil
	w.cancelled = true
	w.body, w.read = nil, 0
	w.space.Broadcast()
	w.mu.Unlock()

	if opening != nil {
		opening.drop()
	}
	if reading != nil {
		reading.drop()
	}
}

// --- the bridge ------------------------------------------------------------

var (
	cefHeadOpen = regexp.MustCompile(`(?i)<head(\s[^>]*)?>`)
	cefHTMLOpen = regexp.MustCompile(`(?i)<html(\s[^>]*)?>`)
	cefDoctype  = regexp.MustCompile(`(?i)^\s*<!doctype[^>]*>`)
	// cefBeforeHead is everything that can come before a page's head.
	cefBeforeHead = regexp.MustCompile(`(?is)^(\s|<!doctype[^>]*>|<!--.*?-->|<html(\s[^>]*)?>)*`)
)

// cefHeadIsDecided reports whether the start of a page shows where its head is,
// or that it has none.
func cefHeadIsDecided(page []byte) bool {
	rest := page[len(cefBeforeHead.Find(page)):]
	if len(rest) == 0 {
		return false
	}
	// A tag or a comment that is not complete can still turn out to be either.
	if bytes.HasPrefix(rest, []byte("<!--")) {
		return false
	}
	return rest[0] != '<' || bytes.IndexByte(rest, '>') >= 0
}

// cefBridgeBelongsIn reports whether a response is a page that needs the bridge
// script.
func cefBridgeBelongsIn(status int, header http.Header) bool {
	switch status {
	case http.StatusNoContent, http.StatusNotModified, http.StatusPartialContent:
		return false
	}
	if !strings.Contains(strings.ToLower(header.Get("Content-Type")), "text/html") {
		return false
	}
	// Inserting into an encoded body would corrupt it.
	return header.Get("Content-Encoding") == ""
}

// addBridge puts the bridge script in the page held back so far, and stops
// holding it back.
func (w *cefResponseWriter) addBridge() {
	w.holding = false

	at := 0
	for _, place := range []*regexp.Regexp{cefHeadOpen, cefHTMLOpen, cefDoctype} {
		if m := place.FindIndex(w.body); m != nil {
			at = m[1]
			break
		}
	}
	page := make([]byte, 0, len(w.body)+len(cefBridgeTag))
	page = append(page, w.body[:at]...)
	page = append(page, cefBridgeTag...)
	w.body = append(page, w.body[at:]...)

	if n, err := strconv.ParseInt(w.header.Get("Content-Length"), 10, 64); err == nil {
		w.header.Set("Content-Length", strconv.FormatInt(n+int64(len(cefBridgeTag)), 10))
	}
}
