package fluidui

import (
	"errors"
	"testing"
	"time"
)

// An error from a goroutine of the application's own reaches OnActionError as an
// action's would, named as the caller named it.
func TestReportErrorReachesOnActionError(t *testing.T) {
	ui := NewUI()
	heardOn := make(chan *ActionError, 1)
	ui.OnActionError = func(e *ActionError) bool { heardOn <- e; return true }
	sentinel := errors.New("the sync server did not answer")
	go func() {
		if !ui.ReportError("sync", sentinel) {
			t.Error("ReportError refused an open window")
		}
	}()
	deadline := time.After(5 * time.Second)
	for {
		ui.Flush()
		select {
		case e := <-heardOn:
			if e.Action != "sync" || !errors.Is(e, sentinel) {
				t.Fatalf("heard %v, want the sync error", e)
			}
			if !ui.ReportError("nothing", nil) {
				t.Fatal("a nil error was refused")
			}
			return
		case <-deadline:
			t.Fatal("OnActionError never heard the error")
		default:
			time.Sleep(5 * time.Millisecond)
		}
	}
}
