package commands

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func generateAssets(t *testing.T, native bool) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "build")
	err := GenerateBuildAssets(&BuildAssetsOptions{Name: "demo", Dir: dir, Silent: true, Native: native,
		ProductName: "Demo", ProductCompany: "Co", ProductVersion: "1.0.0", ProductComments: "A note", ProductCopyright: "(c) Co",
		ProductDescription: "d", Maintainer: "A B <a@b.c>", MinIOSVersion: "15.0"})
	if err != nil {
		t.Fatal(err)
	}
	return dir
}

func read(t *testing.T, dir, name string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(name)))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// A web project's build assets are what they have always been: what FluidUI adds to
// them is for native projects only.
func TestWebBuildAssetsAreUnchanged(t *testing.T) {
	dir := generateAssets(t, false)
	if _, err := os.Stat(filepath.Join(dir, "android/app/src/main/java/com/wails/app/FluidUIView.java")); err == nil {
		t.Error("a web project has the FluidUI view")
	}
	absent := map[string][]string{
		"config.yml":                               {"*/go.mod", "native: true", "maintainer:"},
		"android/app/build.gradle":                 {"customview"},
		"ios/app_options_default.go":               {"func main()"},
		"windows/nsis/project.nsi":                 {"WAILS_LANGUAGE", "WAILS_LICENSE_FILE"},
		"windows/Taskfile.yml":                     {"WEBVIEW2", "makensis from"},
		"ios/Taskfile.yml":                         {"CoreHaptics", "plutil"},
		"android/app/src/main/AndroidManifest.xml": {"screenLayout"},
		"android/app/src/main/java/com/wails/app/MainActivity.java": {"FluidUIView"},
		"android/app/src/main/java/com/wails/app/WailsBridge.java":  {"showNativeContent"},
	}
	for name, words := range absent {
		content := read(t, dir, name)
		for _, word := range words {
			if strings.Contains(content, word) {
				t.Errorf("%s has %q", name, word)
			}
		}
	}
	if !strings.Contains(read(t, dir, "android/app/src/main/java/com/wails/app/WailsBridge.java"), "if (initialized) nativeMainThreadCallback") {
		t.Error("the bridge no longer checks that it is initialized")
	}
	if !strings.Contains(read(t, dir, "linux/nfpm/nfpm.yaml"), `section: "default"`) {
		t.Error("the package section changed")
	}
	if !strings.Contains(read(t, dir, "linux/nfpm/nfpm.yaml"), "maintainer: ${GIT_COMMITTER_NAME}") {
		t.Error("the package maintainer changed")
	}
	if !strings.Contains(read(t, dir, "darwin/Info.plist"), "CFBundleGetInfoString") {
		t.Error("Info.plist lost CFBundleGetInfoString")
	}
}

func TestNativeBuildAssetsKeepTheirAdditions(t *testing.T) {
	dir := generateAssets(t, true)
	for name, word := range map[string]string{
		"android/app/src/main/java/com/wails/app/FluidUIView.java": "class",
		"android/app/build.gradle":                                 "customview",
		"ios/app_options_default.go":                               "func main()",
		"linux/nfpm/nfpm.yaml":                                     `maintainer: "A B <a@b.c>"`,
		"config.yml":                                               "native: true",
	} {
		if !strings.Contains(read(t, dir, name), word) {
			t.Errorf("%s lost %q", name, word)
		}
	}
}
