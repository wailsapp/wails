package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"strings"
	"testing"
)

func TestExternalResizeReadyIdentifiesObservation(t *testing.T) {
	var output externalReadyRecordingWriter
	if err := writeExternalResizeReady(&output, 123, "new-run\nnonce", 456); err != nil {
		t.Fatal(err)
	}
	line := output.String()
	if output.calls != 1 || strings.Count(line, "\n") != 1 || !strings.HasPrefix(line, externalResizeReadyPrefix) {
		t.Fatalf("non-atomic marker: %q", line)
	}
	var ready struct {
		PID     int    `json:"pid"`
		Nonce   string `json:"nonce"`
		StartNS int64  `json:"start_ns"`
	}
	if err := json.Unmarshal([]byte(strings.TrimPrefix(line, externalResizeReadyPrefix)), &ready); err != nil {
		t.Fatal(err)
	}
	if ready.PID != 123 || ready.Nonce != "new-run\nnonce" || ready.StartNS != 456 {
		t.Fatalf("ownership changed: %+v", ready)
	}
}

func TestExternalResizeReadyOptInAndWriteFailure(t *testing.T) {
	var output bytes.Buffer
	if err := writeExternalResizeReady(&output, 123, "", 456); err != nil || output.Len() != 0 {
		t.Fatalf("unexpected marker: %q, %v", output.String(), err)
	}
	writer := externalReadyErrorWriter{}
	if err := writeExternalResizeReady(writer, 123, "new-run", 456); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatalf("write failure lost: %v", err)
	}
}

type externalReadyErrorWriter struct{}

func (externalReadyErrorWriter) Write([]byte) (int, error) { return 0, io.ErrClosedPipe }

// A complete marker must reach stdout in one write so concurrent logs cannot split it.
type externalReadyRecordingWriter struct {
	bytes.Buffer
	calls int
}

func (w *externalReadyRecordingWriter) Write(p []byte) (int, error) {
	w.calls++
	return w.Buffer.Write(p)
}
