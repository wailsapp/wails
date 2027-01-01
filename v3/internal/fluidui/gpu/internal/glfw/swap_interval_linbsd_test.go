//go:build (freebsd || linux || netbsd) && !android

package glfw

import (
	"errors"
	"testing"
)

func TestSwapIntervalCache(t *testing.T) {
	var cache swapIntervalCache
	calls := 0
	setter := func() error { calls++; return nil }
	for _, interval := range []int{0, 0, 1, 1, 0, 0} {
		if _, err := cache.apply(interval, setter); err != nil {
			t.Fatal(err)
		}
	}
	if calls != 3 {
		t.Fatalf("unchanged values reached driver: %d calls", calls)
	}
	cache.invalidate()
	if changed, err := cache.apply(0, setter); !changed || err != nil || calls != 4 {
		t.Fatalf("context/monitor invalidation lost: changed=%t err=%v calls=%d", changed, err, calls)
	}
	cache.invalidate()
	if _, err := cache.apply(0, func() error { cache.invalidate(); return setter() }); err != nil {
		t.Fatal(err)
	}
	if changed, err := cache.apply(0, setter); !changed || err != nil || calls != 6 {
		t.Fatalf("concurrent invalidation lost: changed=%t err=%v calls=%d", changed, err, calls)
	}
}

func TestSwapIntervalCacheRetriesFailedSet(t *testing.T) {
	var cache swapIntervalCache
	failed := errors.New("driver refused interval")
	if changed, err := cache.apply(1, func() error { return failed }); changed || !errors.Is(err, failed) {
		t.Fatalf("failed setter cached: changed=%t err=%v", changed, err)
	}
	if changed, err := cache.apply(1, func() error { return nil }); !changed || err != nil {
		t.Fatalf("failed setter was not retried: changed=%t err=%v", changed, err)
	}
}

func TestContextBindingInvalidatesSwapInterval(t *testing.T) {
	wasInitialized, previous := _glfw.initialized, _glfw.currentContext
	defer func() { _glfw.initialized, _glfw.currentContext = wasInitialized, previous }()
	_glfw.initialized, _glfw.currentContext = true, nil
	var window Window
	window.context.client = OpenGLAPI
	window.context.makeCurrent = func(*Window) error { return nil }
	window.platform.swapInterval.apply(1, func() error { return nil })
	if err := window.MakeContextCurrent(); err != nil {
		t.Fatal(err)
	}
	if changed, err := window.platform.swapInterval.apply(1, func() error { return nil }); !changed || err != nil {
		t.Fatalf("new context reused stale interval: changed=%t err=%v", changed, err)
	}
	window.InvalidateSwapInterval()
	if changed, err := window.platform.swapInterval.apply(1, func() error { return nil }); !changed || err != nil {
		t.Fatalf("monitor/fullscreen invalidation failed: changed=%t err=%v", changed, err)
	}
}
