//go:build cef && !server

package application

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"
)

// fakeCallback counts what happens to a CEF callback. CEF's are released when
// either method runs, so a second call would use freed memory, and no call at
// all would leak the request.
type fakeCallback struct {
	mu            sync.Mutex
	dones, drops  int
	n             int
	called        chan struct{}
	calledOnce    sync.Once
	whenContinued func()
}

func newFakeCallback() *fakeCallback { return &fakeCallback{called: make(chan struct{})} }

func (c *fakeCallback) done(n int) {
	c.mu.Lock()
	c.dones++
	c.n = n
	c.mu.Unlock()
	if c.whenContinued != nil {
		c.whenContinued()
	}
	c.calledOnce.Do(func() { close(c.called) })
}

func (c *fakeCallback) drop() {
	c.mu.Lock()
	c.drops++
	c.mu.Unlock()
	c.calledOnce.Do(func() { close(c.called) })
}

func (c *fakeCallback) wait(t *testing.T) {
	t.Helper()
	select {
	case <-c.called:
	case <-time.After(5 * time.Second):
		t.Fatal("the callback was not called")
	}
}

func (c *fakeCallback) check(t *testing.T, dones, drops int) {
	t.Helper()
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.dones != dones || c.drops != drops {
		t.Errorf("the callback ran %d times and was dropped %d times, want %d and %d", c.dones, c.drops, dones, drops)
	}
}

// readAll reads a response the way CEF does.
func readAll(t *testing.T, rw *cefResponseWriter, size int) string {
	t.Helper()
	var got bytes.Buffer
	for {
		buf := make([]byte, size)
		cb := newFakeCallback()
		n := rw.readInto(buf, cb)
		if n == cefReadPending {
			cb.wait(t)
			cb.check(t, 1, 0)
			n = cb.n
		} else {
			cb.check(t, 0, 0)
		}
		if n < 0 {
			t.Fatalf("read returned %d", n)
		}
		if n == 0 {
			return got.String()
		}
		got.Write(buf[:n])
	}
}

func TestResponseIsCommittedOnceByAnEmptyHandler(t *testing.T) {
	opening := newFakeCallback()
	rw := newCefResponseWriter(http.MethodGet, opening)
	opening.check(t, 0, 0)
	rw.finish()
	opening.check(t, 1, 0)
	if status, _, length := rw.response(); status != http.StatusOK || length != 0 {
		t.Errorf("got status %d and length %d, want 200 and 0", status, length)
	}
	rw.abandon()
	opening.check(t, 1, 0)
}

// A handler that sends something and then works on has to be heard at once.
// Holding the response until it returns makes server-sent events useless.
func TestWrittenDataIsReadableBeforeTheHandlerReturns(t *testing.T) {
	opening, reading := newFakeCallback(), newFakeCallback()
	rw := newCefResponseWriter(http.MethodGet, opening)
	rw.Header().Set("Content-Type", "text/event-stream")
	_, _ = rw.Write([]byte("one"))
	opening.check(t, 1, 0)
	if _, _, length := rw.response(); length != -1 {
		t.Errorf("the length is %d while the handler still runs, want -1 for unknown", length)
	}

	buf := make([]byte, 16)
	if n := rw.readInto(buf, reading); string(buf[:max(n, 0)]) != "one" {
		t.Fatalf("read returned %d, %q", n, buf)
	}
	if n := rw.readInto(buf, reading); n != cefReadPending {
		t.Fatalf("a read with no data returned %d, want pending", n)
	}
	_, _ = rw.Write([]byte("two"))
	reading.check(t, 1, 0)
	if string(buf[:reading.n]) != "two" {
		t.Errorf("the pending read got %q", buf[:reading.n])
	}

	last := newFakeCallback()
	if n := rw.readInto(buf, last); n != cefReadPending {
		t.Fatalf("got %d, want pending", n)
	}
	rw.finish()
	last.check(t, 1, 0)
	if last.n != cefReadEnd {
		t.Errorf("the end of the body was reported as %d bytes", last.n)
	}
}

func TestHeadersAreFixedWhenTheResponseIsCommitted(t *testing.T) {
	rw := newCefResponseWriter(http.MethodGet, nil)
	rw.Header().Set("X-Early", "yes")
	rw.WriteHeader(http.StatusTeapot)
	rw.WriteHeader(http.StatusOK)
	rw.Flush()
	rw.Header().Set("X-Late", "yes")
	status, header, _ := rw.response()
	if status != http.StatusTeapot || header.Get("X-Early") != "yes" || header.Get("X-Late") != "" {
		t.Errorf("got status %d and headers %v", status, header)
	}
}

func TestCancelStopsTheHandlerAndDropsEachCallbackOnce(t *testing.T) {
	opening := newFakeCallback()
	rw := newCefResponseWriter(http.MethodGet, opening)
	ctx, cancel := context.WithCancel(context.Background())
	rw.cancel = func() {
		// The asset server takes a failed write for a failure of the
		// application, unless it can see that the request has ended.
		if _, err := rw.Write(nil); err != nil && ctx.Err() == nil {
			t.Error("a write fails before the context of the request has ended")
		}
		cancel()
	}
	rw.abandon()
	rw.abandon()
	if ctx.Err() == nil {
		t.Error("the handler's context is not cancelled, so it works on for nobody")
	}
	if _, err := rw.Write([]byte("x")); !errors.Is(err, context.Canceled) {
		t.Errorf("a write after the cancel returned %v", err)
	}
	rw.finish()
	opening.check(t, 0, 1)

	reading := newFakeCallback()
	rw = newCefResponseWriter(http.MethodGet, nil)
	rw.Flush()
	rw.readInto(make([]byte, 4), reading)
	rw.abandon()
	rw.finish()
	reading.check(t, 0, 1)
	if n := rw.readInto(make([]byte, 4), newFakeCallback()); n != cefReadFailed {
		t.Errorf("a read after the cancel returned %d", n)
	}
}

// The handler, the browser and the cancel are on threads of their own. Run with
// -race, this finds a callback that two of them both think is theirs.
func TestFinishAndCancelAtTheSameTime(t *testing.T) {
	for range 500 {
		opening, reading := newFakeCallback(), newFakeCallback()
		rw := newCefResponseWriter(http.MethodGet, opening)
		var pending bool
		var wg sync.WaitGroup
		wg.Go(func() { _, _ = rw.Write([]byte("x")); rw.finish() })
		wg.Go(func() { pending = rw.readInto(make([]byte, 4), reading) == cefReadPending })
		wg.Go(rw.abandon)
		wg.Wait()
		if got := opening.dones + opening.drops; got != 1 {
			t.Fatalf("the open callback was used %d times", got)
		}
		want := 0
		if pending {
			want = 1
		}
		if got := reading.dones + reading.drops; got != want {
			t.Fatalf("the read callback was used %d times, want %d", got, want)
		}
	}
}

// A callback can make CEF ask for the response at once, on the same thread.
func TestCallbacksRunWithoutTheLock(t *testing.T) {
	opening := newFakeCallback()
	rw := newCefResponseWriter(http.MethodGet, opening)
	opening.whenContinued = func() { rw.response(); rw.abandon() }
	finished := make(chan struct{})
	go func() { rw.finish(); close(finished) }()
	select {
	case <-finished:
	case <-time.After(5 * time.Second):
		t.Fatal("the callback is called with the lock held")
	}
}

func TestLargeBodyIsHeldBackNotLost(t *testing.T) {
	want := strings.Repeat("0123456789abcdef", 5*cefResponseBuffer/16)
	rw := newCefResponseWriter(http.MethodGet, nil)
	rw.Header().Set("Content-Type", "application/octet-stream")
	written := make(chan int, 1)
	go func() {
		n, _ := rw.Write([]byte(want))
		rw.finish()
		written <- n
	}()
	if got := readAll(t, rw, 65000); got != want {
		t.Errorf("read %d bytes that differ from the %d written", len(got), len(want))
	}
	if n := <-written; n != len(want) {
		t.Errorf("the handler was told that %d bytes were written, not %d", n, len(want))
	}
}

func TestCancelFreesAHandlerThatWaitsForTheBrowser(t *testing.T) {
	rw := newCefResponseWriter(http.MethodGet, nil)
	failed := make(chan error, 1)
	go func() {
		_, err := rw.Write(make([]byte, 3*cefResponseBuffer))
		failed <- err
	}()
	time.Sleep(20 * time.Millisecond)
	rw.abandon()
	select {
	case err := <-failed:
		if !errors.Is(err, context.Canceled) {
			t.Errorf("the write returned %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the handler is stuck in Write after its request was cancelled")
	}
}

func TestResponsesWithoutABody(t *testing.T) {
	rw := newCefResponseWriter(http.MethodHead, nil)
	rw.Header().Set("Content-Type", "text/html")
	rw.Header().Set("Content-Length", "1234")
	_, _ = rw.Write([]byte("<html>"))
	rw.finish()
	if _, header, length := rw.response(); length != 0 || header.Get("Content-Length") != "1234" || len(rw.body) != 0 {
		t.Errorf("HEAD: length %d, headers %v, body %q", length, header, rw.body)
	}

	rw = newCefResponseWriter(http.MethodGet, nil)
	rw.Header().Set("Content-Type", "text/html")
	rw.WriteHeader(http.StatusNoContent)
	rw.finish()
	if len(rw.body) != 0 {
		t.Errorf("a 204 was given a body: %q", rw.body)
	}
}

// A page that is flushed early still gets the bridge, and so does one too big
// to wait for.
func TestBridgeIsInjectedIntoAStreamedPage(t *testing.T) {
	opening := newFakeCallback()
	rw := newCefResponseWriter(http.MethodGet, opening)
	rw.Header().Set("Content-Type", "text/html")
	_, _ = rw.Write([]byte("<html>"))
	rw.Flush()
	opening.check(t, 0, 0)
	_, _ = rw.Write([]byte("<head><title>x</title>"))
	rw.Flush()
	opening.check(t, 1, 0)
	_, _ = rw.Write([]byte("rest"))
	rw.finish()
	if got, want := readAll(t, rw, 4096), "<html><head>"+cefBridgeTag+"<title>x</title>rest"; got != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}

	// A page without a head must not be held back until the handler returns.
	for page, decided := range map[string]bool{
		"": false, "<!doctype html>\n<html lang=x>": false, "<!-- <p> ": false, "<!-- a --><he": false,
		"<p>ready</p>": true, "ready": true, "<html><!-- a --><body>": true, "<html><head>": true,
	} {
		if got := cefHeadIsDecided([]byte(page)); got != decided {
			t.Errorf("%q: the place of the head is decided: %v, want %v", page, got, decided)
		}
	}

	rw = newCefResponseWriter(http.MethodGet, nil)
	rw.Header().Set("Content-Type", "text/html")
	big := "<html><head></head>" + strings.Repeat("x", 3*cefResponseBuffer)
	go func() { _, _ = rw.Write([]byte(big)); rw.finish() }()
	if got, want := readAll(t, rw, 65000), "<html><head>"+cefBridgeTag+strings.TrimPrefix(big, "<html><head>"); got != want {
		t.Errorf("a large page came out as %d bytes, want %d", len(got), len(want))
	}
}
