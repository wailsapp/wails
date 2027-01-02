package commands

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

var pixbufLoaders = filepath.Join("gdk-pixbuf-2.0", "2.10.0", "loaders")

func TestGTKPluginWithoutGTK4ModuleDirectory(t *testing.T) {
	_, hook := runGTKPlugin(t, pixbufLoaders)
	if !strings.Contains(hook, "GDK_PIXBUF_MODULE_FILE") {
		t.Errorf("the AppRun hook does not set GDK_PIXBUF_MODULE_FILE:\n%s", hook)
	}
}

func TestGTKPluginWithoutGDKPixbufLoaders(t *testing.T) {
	output, hook := runGTKPlugin(t)
	if !strings.Contains(output, "skipping GDK PixBuf loaders") {
		t.Errorf("no warning about the missing loader directory:\n%s", output)
	}
	if strings.Contains(hook, "GDK_PIXBUF_MODULE_FILE") {
		t.Errorf("the AppRun hook points at a loader cache that was not bundled:\n%s", hook)
	}
}

// runGTKPlugin runs the embedded plugin for GTK 4 with stubbed tools, against a
// library directory that holds only the given subdirectories and no gtk-4.0.
// It returns the plugin's output and the AppRun hook it wrote.
func runGTKPlugin(t *testing.T, libDirs ...string) (string, string) {
	t.Helper()
	if _, err := exec.LookPath("bash"); err != nil {
		t.Skip("bash not found")
	}
	root := t.TempDir()
	lib := filepath.Join(root, "lib")
	bin := filepath.Join(root, "bin")
	appDir := filepath.Join(root, "AppDir")
	dirs := []string{bin, filepath.Join(root, "share", "glib-2.0", "schemas"),
		filepath.Join(lib, "girepository-1.0")}
	for _, dir := range libDirs {
		dirs = append(dirs, filepath.Join(lib, dir))
	}
	for _, dir := range dirs {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	stubs := map[string]string{
		"pkgconf": `case "$1" in
--variable=schemasdir) echo "` + filepath.Join(root, "share", "glib-2.0", "schemas") + `" ;;
--variable=libdir) echo "` + lib + `" ;;
--variable=exec_prefix) echo /usr ;;
esac`,
		"dpkg-architecture":        `echo x86_64-linux-gnu`,
		"glib-compile-schemas":     `true`,
		"gdk-pixbuf-query-loaders": `true`,
		"linuxdeploy":              `true`,
	}
	for name, body := range stubs {
		if err := os.WriteFile(filepath.Join(bin, name), []byte("#!/usr/bin/env bash\n"+body+"\n"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	plugin := filepath.Join(root, "linuxdeploy-plugin-gtk.sh")
	if err := os.WriteFile(plugin, gtkPlugin, 0o755); err != nil {
		t.Fatal(err)
	}

	cmd := exec.Command("bash", plugin, "--appdir", appDir)
	cmd.Env = append(os.Environ(),
		"PATH="+bin+string(os.PathListSeparator)+os.Getenv("PATH"),
		"DEPLOY_GTK_VERSION=4",
		"LD_GTK_LIBRARY_PATH="+lib,
		"LINUXDEPLOY="+filepath.Join(bin, "linuxdeploy"),
	)
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("plugin failed: %v\n%s", err, output)
	}
	hook, err := os.ReadFile(filepath.Join(appDir, "apprun-hooks", "linuxdeploy-plugin-gtk.sh"))
	if err != nil {
		t.Fatal(err)
	}
	return string(output), string(hook)
}
