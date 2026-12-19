package application

import (
	"context"
	"encoding/json"
	"errors"
	"sync/atomic"
	"testing"
	"time"
)

func TestSharedBufferDocumentLifetime(t *testing.T) {
	var releases atomic.Int32
	var posted string
	doc := &sharedBufferDocument{
		buffers: make(map[string]*SharedBuffer),
		allocate: func(size int) (*sharedMapping, error) {
			return &sharedMapping{bytes: make([]byte, size), post: func(lease string) error { posted = lease; return nil }, close: func() { releases.Add(1) }}, nil
		},
	}
	ctx := context.WithValue(t.Context(), sharedBufferDocumentKey{}, doc)
	b, err := NewSharedBuffer(ctx, 4)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(b.Close)
	if _, err = b.result(t.Context()); !errors.Is(err, ErrSharedBufferUnsupported) {
		t.Fatalf("foreign document: %v", err)
	}
	id, err := b.result(ctx)
	if err != nil {
		t.Fatal(err)
	}
	const lease = "0123456789abcdef0123456789abcdef"
	call := func(method int, token string) any {
		data, _ := json.Marshal(map[string]string{"id": string(id), "lease": token})
		result, err := sharedBufferControl(ctx, &RuntimeRequest{Method: method, Args: &Args{data}})
		if err != nil {
			t.Fatal(err)
		}
		return result
	}
	call(4, "")
	if call(1, lease) != true || posted != lease {
		t.Fatal("view not posted")
	}
	call(2, "wrong")
	if call(1, lease) != false {
		t.Fatal("wrong lease released another borrower's turn")
	}
	call(2, lease)
	if err := b.WithBytes(ctx, func(data []byte) error {
		if call(1, lease) != false {
			t.Fatal("overlapping access")
		}
		doc.retire()
		if releases.Load() != 0 {
			t.Fatal("memory released during Go callback")
		}
		data[0] = 42
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	b.Close()
	if releases.Load() != 1 {
		t.Fatalf("release count %d", releases.Load())
	}
	if err := b.WithBytes(ctx, nil); !errors.Is(err, ErrSharedBufferClosed) {
		t.Fatal(err)
	}
}

func TestSharedBufferUnsupported(t *testing.T) {
	if _, err := NewSharedBuffer(t.Context(), 1024); !errors.Is(err, ErrSharedBufferUnsupported) {
		t.Fatal(err)
	}
	ok, err := sharedBufferControl(t.Context(), &RuntimeRequest{})
	if ok != false || err != nil {
		t.Fatalf("capability: %v %v", ok, err)
	}
}

func TestSharedBufferCallCancellation(t *testing.T) {
	released := make(chan struct{})
	doc := &sharedBufferDocument{
		buffers: make(map[string]*SharedBuffer),
		allocate: func(int) (*sharedMapping, error) {
			return &sharedMapping{bytes: make([]byte, 4), close: func() { close(released) }}, nil
		},
	}
	ctx, cancel := context.WithCancel(context.WithValue(t.Context(), sharedBufferDocumentKey{}, doc))
	b, err := NewSharedBuffer(ctx, 4)
	if err != nil {
		t.Fatal(err)
	}
	cancel()
	select {
	case <-released:
	case <-time.After(2 * time.Second):
		t.Fatal("unpublished allocation outlived its cancelled call")
	}
	if _, err := b.result(ctx); !errors.Is(err, ErrSharedBufferClosed) {
		t.Fatal(err)
	}
}

func TestSharedBufferGoBorrowerWaitsForFrontend(t *testing.T) {
	doc := &sharedBufferDocument{buffers: make(map[string]*SharedBuffer), allocate: func(int) (*sharedMapping, error) {
		return &sharedMapping{bytes: make([]byte, 4), close: func() {}}, nil
	}}
	ctx := context.WithValue(t.Context(), sharedBufferDocumentKey{}, doc)
	b, err := NewSharedBuffer(ctx, 4)
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close()
	if ok, err := b.state.acquire(ctx, "lease"); !ok || err != nil {
		t.Fatal(err)
	}
	wait, cancel := context.WithTimeout(ctx, time.Millisecond)
	defer cancel()
	if err := b.WithBytes(wait, func([]byte) error { t.Fatal("overlapping turns"); return nil }); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatal(err)
	}
	b.state.releaseLease("lease")
	if err := b.WithBytes(ctx, func(data []byte) error { data[0] = 42; return nil }); err != nil {
		t.Fatal(err)
	}
}
