package wailsui

import (
	"os"
	"os/exec"
	"slices"
	"strings"
	"testing"
)

// The Linux GPU host is chosen by build tags in four packages, and a tag that drifts
// in one of them is only seen as a link error on the other operating system, or as a
// window that says it is unsupported. This lists what each build picks.
func TestLinuxHostBuildTags(t *testing.T) {
	if testing.Short() {
		t.Skip("runs go list")
	}
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("needs the go command")
	}
	const (
		host       = "github.com/wailsapp/wails/v3/internal/fluidui/wailsui"
		window     = "github.com/wailsapp/wails/v3/pkg/fluidui/window"
		app        = "github.com/wailsapp/wails/v3/pkg/application"
		prefs      = "github.com/wailsapp/wails/v3/internal/fluidui/systemprefs"
		buildguard = "github.com/wailsapp/wails/v3/internal/buildguard"
	)
	type want struct {
		pkg     string
		has     []string
		without []string
	}
	cgoHost := []want{
		{host, []string{"surface_linux.go", "surface_linux_cgo.go", "surface_linux.c", "clipboard_linux.c", "window_linux.go"}, []string{"surface_linux_purego.go", "gtk_linux_purego.go"}},
		{window, []string{"window_native.go", "workspace_windows_supported.go"}, []string{"window_unsupported.go", "workspace_windows_unsupported.go"}},
		{app, []string{"native_content_linux.go", "linux_cgo.go", "embedded_webview_linux.go", "embedded_webview_linux.c"}, []string{"linux_purego_native_content.go", "embedded_webview_linux_purego.go", "native_content_linux_unsupported.go"}},
		{prefs, []string{"window_frame_linux.go"}, []string{"window_frame_linux_purego.go", "window_frame_other.go"}},
		{buildguard, nil, []string{"guard.go"}},
	}
	pureHost := []want{
		{host, []string{"surface_linux.go", "surface_linux_purego.go", "clipboard_linux_purego.go", "gtk_linux_purego.go", "window_linux.go"}, []string{"surface_linux_cgo.go", "surface_linux.c", "clipboard_linux.c"}},
		{window, []string{"window_native.go", "workspace_windows_supported.go"}, []string{"window_unsupported.go", "workspace_windows_unsupported.go"}},
		{app, []string{"native_content_linux.go", "linux_purego.go", "linux_purego_native_content.go", "embedded_webview_linux_purego.go"}, []string{"linux_cgo.go", "linux_cgo.c", "embedded_webview_linux.go", "embedded_webview_linux.c", "embedded_webview_unsupported.go", "native_content_linux_unsupported.go"}},
		{prefs, []string{"window_frame_linux_purego.go"}, []string{"window_frame_linux.go", "window_frame_other.go"}},
		{buildguard, nil, []string{"guard.go"}},
	}
	noHost := []want{
		{host, nil, []string{"surface_linux.go", "surface_linux_cgo.go", "surface_linux_purego.go", "surface_linux.c", "window_linux.go"}},
		{window, []string{"window_unsupported.go", "workspace_windows_unsupported.go"}, []string{"window_native.go", "workspace_windows_supported.go"}},
	}
	for _, build := range []struct {
		name, goos, cgo, tags string
		want                  []want
	}{
		{"cgo", "linux", "1", "", cgoHost},
		{"cgo with the purego tag", "linux", "1", "purego", pureHost},
		{"purego", "linux", "0", "purego", pureHost},
		// With neither, the build guard is what stops the build, and says why.
		{"neither", "linux", "0", "", append([]want{
			{buildguard, []string{"guard.go"}, nil},
			{app, []string{"native_content_linux_unsupported.go"}, []string{"native_content_linux.go"}},
			{prefs, []string{"window_frame_other.go"}, []string{"window_frame_linux.go", "window_frame_linux_purego.go"}},
		}, noHost...)},
		// The host is GTK4's. GTK3 has none, with cgo or without.
		{"cgo and gtk3", "linux", "1", "gtk3", append([]want{{app, []string{"native_content_linux_gtk3.go"}, []string{"native_content_linux.go"}}}, noHost...)},
		{"purego and gtk3", "linux", "0", "purego,gtk3", append([]want{
			{app, []string{"native_content_linux_gtk3.go"}, []string{"native_content_linux.go", "linux_purego_native_content.go"}},
			{prefs, []string{"window_frame_other.go"}, []string{"window_frame_linux_purego.go"}},
		}, noHost...)},
		// macOS has its GPU window with no cgo too: its host never used C.
		{"macOS purego", "darwin", "0", "purego", []want{
			{window, []string{"window_native.go", "workspace_windows_supported.go"}, []string{"window_unsupported.go", "workspace_windows_unsupported.go"}},
		}},
	} {
		t.Run(build.name, func(t *testing.T) {
			command := exec.Command("go", "list", "-tags", build.tags, "-f",
				`{{.ImportPath}}|{{join .GoFiles " "}} {{join .CgoFiles " "}} {{join .CFiles " "}}`, host, window, app, prefs, buildguard)
			command.Env = append(os.Environ(), "GOOS="+build.goos, "GOARCH=arm64", "CGO_ENABLED="+build.cgo, "GOFLAGS=")
			output, err := command.Output()
			if err != nil {
				t.Fatalf("go list: %v\n%s", err, output)
			}
			files := map[string][]string{}
			for _, line := range strings.Split(strings.TrimSpace(string(output)), "\n") {
				pkg, list, _ := strings.Cut(line, "|")
				files[pkg] = strings.Fields(list)
			}
			for _, want := range build.want {
				for _, name := range want.has {
					if !slices.Contains(files[want.pkg], name) {
						t.Errorf("%s lacks %s", want.pkg, name)
					}
				}
				for _, name := range want.without {
					if slices.Contains(files[want.pkg], name) {
						t.Errorf("%s has %s", want.pkg, name)
					}
				}
			}
		})
	}
}
