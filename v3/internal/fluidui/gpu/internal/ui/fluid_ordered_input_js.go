package ui

import (
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/internal/hostinput"
	"syscall/js"
)

func captureKey(e js.Value, down bool) {
	k, _ := eventToKeys(e)
	if k < 0 {
		return
	}
	text := ""
	if down && isKeyString(e.Get("key").String()) {
		text = e.Get("key").String()
	}
	target := e.Get("target")
	textOwned := target.Truthy() && target.Get("id").String() == "ebitengine-textinput"
	event := hostinput.Event{Key: int(k), Code: e.Get("code").String(), Text: text, Down: down, Repeat: e.Get("repeat").Bool(), Control: e.Get("ctrlKey").Bool(), Shift: e.Get("shiftKey").Bool(), Alt: e.Get("altKey").Bool(), Meta: e.Get("metaKey").Bool(), TextOwned: textOwned, CommandOwned: e.Get("commandOwned").Truthy(), Composing: e.Get("isComposing").Bool() || e.Get("compositionOwned").Truthy(), Passthrough: e.Get("passthrough").Truthy()}
	hostinput.Publish(&event, nil)
}

// Browser lifetime revocation is independent of key chronology and touch epochs.
func init() {
	revoke := js.FuncOf(func(this js.Value, args []js.Value) any { hostinput.Cancel(); return nil })
	js.Global().Call("addEventListener", "blur", revoke)
	js.Global().Call("addEventListener", "pagehide", revoke)
	document.Call("addEventListener", "visibilitychange", js.FuncOf(func(this js.Value, args []js.Value) any {
		if document.Get("hidden").Bool() {
			hostinput.Cancel()
		}
		return nil
	}))
}

// BrowserKey shares Ebitengine's existing key mapping with native edit
// commands, so the two ordered paths cannot disagree about a physical key.
func BrowserKey(e js.Value) int { key, _ := eventToKeys(e); return int(key) }
