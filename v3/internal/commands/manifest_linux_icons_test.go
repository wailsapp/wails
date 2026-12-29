package commands

import (
	"archive/tar"
	"bytes"
	"fmt"
	"image/png"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// debIcons reads the hicolor icons in a .deb's payload, by size directory.
func debIcons(t *testing.T, data []byte, binary string) map[string][]byte {
	t.Helper()
	archive := tar.NewReader(bytes.NewReader(debTarMember(t, data, "data.tar.gz")))
	icons := map[string][]byte{}
	for {
		entry, err := archive.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		name := strings.TrimPrefix(entry.Name, "./")
		if dir, ok := strings.CutPrefix(name, "usr/share/icons/hicolor/"); ok && strings.HasSuffix(dir, "/apps/"+binary+".png") {
			contents, err := io.ReadAll(archive)
			if err != nil {
				t.Fatal(err)
			}
			icons[strings.Split(dir, "/")[0]] = contents
		}
	}
	return icons
}

// A Linux package from fresh build assets has every hicolor icon the nfpm
// template lists, made from appicon.png at its size, even when the project
// never generated build/linux/icons.
func TestLinuxPackageGeneratesHicolorIcons(t *testing.T) {
	handler, spec := linuxPackageFixture(t)
	if _, err := handler.packageLinux(t.Context(), spec); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(handler.root, spec.Output))
	if err != nil {
		t.Fatal(err)
	}
	icons := debIcons(t, data, spec.Project.BinaryName)
	for _, size := range []string{"16x16", "32x32", "48x48", "64x64", "128x128", "256x256", "512x512"} {
		icon, ok := icons[size]
		if !ok {
			t.Errorf("missing the %s icon", size)
			continue
		}
		img, err := png.Decode(bytes.NewReader(icon))
		if err != nil {
			t.Errorf("%s: %v", size, err)
			continue
		}
		if got := fmt.Sprintf("%dx%d", img.Bounds().Dx(), img.Bounds().Dy()); got != size {
			t.Errorf("the %s icon is %s", size, got)
		}
	}
}

// A project with its own build/linux/icons ships those, unchanged.
func TestLinuxPackageKeepsTheProjectsIcons(t *testing.T) {
	handler, spec := linuxPackageFixture(t)
	// The project's own icons are in its build directory, not in the
	// generated assets the packager is given.
	dir := filepath.Join(handler.root, "build", "linux", "icons")
	appicon, err := os.ReadFile(filepath.Join(handler.root, spec.Assets, "appicon.png"))
	if err != nil {
		t.Fatal(err)
	}
	if err := generateLinuxIcons(appicon, []int{16, 32, 48, 64, 128, 256, 512}, dir); err != nil {
		t.Fatal(err)
	}
	own := []byte("the project's own 16x16 icon")
	if err := os.WriteFile(filepath.Join(dir, "16x16.png"), own, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := handler.packageLinux(t.Context(), spec); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(handler.root, spec.Output))
	if err != nil {
		t.Fatal(err)
	}
	if got := debIcons(t, data, spec.Project.BinaryName)["16x16"]; !bytes.Equal(got, own) {
		t.Fatalf("the 16x16 icon is not the project's own: %d bytes", len(got))
	}
}

// An icon the packager cannot inspect is an error, not a reason to replace
// the project's icons.
func TestLinuxPackageReportsAnUnreadableIcon(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("a Windows directory mode does not stop reading it")
	}
	if os.Getuid() == 0 {
		t.Skip("root can read any directory")
	}
	handler, spec := linuxPackageFixture(t)
	dir := filepath.Join(handler.root, "build", "linux", "icons")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(dir, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(dir, 0o755) })
	_, err := handler.packageLinux(t.Context(), spec)
	if err == nil || !strings.Contains(err.Error(), "16x16.png") {
		t.Fatalf("err = %v, want an error that names the icon", err)
	}
}

// A missing icon does not hide an error on a later one.
func TestLinuxPackageChecksEveryIcon(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symbolic links need extra rights on Windows")
	}
	handler, spec := linuxPackageFixture(t)
	dir := filepath.Join(handler.root, "build", "linux", "icons")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	// 16x16.png is missing; 32x32.png is a link to itself.
	if err := os.Symlink("32x32.png", filepath.Join(dir, "32x32.png")); err != nil {
		t.Fatal(err)
	}
	_, err := handler.packageLinux(t.Context(), spec)
	if err == nil || !strings.Contains(err.Error(), "32x32.png") {
		t.Fatalf("err = %v, want an error that names 32x32.png", err)
	}
}
