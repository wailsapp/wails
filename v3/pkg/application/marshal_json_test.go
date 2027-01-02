package application

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// panickingJSON stands in for a value that another goroutine changes while it
// is being encoded, which makes encoding/json panic (#6587).
type panickingJSON struct{}

func (panickingJSON) MarshalJSON() ([]byte, error) { panic("changed while encoding") }

type panickingJSONService struct{ calls int }

func (s *panickingJSONService) Panics() panickingJSON { s.calls++; return panickingJSON{} }

func (s *panickingJSONService) Fails() any { s.calls++; return func() {} }

type callErrorJSON struct{}

func (callErrorJSON) MarshalJSON() ([]byte, error) {
	return nil, &CallError{Kind: RuntimeError, Message: "from MarshalJSON"}
}

func (s *panickingJSONService) FailsWithCallError() callErrorJSON { s.calls++; return callErrorJSON{} }

// setupMarshalTest installs an application that records panics and errors. The
// default panic handler is fatal, so reaching it would end the test process.
func setupMarshalTest(t *testing.T, level slog.Level) (*HTTPTransport, *panickingJSONService, *[]*PanicDetails) {
	t.Helper()
	previous := globalApplication
	t.Cleanup(func() { globalApplication = previous })

	var panics []*PanicDetails
	logger := slog.New(slog.NewTextHandler(io.Discard, &slog.HandlerOptions{Level: level}))
	globalApplication = &App{
		Logger:  logger,
		options: Options{PanicHandler: func(d *PanicDetails) { panics = append(panics, d) }},
	}
	globalApplication.Window = newWindowManager(globalApplication)
	globalApplication.bindings = NewBindings(nil, nil)
	service := &panickingJSONService{}
	if err := globalApplication.bindings.Add(NewService(service)); err != nil {
		t.Fatal(err)
	}
	return &HTTPTransport{logger: logger, messageProcessor: NewMessageProcessor(logger)}, service, &panics
}

func callForMarshalTest(t *testing.T, transport *HTTPTransport, method string) *httptest.ResponseRecorder {
	t.Helper()
	body, err := json.Marshal(map[string]any{
		"object": callRequest,
		"method": CallBinding,
		"args": map[string]any{
			"call-id":    "1",
			"methodName": "github.com/wailsapp/wails/v3/pkg/application.panickingJSONService." + method,
			"args":       []any{},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	recorder := httptest.NewRecorder()
	transport.processBody(testAssetRW(recorder), testAssetReq(httptest.NewRequest(http.MethodPost, "/wails/runtime", nil)), body)
	return recorder
}

func TestCallResultThatCannotBeEncodedRejectsTheCall(t *testing.T) {
	for name, tt := range map[string]struct {
		method     string
		level      slog.Level
		wantPanics int
	}{
		"panics":                    {"Panics", slog.LevelInfo, 1},
		"panics with debug logging": {"Panics", slog.LevelDebug, 2},
		"fails":                     {"Fails", slog.LevelInfo, 0},
		"fails with a call error":   {"FailsWithCallError", slog.LevelInfo, 0},
	} {
		t.Run(name, func(t *testing.T) {
			transport, service, panics := setupMarshalTest(t, tt.level)

			response := callForMarshalTest(t, transport, tt.method)

			if service.calls != 1 {
				t.Fatalf("bound method called %d times, want 1", service.calls)
			}
			if response.Code != http.StatusUnprocessableEntity {
				t.Errorf("status = %d, want %d", response.Code, http.StatusUnprocessableEntity)
			}
			// A JSON body would be read as an error returned by the method.
			if got := response.Header().Get("Content-Type"); got != "text/plain" {
				t.Errorf("Content-Type = %q, want text/plain", got)
			}
			if !strings.Contains(response.Body.String(), "JSON") {
				t.Errorf("body = %q, want it to explain the JSON failure", response.Body.String())
			}
			if len(*panics) != tt.wantPanics {
				t.Errorf("PanicHandler ran %d times, want %d", len(*panics), tt.wantPanics)
			}
		})
	}
}

// The debug log encodes the result as well. A failure there must not turn a
// successful call into a rejected one.
func TestDebugLoggingCannotFailACall(t *testing.T) {
	transport, _, _ := setupMarshalTest(t, slog.LevelDebug)

	result, err := transport.messageProcessor.HandleRuntimeCallWithIDs(context.Background(), &RuntimeRequest{
		Object: callRequest,
		Method: CallBinding,
		Args:   &Args{[]byte(`{"call-id":"1","methodName":"github.com/wailsapp/wails/v3/pkg/application.panickingJSONService.Panics","args":[]}`)},
	})

	if err != nil {
		t.Fatalf("err = %v, want nil", err)
	}
	if _, ok := result.(panickingJSON); !ok {
		t.Errorf("result = %T, want panickingJSON", result)
	}
}

func TestEventThatPanicsWhileEncodingIsReported(t *testing.T) {
	_, _, panics := setupMarshalTest(t, slog.LevelInfo)

	if got := (&CustomEvent{Name: "bad", Data: panickingJSON{}}).ToJSON(); got != "" {
		t.Errorf("ToJSON() = %q, want an empty string", got)
	}
	if len(*panics) != 1 {
		t.Errorf("PanicHandler ran %d times, want 1", len(*panics))
	}
}
