//go:build js && wasm

package clipboard

import (
	"errors"
	"fmt"
	"syscall/js"
	"time"
)

func platformClipboard() *Clipboard {
	return &Clipboard{readNative: browserReadText, writeNative: browserWriteText,
		readFormats: browserReadFormats, writeFormats: browserWriteFormats}
}

// Called only by explicit copy/cut/paste actions. The Ebitengine update loop
// runs in a goroutine, so waiting for a browser promise does not block JS event
// delivery. Permission failures return to the normal editor error path.
func browserClipboardCall(method string, args ...any) (value js.Value, err error) {
	defer func() {
		if caught := recover(); caught != nil {
			err = fmt.Errorf("browser clipboard: %v", caught)
		}
	}()
	navigator := js.Global().Get("navigator")
	c := navigator.Get("clipboard")
	if !c.Truthy() || c.Get(method).Type() != js.TypeFunction {
		return js.Undefined(), ErrUnavailable
	}
	return awaitClipboard(c.Call(method, args...))
}

func awaitClipboard(promise js.Value) (js.Value, error) {
	type result struct {
		value js.Value
		err   error
	}
	done := make(chan result, 1)
	var success, failure js.Func
	release := func() { success.Release(); failure.Release() }
	success = js.FuncOf(func(_ js.Value, args []js.Value) any {
		value := js.Undefined()
		if len(args) > 0 {
			value = args[0]
		}
		done <- result{value: value}
		release()
		return nil
	})
	failure = js.FuncOf(func(_ js.Value, args []js.Value) any {
		message := "permission denied"
		if len(args) > 0 {
			message = args[0].String()
		}
		done <- result{err: fmt.Errorf("browser clipboard: %s", message)}
		release()
		return nil
	})
	promise.Call("then", success, failure)
	timer := time.NewTimer(3 * time.Second)
	defer timer.Stop()
	select {
	case r := <-done:
		return r.value, r.err
	case <-timer.C:
		return js.Undefined(), fmt.Errorf("browser clipboard permission request timed out")
	}
}

func browserReadText() (string, error) {
	value, err := browserClipboardCall("readText")
	if err != nil {
		return "", err
	}
	text := value.String()
	if len(text) > maxClipboardBytes {
		return "", fmt.Errorf("clipboard contents exceed limit")
	}
	return text, nil
}

func browserWriteText(value string) error {
	if len(value) > maxClipboardBytes {
		return fmt.Errorf("clipboard contents exceed limit")
	}
	_, err := browserClipboardCall("writeText", value)
	return err
}

func browserReadFormats(preferred []string) (string, []byte, error) {
	items, err := browserClipboardCall("read")
	if err != nil {
		if !errors.Is(err, ErrUnavailable) {
			return "", nil, err
		}
		value, fallback := browserReadText()
		return "text/plain", []byte(value), fallback
	}
	for _, mime := range preferred {
		if mime != "text/plain" && mime != "text/html" {
			continue
		}
		for i := 0; i < items.Length(); i++ {
			item := items.Index(i)
			if !item.Get("types").Call("includes", mime).Bool() {
				continue
			}
			blob, err := awaitClipboard(item.Call("getType", mime))
			if err != nil {
				return "", nil, err
			}
			if blob.Get("size").Int() > maxClipboardBytes {
				return "", nil, fmt.Errorf("clipboard contents exceed limit")
			}
			text, err := awaitClipboard(blob.Call("text"))
			if err != nil {
				return "", nil, err
			}
			return mime, []byte(text.String()), nil
		}
	}
	return "", nil, ErrUnavailable
}

func browserWriteFormats(formats map[string][]byte) (err error) {
	defer func() {
		if caught := recover(); caught != nil {
			err = fmt.Errorf("browser clipboard: %v", caught)
		}
	}()
	constructor := js.Global().Get("ClipboardItem")
	if constructor.Type() != js.TypeFunction {
		if plain, ok := formats["text/plain"]; ok {
			return browserWriteText(string(plain))
		}
		return ErrUnavailable
	}
	data := make(map[string]any)
	for _, mime := range []string{"text/plain", "text/html"} {
		if value, ok := formats[mime]; ok {
			if len(value) > maxClipboardBytes {
				return fmt.Errorf("clipboard contents exceed limit")
			}
			data[mime] = js.Global().Get("Blob").New([]any{string(value)}, map[string]any{"type": mime})
		}
	}
	if len(data) == 0 {
		return ErrUnavailable
	}
	_, err = browserClipboardCall("write", []any{constructor.New(data)})
	return err
}
