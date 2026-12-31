//go:build !production

package view

import (
	"strings"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// A required date on a new record has no day yet. Its form says it is required when
// it is sent; the field itself shows empty, rather than refusing the value it is given
// and leaving the view unbuilt.
func TestARequiredDateStartsEmpty(t *testing.T) {
	day := fluidui.NewProperty("")
	b := NewBindings()
	Bind(b, "t.day", day)
	view, err := load(t, wrap(`{"id": "d", "type": "date", "props": {"label": "Starts", "required": true}, "bindings": {"value": {"source": "t.day", "mode": "twoWay"}}}`), b)
	if err != nil {
		t.Fatal(err)
	}
	failures := make(chan error, 4)
	view.onError = func(err error) { failures <- err }
	if _, err := mountWithin(t, view, 10*time.Second); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(view.dispose)
	select {
	case err := <-failures:
		t.Fatalf("an empty required date was refused: %v", err)
	case <-time.After(200 * time.Millisecond):
	}
	selection, err := view.native.UI.DatePickerSelection(view.control("d").ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(selection.Dates) != 0 {
		t.Fatalf("the date shows %v", selection.Dates)
	}
}

// A value the view binds can fail as it is first shown, while the view is being built.
// The view is still built, and the failure is told of once it is, rather than waiting
// for the lock the build holds.
func TestAValueThatFailsAsTheViewIsBuiltIsToldOfOnceItIs(t *testing.T) {
	b := NewBindings()
	Bind(b, "t.day", fluidui.NewProperty("next Tuesday"))
	view, err := load(t, wrap(`{"id": "d", "type": "calendar", "bindings": {"value": {"source": "t.day", "mode": "twoWay"}}}`), b)
	if err != nil {
		t.Fatal(err)
	}
	failures := make(chan error, 4)
	view.onError = func(err error) { failures <- err }
	if _, err := mountWithin(t, view, 10*time.Second); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(view.dispose)
	select {
	case err := <-failures:
		if !strings.Contains(err.Error(), "next Tuesday") {
			t.Fatalf("the view told of %v", err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("the failure was never told of")
	}
}

// mountWithin builds a view, failing the test rather than hanging when it does not
// finish.
func mountWithin(t *testing.T, view *View, limit time.Duration) (any, error) {
	t.Helper()
	type built struct {
		native any
		err    error
	}
	done := make(chan built, 1)
	go func() {
		native, err := view.mount()
		done <- built{native, err}
	}()
	select {
	case result := <-done:
		return result.native, result.err
	case <-time.After(limit):
		t.Fatalf("the view was not built within %v", limit)
		return nil, nil
	}
}
