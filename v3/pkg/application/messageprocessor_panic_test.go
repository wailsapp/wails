package application

import (
	"context"
	"io"
	"log/slog"
	"strings"
	"testing"
)

// panickingWindow panics on any method call: the embedded Window is nil.
type panickingWindow struct{ Window }

func TestRuntimeCallRecoversPanic(t *testing.T) {
	var handled []*PanicDetails
	var logged []error

	tests := map[string]struct {
		options  Options
		reported func() int
	}{
		"panic handler": {
			options:  Options{PanicHandler: func(d *PanicDetails) { handled = append(handled, d) }},
			reported: func() int { return len(handled) },
		},
		// Without a PanicHandler the call must still not reach the fatal
		// default, which would end this test process.
		"no panic handler": {
			options:  Options{ErrorHandler: func(err error) { logged = append(logged, err) }},
			reported: func() int { return len(logged) },
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			previous := globalApplication
			defer func() { globalApplication = previous }()
			globalApplication = &App{
				options: tt.options,
				windows: map[uint]Window{1: panickingWindow{}},
			}
			globalApplication.Window = newWindowManager(globalApplication)
			processor := NewMessageProcessor(slog.New(slog.NewTextHandler(io.Discard, nil)))

			response, err := processor.HandleRuntimeCallWithIDs(context.Background(), &RuntimeRequest{
				Object:          windowRequest,
				Method:          WindowWidth,
				Args:            &Args{},
				WebviewWindowID: 1,
			})

			if response != nil {
				t.Errorf("response = %v, want nil", response)
			}
			if err == nil || !strings.Contains(err.Error(), "runtime panic detected") {
				t.Errorf("err = %v, want the runtime panic error", err)
			}
			if got := tt.reported(); got != 1 {
				t.Errorf("panic reported %d times, want 1", got)
			}
		})
	}

	if len(handled) == 1 && !strings.Contains(handled[0].StackTrace, "processWindowMethod") {
		t.Errorf("stack trace does not reach the panic site:\n%s", handled[0].StackTrace)
	}
}
