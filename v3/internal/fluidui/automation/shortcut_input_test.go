package automation

import (
	"encoding/json"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"testing"
)

func TestApplicationShortcutInputValidatesAndDispatches(t *testing.T) {
	events, err := validateInput(json.RawMessage(`{"events":[{"type":"key","key":"s","meta":true},{"type":"key","key":"d","control":true}]}`))
	if err != nil {
		t.Fatal(err)
	}
	app := fluidui.NewUI()
	var keys []fluidui.Key
	app.OnKey = func(key fluidui.Key, mods fluidui.Modifiers) bool {
		if !mods.Meta && !mods.Control {
			t.Fatal("shortcut modifiers missing")
		}
		keys = append(keys, key)
		return true
	}
	for _, event := range events {
		if err := dispatchInput(app, event); err != nil {
			t.Fatal(err)
		}
	}
	if len(keys) != 2 || keys[0] != fluidui.KeyS || keys[1] != fluidui.KeyD {
		t.Fatalf("shortcut dispatch: %v", keys)
	}
}
