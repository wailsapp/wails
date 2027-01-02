package commands

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/pterm/pterm"
	"github.com/wailsapp/wails/v3/internal/flags"
	"github.com/wailsapp/wails/v3/internal/wake/manifest"
	"github.com/wailsapp/wails/v3/internal/wake/pipeline"
)

func TestOldProgramPathNotices(t *testing.T) {
	for name, test := range map[string]struct {
		command string
		warn    bool
	}{
		"env":                   {"Exec=/usr/bin/env MODE=desktop /usr/local/bin/example %u", true},
		"shell":                 {`Exec=sh -c "/usr/local/bin/example --quiet"`, true},
		"quoted shell":          {`Exec="/bin/sh" -c "/usr/local/bin/example"`, true},
		"updated by packaging":  {"Exec=/usr/local/bin/example %u", false},
		"new path":              {"Exec=env MODE=desktop /usr/bin/example %u", false},
		"another program":       {"Exec=env /usr/local/bin/example-launcher", false},
		"a name with a space":   {`Exec="/usr/local/bin/example helper" %u`, false},
		"env and a space":       {`Exec=env "/usr/local/bin/example helper" %u`, false},
		"env and quotes":        {`Exec=env "/usr/local/bin/example" %u`, true},
		"quotes in a shell":     {`Exec=sh -c "exec \\"/usr/local/bin/example\\" --quiet"`, true},
		"one escape in a shell": {`Exec=sh -c "exec \"/usr/local/bin/example\" --quiet"`, true},
		"another directory":     {"Exec=env /opt/usr/local/bin/example", false},
		"comment":               {"# Exec=env /usr/local/bin/example\nExec=example", false},
		"TryExec with a space":  {"TryExec=/usr/local/bin/example helper\nExec=example", false},
	} {
		t.Run(name, func(t *testing.T) {
			handler, spec := linuxPackageFixture(t)
			handler.config = manifest.Config{}
			handler.config.Targets.Linux.DesktopEntry = "my.desktop"
			if err := os.WriteFile(filepath.Join(handler.root, "my.desktop"), []byte("[Desktop Entry]\n"+test.command+"\n"), 0o644); err != nil {
				t.Fatal(err)
			}
			rpm, appImage, template := spec, spec, spec
			rpm.Format, appImage.Format, template.Config.Template = "rpm", "appimage", "package.yaml"
			notices := handler.oldProgramPathNotices(spec, rpm)
			if !test.warn {
				if len(notices) != 0 {
					t.Fatalf("got %q", notices)
				}
				return
			}
			if len(notices) != 1 || !strings.HasPrefix(notices[0], "my.desktop starts /usr/local/bin/example,") {
				t.Fatalf("got %q", notices)
			}
			if remark := handler.Remark(t.Context(), pipeline.Node{Kind: pipeline.PackageArtifact, Spec: spec}); !strings.Contains(remark, notices[0]) {
				t.Errorf("a hook is told %q", remark)
			}
			if notices := handler.oldProgramPathNotices(appImage, template); len(notices) != 0 {
				t.Errorf("an AppImage and a template got %q", notices)
			}
		})
	}
}

func TestToolPackageWarnsAboutOldProgramPath(t *testing.T) {
	for name, test := range map[string]struct {
		destination, command string
		warn                 bool
	}{
		"custom EXEC":      {"/usr/bin/example", "/usr/local/bin/example --flag", true},
		"default EXEC":     {"/usr/bin/example", "example", false},
		"old nfpm.yaml":    {"/usr/local/bin/example", "/usr/local/bin/example", false},
		"into a directory": {"/usr/bin/", "/usr/local/bin/example", true},
		"old directory":    {"/usr/local/bin/", "/usr/local/bin/example", false},
	} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			t.Chdir(dir)
			for file, data := range map[string]string{
				"example":         "program",
				"example.desktop": "[Desktop Entry]\nExec=" + test.command + "\n",
				"nfpm.yaml": "name: example\narch: amd64\nversion: 1.0.0\nmaintainer: Me <me@example.com>\ncontents:\n" +
					"  - {src: ./example, dst: " + test.destination + "}\n" +
					"  - {src: ./example.desktop, dst: /usr/share/applications/example.desktop}\n",
			} {
				if err := os.WriteFile(file, []byte(data), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			var output bytes.Buffer
			previous, enabled := pterm.Warning.Writer, pterm.Output
			pterm.Warning.Writer, pterm.Output = &output, true // an earlier test can have turned output off
			t.Cleanup(func() { pterm.Warning.Writer, pterm.Output = previous, enabled })
			if err := ToolPackage(&flags.ToolPackage{Format: "deb", ExecutableName: "example", ConfigPath: "nfpm.yaml", Out: dir}); err != nil {
				t.Fatal(err)
			}
			if _, err := os.Stat(filepath.Join(dir, "example.deb")); err != nil {
				t.Fatal(err)
			}
			if got := strings.Contains(output.String(), "/usr/local/bin/example"); got != test.warn {
				t.Errorf("warned: %v, want %v: %s", got, test.warn, output.String())
			}
		})
	}
}
