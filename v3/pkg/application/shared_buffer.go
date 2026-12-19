package application

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"sync"
	"time"
)

// ErrSharedBufferUnsupported means this service call has no native shared-buffer transport.
var ErrSharedBufferUnsupported = errors.New("shared buffers require a local Windows WebView2 document")

// ErrSharedBufferClosed indicates a closed handle or retired document.
var ErrSharedBufferClosed = errors.New("shared buffer closed")

// A document is supplied by the native request, never by window selection headers.
type sharedBufferDocumentKey struct{}
type sharedBufferDocument struct {
	supported func() bool
	allocate  func(int) (*sharedMapping, error)
	mu        sync.Mutex
	retired   bool
	buffers   map[string]*SharedBuffer
}

type sharedMapping struct {
	bytes []byte
	post  func(string) error
	close func()
}

// SharedBuffer owns a WebView2 allocation. Return a *SharedBuffer as the sole
// non-error result of a service method. A buffer belongs to its calling page.
// Use the pointer returned by NewSharedBuffer throughout its lifetime.
type SharedBuffer struct {
	state *sharedBufferState
}

type sharedBufferState struct {
	doc             *sharedBufferDocument
	id              string
	mapping         *sharedMapping
	gate            chan struct{}
	done            chan struct{}
	mu              sync.Mutex
	closed          bool
	goActive        bool
	lease           string
	delivery        *time.Timer
	published       bool
	stopCallCleanup func() bool
}

var sharedBufferBudget struct {
	sync.Mutex
	bytes int
	count int
}

// NewSharedBuffer allocates size bytes for the calling document. A service may
// retain the handle for later access. Navigation or Close retires the handle.
// Allocation is limited to 64 MiB per buffer and 256 MiB across the application.
func NewSharedBuffer(ctx context.Context, size int) (*SharedBuffer, error) {
	doc, _ := ctx.Value(sharedBufferDocumentKey{}).(*sharedBufferDocument)
	if doc == nil {
		return nil, ErrSharedBufferUnsupported
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if size <= 0 || size > 64<<20 {
		return nil, fmt.Errorf("shared buffer size must be between 1 and %d bytes", 64<<20)
	}
	sharedBufferBudget.Lock()
	if sharedBufferBudget.count >= 1024 || size > (256<<20)-sharedBufferBudget.bytes {
		sharedBufferBudget.Unlock()
		return nil, errors.New("shared buffer allocation limit reached")
	}
	sharedBufferBudget.count++
	sharedBufferBudget.bytes += size
	sharedBufferBudget.Unlock()

	mapping, err := doc.allocate(size)
	if err != nil {
		releaseSharedBufferBudget(size)
		return nil, err
	}
	s := &sharedBufferState{doc: doc, id: rand.Text(), mapping: mapping, gate: make(chan struct{}, 1), done: make(chan struct{})}
	b := &SharedBuffer{s}
	doc.mu.Lock()
	if doc.retired || len(doc.buffers) >= 256 {
		doc.mu.Unlock()
		b.Close()
		return nil, errors.New("shared buffer document closed or full")
	}
	// A cancelled, failed or panicking binding may never return its allocation.
	// Publication moves ownership from the call context to the document.
	s.mu.Lock()
	s.stopCallCleanup = context.AfterFunc(ctx, b.Close)
	s.mu.Unlock()
	doc.buffers[s.id] = b
	doc.mu.Unlock()
	return b, nil
}

func releaseSharedBufferBudget(size int) {
	sharedBufferBudget.Lock()
	sharedBufferBudget.bytes -= size
	sharedBufferBudget.count--
	sharedBufferBudget.Unlock()
}

// Page requests try once, leaving HTTP slots available for the current
// borrower's release. Go callers can block without consuming a request slot
// for this protocol.
func (s *sharedBufferState) acquire(ctx context.Context, lease string) (bool, error) {
	if lease == "" {
		select {
		case <-ctx.Done():
			return false, ctx.Err()
		case <-s.done:
			return false, ErrSharedBufferClosed
		case s.gate <- struct{}{}:
		}
	} else {
		select {
		case <-s.done:
			return false, ErrSharedBufferClosed
		case s.gate <- struct{}{}:
		default:
			return false, nil
		}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed || ctx.Err() != nil {
		<-s.gate
		if s.closed {
			return false, ErrSharedBufferClosed
		}
		return false, ctx.Err()
	}
	s.lease = lease
	s.goActive = lease == ""
	return true, nil
}

// WithBytes gives fn exclusive access to the mapped bytes. The slice is valid
// only during fn. Do not nest access to the same buffer. ctx can cancel a wait.
func (b *SharedBuffer) WithBytes(ctx context.Context, fn func([]byte) error) error {
	if b == nil || b.state == nil {
		return ErrSharedBufferClosed
	}
	s := b.state
	if _, err := s.acquire(ctx, ""); err != nil {
		return err
	}
	defer func() {
		s.mu.Lock()
		s.goActive = false
		closed := s.closed
		s.mu.Unlock()
		if closed {
			s.dispose()
		}
		<-s.gate
	}()
	return fn(s.mapping.bytes)
}

func (s *sharedBufferState) dispose() {
	size := len(s.mapping.bytes)
	s.mapping.close()
	releaseSharedBufferBudget(size)
}

// Close retires the buffer on both sides. It is safe during a callback. Native
// memory remains valid until existing users finish; subsequent access fails.
func (b *SharedBuffer) Close() {
	if b == nil || b.state == nil {
		return
	}
	s := b.state
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return
	}
	s.closed = true
	if s.stopCallCleanup != nil {
		s.stopCallCleanup()
		s.stopCallCleanup = nil
	}
	if s.delivery != nil {
		s.delivery.Stop()
		s.delivery = nil
	}
	close(s.done)
	active := s.goActive
	s.mu.Unlock()
	s.doc.mu.Lock()
	delete(s.doc.buffers, s.id)
	s.doc.mu.Unlock()
	if !active {
		s.dispose()
	}
}

func (d *sharedBufferDocument) retire() {
	d.mu.Lock()
	d.retired = true
	buffers := d.buffers
	d.buffers = nil
	d.mu.Unlock()
	for _, b := range buffers {
		b.Close()
	}
}

type sharedBufferResult string

// Wire method IDs shared with the desktop runtime's sharedbuffer.ts.
const (
	sharedBufferSupported = iota
	sharedBufferAcquire
	sharedBufferRelease
	sharedBufferClose
	sharedBufferAccept
)

func (b *SharedBuffer) result(ctx context.Context) (sharedBufferResult, error) {
	doc, _ := ctx.Value(sharedBufferDocumentKey{}).(*sharedBufferDocument)
	if b == nil || b.state == nil {
		return "", ErrSharedBufferClosed
	}
	s := b.state
	if doc != s.doc {
		return "", ErrSharedBufferUnsupported
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return "", ErrSharedBufferClosed
	}
	if s.published {
		return "", errors.New("shared buffer already returned to JavaScript")
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}
	if !s.stopCallCleanup() {
		return "", ErrSharedBufferClosed
	}
	s.stopCallCleanup = nil
	s.published = true
	// The HTTP response may be lost before the runtime obtains a handle.
	s.delivery = time.AfterFunc(30*time.Second, b.Close)
	return sharedBufferResult(s.id), nil
}

// A fresh WebView2 view is posted for each JS access turn. The client detaches
// it before returning the lease, so a retained typed array cannot race Go.
func sharedBufferControl(ctx context.Context, req *RuntimeRequest) (any, error) {
	doc, _ := ctx.Value(sharedBufferDocumentKey{}).(*sharedBufferDocument)
	if req.Method == sharedBufferSupported {
		return doc != nil && doc.supported(), nil
	}
	if doc == nil {
		return nil, ErrSharedBufferUnsupported
	}
	var op struct{ ID, Lease string }
	if req.Args == nil || req.Args.ToStruct(&op) != nil {
		return nil, errors.New("invalid shared buffer request")
	}
	doc.mu.Lock()
	b := doc.buffers[op.ID]
	doc.mu.Unlock()
	if b == nil {
		if req.Method == sharedBufferClose || req.Method == sharedBufferRelease {
			return unit, nil
		}
		return nil, ErrSharedBufferClosed
	}
	s := b.state
	switch req.Method {
	case sharedBufferAcquire:
		if len(op.Lease) != 32 || !isHexString(op.Lease) {
			return nil, errors.New("invalid shared buffer lease")
		}
		granted, err := s.acquire(ctx, op.Lease)
		if !granted {
			return false, err
		}
		if err := s.mapping.post(op.Lease); err != nil {
			b.Close()
			return nil, err
		}
		return true, nil
	case sharedBufferRelease:
		s.releaseLease(op.Lease)
	case sharedBufferClose:
		b.Close()
	case sharedBufferAccept:
		s.mu.Lock()
		defer s.mu.Unlock()
		if s.closed || s.delivery == nil || !s.delivery.Stop() {
			return nil, ErrSharedBufferClosed
		}
		s.delivery = nil
	default:
		return nil, errors.New("unknown shared buffer operation")
	}
	return unit, nil
}

func (s *sharedBufferState) releaseLease(lease string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if lease != "" && s.lease == lease {
		s.lease = ""
		<-s.gate
	}
}
