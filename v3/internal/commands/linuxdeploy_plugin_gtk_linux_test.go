package commands

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestGTKPluginWithoutGTK4ModuleDirectory(t *testing.T) {
	if _, err := exec.LookPath("bash"); err != nil {
		t.Skip("bash not found")
	}
	root := t.TempDir()
	lib := filepath.Join(root, "lib")
	bin := filepath.Join(root, "bin")
	appDir := filepath.Join(root, "AppDir")
	for _, dir := range []string{
		bin,
		filepath.Join(root, "share", "glib-2.0", "schemas"),
		filepath.Join(lib, "girepository-1.0"),
		filepath.Join(lib, "gdk-pixbuf-2.0", "2.10.0", "loaders"),
	} {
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
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("plugin failed: %v\n%s", err, output)
	}
}
