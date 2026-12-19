// Run with go run ./tests/shared-buffer from v3 on a Windows desktop.
package main

import (
	"context"
	_ "embed"
	"errors"
	"fmt"
	"net/http"
	"os"
	"sync/atomic"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
)

//go:embed index.html
var page string

type Frames struct {
	current atomic.Pointer[application.SharedBuffer]
	pending chan struct{}
	resumed chan struct{}
}

func (s *Frames) Open(ctx context.Context) (*application.SharedBuffer, error) {
	buf, err := application.NewSharedBuffer(ctx, 4)
	if err != nil {
		return nil, err
	}
	if err := buf.WithBytes(ctx, func(bytes []byte) error { bytes[0] = 42; return nil }); err != nil {
		buf.Close()
		return nil, err
	}
	s.current.Store(buf)
	return buf, nil
}

// Hold one result across a reload. The replacement page releases this call
// only after observing retirement of the previous document's native mapping.
func (s *Frames) OpenDelayed(ctx context.Context) (*application.SharedBuffer, error) {
	buf, err := s.Open(ctx)
	if err != nil {
		return nil, err
	}
	close(s.pending)
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-s.resumed:
		return buf, nil
	}
}

func (s *Frames) WaitForAllocation() { <-s.pending }
func (s *Frames) Resume()            { close(s.resumed) }

func (s *Frames) Read(ctx context.Context) (int, error) {
	value := 0
	err := s.current.Load().WithBytes(ctx, func(bytes []byte) error { value = int(bytes[0]); return nil })
	return value, err
}

func (s *Frames) Closed(ctx context.Context) bool {
	_, err := s.Read(ctx)
	return errors.Is(err, application.ErrSharedBufferClosed)
}

func main() {
	var app *application.App
	var passed atomic.Bool
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, page)
	})
	mux.HandleFunc("/done", func(w http.ResponseWriter, r *http.Request) {
		if message := r.URL.Query().Get("error"); message != "" {
			fmt.Fprintln(os.Stderr, message)
		} else {
			passed.Store(true)
		}
		w.WriteHeader(http.StatusNoContent)
		app.Quit()
	})
	app = application.New(application.Options{Name: "Shared buffer probe", Services: []application.Service{application.NewService(&Frames{pending: make(chan struct{}), resumed: make(chan struct{})})}, Assets: application.AssetOptions{Handler: mux}})
	app.Window.New()
	deadline := time.AfterFunc(30*time.Second, func() { fmt.Fprintln(os.Stderr, "shared buffer probe timed out"); os.Exit(1) })
	err := app.Run()
	deadline.Stop()
	if err != nil || !passed.Load() {
		fmt.Fprintln(os.Stderr, "shared buffer probe failed", err)
		os.Exit(1)
	}
	fmt.Println("PASS: shared buffer round trip, explicit close, navigation cleanup")
}
