//go:build js && wasm

package cjk

import (
	"fmt"
	"syscall/js"
)

const cacheName = "fluidui-fonts-v1"

// Fetch starts loading the font from url and returns at once; it never blocks
// the caller. It tries the browser Cache API first, otherwise downloads the
// file, verifies SHA256 and stores it in the cache. A cached copy that fails
// verification is ignored. done runs once, on a separate goroutine, with
// verified bytes or an error; callers apply the result on their own UI goroutine.
func Fetch(url string, done func([]byte, error)) {
	go func() {
		data, err := load(url)
		done(data, err)
	}()
}

func load(url string) ([]byte, error) {
	global := js.Global()
	caches := global.Get("caches")
	var cache js.Value
	if !caches.IsUndefined() && !caches.IsNull() {
		if c, err := await(caches.Call("open", cacheName)); err == nil {
			cache = c
		}
	}
	if cache.Truthy() {
		if hit, err := await(cache.Call("match", url)); err == nil && hit.Truthy() {
			if data, err := body(hit); err == nil && Verify(data) == nil {
				return data, nil
			}
		}
	}
	resp, err := await(global.Call("fetch", url))
	if err != nil {
		return nil, fmt.Errorf("cjk font: %s: %w", url, err)
	}
	if !resp.Get("ok").Bool() {
		return nil, fmt.Errorf("cjk font: %s: HTTP %d", url, resp.Get("status").Int())
	}
	data, err := body(resp)
	if err != nil {
		return nil, fmt.Errorf("cjk font: %s: %w", url, err)
	}
	if err := Verify(data); err != nil {
		return nil, fmt.Errorf("%s: %w", url, err)
	}
	if cache.Truthy() {
		// Best effort: a full or disabled cache only costs a re-download later.
		array := global.Get("Uint8Array").New(len(data))
		js.CopyBytesToJS(array, data)
		_, _ = await(cache.Call("put", url, global.Get("Response").New(array)))
	}
	return data, nil
}

func body(resp js.Value) ([]byte, error) {
	buf, err := await(resp.Call("arrayBuffer"))
	if err != nil {
		return nil, err
	}
	array := js.Global().Get("Uint8Array").New(buf)
	data := make([]byte, array.Get("length").Int())
	js.CopyBytesToGo(data, array)
	return data, nil
}

// await blocks the calling goroutine, not the browser, until the promise settles.
func await(promise js.Value) (js.Value, error) {
	type result struct {
		value js.Value
		err   error
	}
	ch := make(chan result, 1)
	ok := js.FuncOf(func(_ js.Value, args []js.Value) any {
		ch <- result{value: args[0]}
		return nil
	})
	bad := js.FuncOf(func(_ js.Value, args []js.Value) any {
		msg := "rejected"
		if len(args) > 0 {
			msg = args[0].Call("toString").String()
		}
		ch <- result{err: fmt.Errorf("%s", msg)}
		return nil
	})
	defer ok.Release()
	defer bad.Release()
	promise.Call("then", ok, bad)
	r := <-ch
	return r.value, r.err
}
