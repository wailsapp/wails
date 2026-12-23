package atspi

import (
	"errors"
	"testing"
)

func TestNativeWindowStateIsInSnapshotAndCache(t *testing.T) {
	for _, active := range []bool{true, false} {
		entries, order, err := buildSnapshot(testNodes(), Options{Name: "Window", Active: active})
		if err != nil {
			t.Fatal(err)
		}
		adapter := &Adapter{entries: entries, order: order}
		for _, path := range order {
			states, err := (&accessible{adapter, path}).GetState()
			if err != nil {
				t.Fatal(err)
			}
			want := active && path == windowPath
			cached := adapter.cacheItem(path, entries[path]).States
			if (states[0]&(1<<1) != 0) != want || cached[0] != states[0] {
				t.Fatalf("active state at %s: live=%v cache=%v want=%t", path, states, cached, want)
			}
		}
	}
	closed := &Adapter{closed: true}
	if !errors.Is(closed.SetActive(true), ErrClosed) {
		t.Fatal("closed adapter accepted native window state")
	}
}
