package appimage

import (
	"path/filepath"
	"runtime"
	"testing"
)

func TestToolCacheDirIsSharedByProjects(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CACHE_HOME", filepath.Join(home, "cache"))
	t.Setenv("LocalAppData", filepath.Join(home, "cache"))
	want := filepath.Join(home, "cache", "wails", "tools", "appimage")
	if runtime.GOOS == "darwin" {
		want = filepath.Join(home, "Library", "Caches", "wails", "tools", "appimage")
	}
	if got := ToolCacheDir("project-a"); got != want {
		t.Fatalf("ToolCacheDir = %q, want %q", got, want)
	}
	if ToolCacheDir("project-a") != ToolCacheDir("project-b") {
		t.Fatal("two projects got different tool caches")
	}
}

func TestToolCacheDirFallsBackWithoutUserCache(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("os.UserCacheDir only fails on Linux when HOME and XDG_CACHE_HOME are unset")
	}
	t.Setenv("HOME", "")
	t.Setenv("XDG_CACHE_HOME", "")
	if got := ToolCacheDir("fallback"); got != "fallback" {
		t.Fatalf("ToolCacheDir = %q, want fallback", got)
	}
}
