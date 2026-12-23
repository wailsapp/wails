package commands

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/defaults"
	"github.com/wailsapp/wails/v3/internal/wake/manifest"
	"github.com/wailsapp/wails/v3/internal/wake/pipeline"
)

const targetDefaultsManifest = `version: 3
project:
  name: notes
  product_name: Notes
  identifier: com.example.notes
  version: 1.0.0
  native: true
frontend:
  disabled: true
windows:
  formats: [nsis]
packages:
  nsis:
    language: French # the project's own
`

func planWithDefaults(t *testing.T, config string) manifestPlanOutput {
	t.Helper()
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	path, err := defaults.GetDefaultsPath()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(config), 0o644); err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	for name, content := range map[string]string{manifest.Filename: targetDefaultsManifest, "main.go": "package main\n", "go.mod": "module notes\n"} {
		if err := os.WriteFile(filepath.Join(root, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	_, _, plan, err := resolveManifestPlanWithOperations(manifestRunOptions{Verb: "package", TargetOS: "windows", TargetArch: "amd64", Formats: []string{"nsis"}}, manifestPlanOperations{
		getwd: func() (string, error) { return root, nil },
		load:  manifest.Load,
		plan: func(config manifest.Config, request pipeline.Request) (pipeline.Plan, error) {
			return pipeline.PlanBuild(config, request)
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	return planOutput(plan)
}

func TestAGlobalValueReachesThePlanAndNamesItsFile(t *testing.T) {
	output := planWithDefaults(t, "targets:\n  nsis:\n    install_scope: user\n    language: Welsh\n")
	data, err := json.Marshal(output)
	if err != nil {
		t.Fatal(err)
	}
	var found map[string]string
	for _, operation := range output.Operations {
		if operation.Kind != string(pipeline.PackageArtifact) {
			continue
		}
		found = map[string]string{}
		for _, origin := range operation.Origins {
			found[origin.Field] = origin.Source
		}
	}
	if !strings.HasPrefix(found[`packages["nsis"].install_scope`], "global:") {
		t.Fatalf("the plan does not say the scope came from the defaults: %s", data)
	}
	if strings.HasPrefix(found[`packages["nsis"].language`], "global:") {
		t.Fatalf("the project's language gave way to the defaults: %s", data)
	}
}

func TestAWebViewLeftOutIsLeftOut(t *testing.T) {
	spec := pipeline.PackageSpec{}
	if !packageNeedsWebView2(spec) {
		t.Fatal("a stock installer should bootstrap WebView2")
	}
	spec.Config.WebView2 = "skip"
	if packageNeedsWebView2(spec) {
		t.Fatal("it was told to leave it out")
	}
}

func TestOnlyTheDefaultsMayNameAFileOutsideTheProject(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("paths in this test are for Unix")
	}
	root, elsewhere := t.TempDir(), t.TempDir()
	outside := filepath.Join(elsewhere, "eula.txt")
	if err := os.WriteFile(outside, []byte("terms"), 0o644); err != nil {
		t.Fatal(err)
	}
	handler := &manifestHandler{root: root}
	spec := pipeline.PackageSpec{}
	if _, err := handler.packagePath(spec, outside); err == nil {
		t.Fatal("a project reached outside itself")
	}
	spec.Config.GlobalPaths = []string{outside}
	if _, err := handler.packagePath(spec, outside); err != nil {
		t.Fatal(err)
	}
}
