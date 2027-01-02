//go:build !ios && !android

package application

// Wire-level characterisation of the held-poll stream transport, driven through
// the asset server exactly as a webview would drive it.

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
)

type ipcStream struct {
	t *testing.T
	h *harness
}

type ipcStreamReply struct {
	Step    string            `json:"step"`
	Status  int               `json:"status"`
	Headers map[string]string `json:"headers,omitempty"`
	Body    string            `json:"body,omitempty"`
	Frames  []ipcFrame        `json:"frames,omitempty"`
	More    bool              `json:"more,omitempty"`
}

type ipcFrame struct {
	Conn uint32 `json:"conn"`
	Kind uint8  `json:"kind"`
	Data string `json:"data,omitempty"`
}

func ipcDecodeFrames(t *testing.T, body []byte) ([]ipcFrame, bool) {
	t.Helper()
	if len(body) < 9 || !bytes.Equal(body[:4], streamMagic[:]) {
		t.Fatalf("bad poll body %q", body)
	}
	more := body[4]&1 != 0
	count := binary.BigEndian.Uint32(body[5:9])
	body = body[9:]
	frames := []ipcFrame{}
	for range count {
		size := int(binary.BigEndian.Uint32(body[5:9]))
		frames = append(frames, ipcFrame{binary.BigEndian.Uint32(body), body[4], string(body[9 : 9+size])})
		body = body[9+size:]
	}
	if len(body) != 0 {
		t.Fatalf("trailing bytes %q", body)
	}
	return frames, more
}

func (s *ipcStream) do(step string, req *http.Request) ipcStreamReply {
	s.t.Helper()
	rw := httptest.NewRecorder()
	s.h.app.assets.ServeHTTP(rw, req)
	reply := ipcStreamReply{Step: step, Status: rw.Code, Headers: map[string]string{}}
	for _, key := range []string{"Allow", "Retry-After", streamHeaderBatch, "Cache-Control"} {
		if value := rw.Header().Get(key); value != "" {
			reply.Headers[strings.ToLower(key)] = value
		}
	}
	if rw.Header().Get("Content-Type") == "application/octet-stream" {
		reply.Frames, reply.More = ipcDecodeFrames(s.t, rw.Body.Bytes())
		if rw.Header().Get("Content-Length") != strconv.Itoa(rw.Body.Len()) {
			s.t.Errorf("%s: Content-Length %s for %d bytes", step, rw.Header().Get("Content-Length"), rw.Body.Len())
		}
	} else {
		reply.Body = rw.Body.String()
	}
	return reply
}

func ipcStreamHeaders(req *http.Request, kv []string) *http.Request {
	req.Header.Set(streamHeaderSession, "page")
	req.Header.Set(streamHeaderGeneration, "1")
	req.Header.Set(webViewRequestHeaderWindowId, "1")
	for i := 0; i+1 < len(kv); i += 2 {
		if kv[i+1] == "" {
			req.Header.Del(kv[i])
		} else {
			req.Header.Set(kv[i], kv[i+1])
		}
	}
	return req
}

func (s *ipcStream) poll(step string, kv ...string) ipcStreamReply {
	s.t.Helper()
	return s.do(step, ipcStreamHeaders(httptest.NewRequest(http.MethodGet, streamPathPoll, nil), kv))
}

// emptyPoll parks a poll with a context that is already cancelled, so that it
// returns at once when there is nothing to deliver.
func (s *ipcStream) emptyPoll(step string, kv ...string) ipcStreamReply {
	s.t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	req := httptest.NewRequest(http.MethodGet, streamPathPoll, nil).WithContext(ctx)
	return s.do(step, ipcStreamHeaders(req, kv))
}

func (s *ipcStream) send(step string, kind uint8, conn int, body string, kv ...string) ipcStreamReply {
	s.t.Helper()
	var reader io.Reader
	if body != "" {
		reader = strings.NewReader(body)
	}
	req := httptest.NewRequest(http.MethodPost, streamPathSend, reader)
	req.Header.Set(streamHeaderKind, strconv.Itoa(int(kind)))
	req.Header.Set(streamHeaderConn, strconv.Itoa(conn))
	return s.do(step, ipcStreamHeaders(req, kv))
}

func ipcBatch(payloads ...string) string {
	body := binary.BigEndian.AppendUint32(nil, uint32(len(payloads)))
	for _, p := range payloads {
		body = binary.BigEndian.AppendUint32(body, uint32(len(p)))
		body = append(body, p...)
	}
	return string(body)
}

func TestHeadlessIPCStreamConstants(t *testing.T) {
	assertSnapshot(t, "ipc/stream_wire", map[string]any{
		"paths":   []string{streamPath, streamPathPoll, streamPathSend},
		"headers": []string{streamHeaderSession, streamHeaderGeneration, streamHeaderConn, streamHeaderKind, streamHeaderName, streamHeaderChunkID, streamHeaderChunkIndex, streamHeaderChunkTotal, streamHeaderBatch},
		"kinds":   map[string]uint8{"data": frameData, "open": frameOpen, "close": frameClose, "error": frameError},
		"limits": map[string]int{
			"maxFrameBytes": streamMaxFrameBytes, "maxResponseBytes": streamMaxResponseBytes,
			"maxChunkTotal": streamMaxChunkTotal, "maxChunkIDLen": streamMaxChunkIDLen, "maxChunkSets": streamMaxChunkSets,
			"maxNameLen": streamMaxNameLen, "maxConnections": streamMaxConnections,
			"inQueueDepth": streamInQueueDepth, "inQueueBytes": streamInQueueBytes,
			"outQueueDepth": streamOutQueueDepth, "outQueueBytes": streamOutQueueBytes,
			"maxSessionsPerWindow": streamMaxSessionsPerWindow,
		},
		"durations": map[string]string{
			"hold": streamHoldTimeout.String(), "ttl": streamSessionTTL.String(),
			"sweep": streamSessionSweep.String(), "grace": streamSessionGrace.String(),
		},
		"encodedEmpty": hex.EncodeToString(encodeStreamFrames(nil, nil, false)),
		"encoded":      hex.EncodeToString(encodeStreamFrames(nil, []outFrame{{connID: 2, kind: frameData, data: []byte("hi")}}, true)),
		"errors": []string{
			ErrStreamClosed.Error(), ErrStreamFull.Error(), ErrStreamTooLarge.Error(), errStreamDuplicateConnection.Error(),
			errStreamBadBody.Error(), errStreamBadChunk.Error(), errStreamChunkTooBig.Error(),
			errStreamChunkConflict.Error(), errStreamChunkDup.Error(),
		},
	})
}

func TestHeadlessIPCStreamConversation(t *testing.T) {
	h := newHarness(t)
	h.window(WebviewWindowOptions{Name: "main"})
	s := &ipcStream{t, h}

	type message struct {
		N int `json:"n"`
	}
	log := make(chan string, 16)
	conns := make(chan *StreamConn, 1)
	h.app.HandleStream("echo", func(c *StreamConn) {
		log <- "name " + c.Name()
		log <- "window " + c.Window().Name()
		var m message
		if err := c.ReceiveJSON(&m); err != nil {
			log <- "receive: " + err.Error()
			return
		}
		log <- "got " + strconv.Itoa(m.N)
		if err := c.ReceiveJSON(&m); err != nil {
			log <- "bad json rejected"
		}
		if err := c.SendJSON(make(chan int)); err != nil {
			log <- "unmarshalable rejected"
		}
		if err := c.SendJSON(message{m.N + 1}); err != nil {
			log <- "send: " + err.Error()
		}
		conns <- c
		frame, err := c.Receive()
		log <- "then " + string(frame) + " " + strconv.FormatBool(err == nil)
	})

	steps := []ipcStreamReply{}
	step := func(r ipcStreamReply) { steps = append(steps, r) }
	events := []string{}
	await := func(n int) {
		for range n {
			events = append(events, ipcWait(t, log))
		}
	}

	step(s.send("open", frameOpen, 1, "", streamHeaderName, "echo"))
	await(2)
	step(s.poll("poll ack"))
	step(s.send("data", frameData, 1, `{"n":1}`))
	await(1)
	step(s.send("bad json", frameData, 1, `{`))
	conn := ipcWait(t, conns)
	await(2)
	step(s.poll("poll reply"))
	step(s.emptyPoll("nothing to poll"))
	step(s.send("last", frameData, 1, "bye"))
	await(1)
	// The handler has returned, which closes the connection.
	<-conn.Context().Done()
	step(s.poll("poll close"))
	step(s.send("data after close", frameData, 1, "x"))

	step(s.send("open unknown stream", frameOpen, 2, "", streamHeaderName, "nope"))
	step(s.poll("poll refusal"))

	step(s.send("open again", frameOpen, 3, "", streamHeaderName, "echo"))
	await(2)
	step(s.send("duplicate", frameOpen, 3, "", streamHeaderName, "echo"))
	step(s.poll("poll ack 3"))
	step(s.send("close from page", frameClose, 3, ""))
	await(1)
	step(s.send("close unknown", frameClose, 9, ""))
	step(s.emptyPoll("no close echoed"))

	h.snapshot("ipc/stream_conversation", map[string]any{"steps": steps, "handler": events})

	if (&StreamConn{windowID: 999}).Window() != nil {
		t.Error("unknown window")
	}
}

func TestHeadlessIPCStreamRejections(t *testing.T) {
	h := newHarness(t)
	h.window(WebviewWindowOptions{Name: "main"})
	s := &ipcStream{t, h}
	release := make(chan struct{})
	t.Cleanup(func() { close(release) })
	h.app.HandleStream("hold", func(c *StreamConn) {
		select {
		case <-release:
		case <-c.Context().Done():
		}
	})
	// Ignored registrations.
	h.app.HandleStream("", func(*StreamConn) {})
	h.app.HandleStream("nil", nil)
	h.app.HandleStream(strings.Repeat("n", streamMaxNameLen+1), func(*StreamConn) {})
	if len(h.app.streams.handlers) != 1 {
		t.Errorf("handlers: %d", len(h.app.streams.handlers))
	}
	(&App{}).HandleStream("x", func(*StreamConn) {})

	req := func(method, path string) *http.Request {
		return ipcStreamHeaders(httptest.NewRequest(method, path, nil), nil)
	}
	long := strings.Repeat("x", 65)
	steps := []ipcStreamReply{
		s.do("unknown path", req(http.MethodGet, streamPath+"other")),
		s.do("HEAD poll", req(http.MethodHead, streamPathPoll)),
		s.do("GET send", req(http.MethodGet, streamPathSend)),
		s.poll("no session", streamHeaderSession, ""),
		s.poll("long session", streamHeaderSession, long),
		s.poll("no generation", streamHeaderGeneration, ""),
		s.poll("zero generation", streamHeaderGeneration, "0"),
		s.poll("bad generation", streamHeaderGeneration, "x"),
		s.send("bad conn", frameData, 1, "x", streamHeaderConn, "x"),
		s.send("bad kind", frameData, 1, "x", streamHeaderKind, "999"),
		s.send("error kind", frameError, 1, "x"),
		s.send("batched close", frameClose, 1, "", streamHeaderBatch, "1"),
		s.send("open without name", frameOpen, 1, ""),
		s.send("open with body", frameOpen, 1, "x", streamHeaderName, "hold"),
		s.send("close with body", frameClose, 1, "x"),
		s.send("data without session", frameData, 1, "x"),
		s.send("close without session", frameClose, 1, ""),
		s.send("open", frameOpen, 1, "", streamHeaderName, "hold"),
		s.send("unknown connection", frameData, 2, "x"),
		s.poll("other window", webViewRequestHeaderWindowId, "2"),
		s.poll("other generation", streamHeaderGeneration, "2"),
		s.send("bad batch", frameData, 1, "xx", streamHeaderBatch, "1"),
		s.send("empty batch", frameData, 1, ipcBatch(), streamHeaderBatch, "1"),
		s.send("truncated batch", frameData, 1, "\x00\x00\x00\x02\x00\x00\x00\x00", streamHeaderBatch, "1"),
		s.send("long chunk id", frameData, 1, "x", streamHeaderChunkID, long),
		s.send("bad chunk total", frameData, 1, "x", streamHeaderChunkID, "c", streamHeaderChunkTotal, "0"),
		s.send("bad chunk index", frameData, 1, "x", streamHeaderChunkID, "c", streamHeaderChunkTotal, "2", streamHeaderChunkIndex, "2"),
		s.send("first chunk", frameData, 1, "he", streamHeaderChunkID, "c", streamHeaderChunkTotal, "2", streamHeaderChunkIndex, "0"),
		s.send("duplicate chunk", frameData, 1, "he", streamHeaderChunkID, "c", streamHeaderChunkTotal, "2", streamHeaderChunkIndex, "0"),
		s.send("chunk a", frameData, 1, "he", streamHeaderChunkID, "d", streamHeaderChunkTotal, "2", streamHeaderChunkIndex, "0"),
		s.send("chunk total changes", frameData, 1, "y", streamHeaderChunkID, "d", streamHeaderChunkTotal, "3", streamHeaderChunkIndex, "1"),
		s.send("whole chunk 1", frameData, 1, "llo", streamHeaderChunkID, "e", streamHeaderChunkTotal, "2", streamHeaderChunkIndex, "1"),
		s.send("whole chunk 0", frameData, 1, "he", streamHeaderChunkID, "e", streamHeaderChunkTotal, "2", streamHeaderChunkIndex, "0"),
	}

	received, err := h.app.streams.existingSession("page").conn(1).Receive()
	if err != nil || string(received) != "hello" {
		t.Errorf("reassembled %q %v", received, err)
	}

	// Body read failures.
	broken := req(http.MethodPost, streamPathSend)
	broken.Header.Set(streamHeaderKind, "0")
	broken.Header.Set(streamHeaderConn, "1")
	broken.Body = io.NopCloser(ipcBrokenReader{})
	broken.ContentLength = -1
	steps = append(steps, s.do("broken body", broken))
	for name, length := range map[string]int64{"short body": 5, "declared too long": streamMaxFrameBytes + 1} {
		r := broken.Clone(context.Background())
		r.Body = io.NopCloser(strings.NewReader("x"))
		r.ContentLength = length
		reply := s.do(name, r)
		if reply.Status != 400 || reply.Body != "unable to read frame body\n" {
			t.Errorf("%+v", reply)
		}
	}
	unsized := req(http.MethodPost, streamPathSend)
	unsized.Header.Set(streamHeaderKind, "0")
	unsized.Header.Set(streamHeaderConn, "1")
	unsized.Body = io.NopCloser(strings.NewReader("unsized"))
	unsized.ContentLength = -1
	steps = append(steps, s.do("no content length", unsized))

	// Fill the connection inbox: it holds "unsized" already.
	for i := 1; i < streamInQueueDepth-1; i++ {
		if r := s.send("fill", frameData, 1, "f"); r.Status != 204 {
			t.Fatalf("fill %d: %+v", i, r)
		}
	}
	steps = append(steps,
		s.send("batch partly accepted", frameData, 1, ipcBatch("a", "b", "c"), streamHeaderBatch, "1"),
		s.send("inbox full", frameData, 1, "z"),
		s.send("chunk when full", frameData, 1, "q", streamHeaderChunkID, "f", streamHeaderChunkTotal, "1", streamHeaderChunkIndex, "0"),
		s.send("chunk retry when full", frameData, 1, "q", streamHeaderChunkID, "f", streamHeaderChunkTotal, "1", streamHeaderChunkIndex, "0"),
	)

	// A newer page's poll retires the old page's session.
	steps = append(steps,
		s.emptyPoll("new page", streamHeaderSession, "page2", streamHeaderGeneration, "2"),
		s.send("old page data", frameData, 1, "x"),
		s.poll("old page poll"),
	)
	for i := 1; i < streamMaxSessionsPerWindow; i++ {
		s.send("fill sessions", frameOpen, 1, "", streamHeaderName, "hold", streamHeaderSession, "extra"+strconv.Itoa(i), streamHeaderGeneration, "2")
	}
	steps = append(steps, s.send("too many sessions", frameOpen, 1, "", streamHeaderName, "hold", streamHeaderSession, "extra", streamHeaderGeneration, "2"))

	// Once the manager is closed every session is gone.
	h.app.streams.close()
	steps = append(steps, s.poll("after shutdown", streamHeaderSession, "page2", streamHeaderGeneration, "2"))

	rw := httptest.NewRecorder()
	(&App{}).serveStream(testAssetRW(rw), testAssetReq(req(http.MethodGet, streamPathPoll)))
	steps = append(steps, ipcStreamReply{Step: "no stream manager", Status: rw.Code, Body: rw.Body.String()})

	h.snapshot("ipc/stream_rejections", steps)

	if streamRequestWindow(testAssetReq(ipcStreamHeaders(req(http.MethodGet, streamPathPoll), []string{webViewRequestHeaderWindowId, "junk"}))) != 0 {
		t.Error("unparsable window id should be ignored")
	}
}

// A poll whose session closes while it is parked reports that it is gone.
func TestHeadlessIPCStreamPollOfClosedSession(t *testing.T) {
	h := newHarness(t)
	s := &ipcStream{t, h}
	s.emptyPoll("create")
	h.app.streams.existingSession("page").close()
	reply := s.poll("closed")
	if reply.Status != http.StatusGone || h.app.streams.existingSession("page") != nil {
		t.Errorf("%+v", reply)
	}
}

func TestHeadlessIPCStreamClosedConnection(t *testing.T) {
	h := newHarness(t)
	s := &ipcStream{t, h}
	conns := make(chan *StreamConn, 1)
	h.app.HandleStream("x", func(c *StreamConn) {
		conns <- c
		<-c.Context().Done()
	})
	s.send("open", frameOpen, 1, "", streamHeaderName, "x")
	c := ipcWait(t, conns)
	if c.Window() != nil {
		t.Error("window 1 does not exist in this test")
	}
	c.closedByPeer()
	if err := c.Send(nil); !errors.Is(err, ErrStreamClosed) {
		t.Errorf("Send = %v", err)
	}
	if err := c.deliver(nil); !errors.Is(err, ErrStreamClosed) {
		t.Errorf("deliver = %v", err)
	}
	var v any
	if err := c.ReceiveJSON(&v); !errors.Is(err, ErrStreamClosed) {
		t.Errorf("ReceiveJSON = %v", err)
	}
	if err := c.Close(); err != nil {
		t.Error(err)
	}
}
