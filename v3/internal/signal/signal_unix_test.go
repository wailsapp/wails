//go:build unix

package signal

import (
	"bytes"
	"log/slog"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDefaults(t *testing.T) {
	handler := NewSignalHandler(func() {})
	assert.Equal(t, 3, handler.MaxSignal)
	assert.Equal(t, slog.LevelInfo, handler.LogLevel)
	assert.NotNil(t, handler.Logger)
	assert.Equal(t, "Received signal: interrupt. Quitting...\n", handler.ExitMessage(os.Interrupt))
}

// The signal is sent to this test process, which Start has made catch it.
func TestFirstSignalRunsCleanup(t *testing.T) {
	var log bytes.Buffer
	done := make(chan struct{})
	handler := NewSignalHandler(func() { close(done) })
	handler.Logger = slog.New(slog.NewTextHandler(&log, nil))
	handler.ExitMessage = func(sig os.Signal) string { return "bye " + sig.String() }
	handler.Start()
	// Start never unregisters, so give the signals back to the process.
	t.Cleanup(func() { signal.Reset(os.Interrupt, syscall.SIGTERM) })
	require.NoError(t, syscall.Kill(os.Getpid(), syscall.SIGTERM))
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("cleanup did not run")
	}
	assert.True(t, strings.Contains(log.String(), `msg="bye terminated"`), log.String())
}
