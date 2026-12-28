package automation

import (
	"encoding/json"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"testing"
)

func TestMixedCheckboxComponentInspection(t *testing.T) {
	app := fluidui.NewUI()
	request := json.RawMessage(`{"widgets":[{"id":"all","kind":"checkbox","indeterminate":true}]}`)
	if err := editComponents(app, "add_components", request); err != nil {
		t.Fatal(err)
	}
	if state := app.Inspect()[0]; !state.Indeterminate || state.Checked {
		t.Fatalf("automation component lost mixed state: %+v", state)
	}
}
