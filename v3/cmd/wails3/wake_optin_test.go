package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/wailsapp/wails/v3/internal/features"
)

// A FluidUI project's wails.yaml opts it into FluidUI and Wake, unless
// WAILS_EXP_FLUIDUI=0 turns FluidUI off.
func TestOnlyANativeManifestOptsItselfIn(t *testing.T) {
	const project = "version: 3\nproject:\n  name: app\n  product_name: App\n  identifier: com.example.app\n  version: 1.0.0\n"
	for _, tt := range []struct {
		name, manifest, fluidUI string
		want                    bool
	}{
		{"native", project + "  native: true\n", "1", true},
		{"native with FluidUI off", project + "  native: true\n", "0", false},
		{"native, nothing set", project + "  native: true\n", "", true},
		{"web", project, "1", false},
		{"explicitly not", project + "  native: false\n", "1", false},
		{"none", "", "1", false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv(features.FluidUIEnv, tt.fluidUI)
			if tt.fluidUI == "" {
				if err := os.Unsetenv(features.FluidUIEnv); err != nil {
					t.Fatal(err)
				}
			}
			t.Setenv(features.WakeEnv, "")
			if err := os.Unsetenv(features.WakeEnv); err != nil {
				t.Fatal(err)
			}
			directory := t.TempDir()
			if tt.manifest != "" {
				if err := os.WriteFile(filepath.Join(directory, "wails.yaml"), []byte(tt.manifest), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			enableWakeFor(directory)
			if got := features.WakeEnabled(); got != tt.want {
				t.Fatalf("Wake enabled: %v", got)
			}
			if got := features.FluidUIEnabled(); tt.manifest != "" && tt.want && !got {
				t.Fatal("a FluidUI project should turn FluidUI on")
			}
		})
	}
}

// wails3 mcp offers FluidUI's tools unless FluidUI is turned off; Constructor always
// turns it on; other commands leave it as the environment has it.
func TestFluidUICommandsOptIn(t *testing.T) {
	for _, tt := range []struct {
		command, fluidUI string
		want             bool
	}{
		{"mcp", "", true},
		{"mcp", "0", false},
		{"mcp", "false", false},
		{"constructor", "", true},
		{"constructor", "0", true},
		{"build", "", false},
	} {
		t.Run(tt.command+"="+tt.fluidUI, func(t *testing.T) {
			t.Setenv(features.FluidUIEnv, tt.fluidUI)
			if tt.fluidUI == "" {
				if err := os.Unsetenv(features.FluidUIEnv); err != nil {
					t.Fatal(err)
				}
			}
			enableFluidUIFor(tt.command)
			if got := features.FluidUIEnabled(); got != tt.want {
				t.Fatalf("FluidUI enabled: %v, want %v", got, tt.want)
			}
		})
	}
}
