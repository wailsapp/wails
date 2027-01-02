package commands

import (
	"os"
	"path/filepath"
)

// nativeEditorSettings are the files that let an editor's Go tooling work on a native
// project on a computer without the GTK 4 and WebKitGTK development files. wails3 build,
// dev and shot set the experimental fluidui tag on Linux, which has the program load GTK
// and WebKitGTK rather than link them. Plain go build, go vet and gopls need it too:
// without it they stop with a pkg-config error. It does nothing on Windows or macOS.
//
// Dotfiles cannot be embedded in a template, so they are written here.
var nativeEditorSettings = map[string]string{
	filepath.Join(".vscode", "settings.json"): `{
  "go.buildTags": "fluidui",
  "gopls": {
    "build.buildFlags": ["-tags=fluidui"]
  }
}
`,
	filepath.Join(".zed", "settings.json"): `{
  "lsp": {
    "gopls": {
      "initialization_options": {
        "buildFlags": ["-tags=fluidui"]
      }
    }
  }
}
`,
}

// writeNativeEditorSettings gives a new native project those files. A file already
// there is the person's and stays.
func writeNativeEditorSettings(projectDir string) error {
	for name, content := range nativeEditorSettings {
		path := filepath.Join(projectDir, name)
		if _, err := os.Stat(path); err == nil {
			continue
		}
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			return err
		}
	}
	return nil
}
