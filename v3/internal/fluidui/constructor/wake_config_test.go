package constructor

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const wakeManifest = `# Our build. Ask Ada before changing the formats.
version: 3
project:
  name: hello
  product_name: "Hello" # shown in the Dock
  identifier: com.example.hello

  # bump this for each release
  version: 0.1.0
  company: My Company
  description: A hello application
  native: true
  icon: art/hello.png

darwin:
  # the toolchain's floor
  minimum_version: "13.0"
  formats: [dmg] # just the one for now
linux:
  formats: [deb, appimage]
packages:
  dmg:
    background: art/backdrop.png
  deb:
    maintainer: Ada <ada@example.org>
  rpm: {}
`

func wakeProject(t *testing.T, text string) (string, string) {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, wakeConfigName)
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir, path
}

// differs says what lines changed, which is what a person sees in a diff.
func differs(t *testing.T, before string, path string) []string {
	t.Helper()
	after := strings.Split(string(mustRead(t, path)), "\n")
	var changed []string
	for _, line := range after {
		if !slices.Contains(strings.Split(before, "\n"), line) {
			changed = append(changed, line)
		}
	}
	return changed
}

func TestIdentityIsReadFromWhereWakeReadsIt(t *testing.T) {
	_, path := wakeProject(t, wakeManifest)
	values, err := readBuildInfo(path)
	if err != nil {
		t.Fatal(err)
	}
	for key, want := range map[string]string{"productName": "Hello", "companyName": "My Company", "productIdentifier": "com.example.hello", "version": "0.1.0", "description": "A hello application", "maintainer": "Ada <ada@example.org>"} {
		if values[key] != want {
			t.Errorf("%s is %q", key, values[key])
		}
	}
}

func TestAnIdentityEditChangesOneValueOfAPersonsFile(t *testing.T) {
	_, path := wakeProject(t, wakeManifest)
	if err := writeBuildInfo(path, "version", "2.0.0"); err != nil {
		t.Fatal(err)
	}
	if got := differs(t, wakeManifest, path); !slices.Equal(got, []string{`  version: "2.0.0"`}) {
		t.Fatalf("changed %q", got)
	}
	if err := writeBuildInfo(path, "productName", `The "Big" One`); err != nil {
		t.Fatal(err)
	}
	text := string(mustRead(t, path))
	if !strings.Contains(text, `  product_name: "The \"Big\" One" # shown in the Dock`) {
		t.Fatalf("a comment on the line was lost:\n%s", text)
	}
	if !strings.Contains(text, "# bump this for each release") || !strings.HasPrefix(text, "# Our build.") {
		t.Fatalf("comments were lost:\n%s", text)
	}
	if values, err := readBuildInfo(path); err != nil || values["productName"] != `The "Big" One` {
		t.Fatalf("read back %v, %v", values, err)
	}
}

func TestCRLFSurvivesAnEdit(t *testing.T) {
	windows := strings.ReplaceAll(wakeManifest, "\n", "\r\n")
	_, path := wakeProject(t, windows)
	if err := writeBuildInfo(path, "version", "2.0.0"); err != nil {
		t.Fatal(err)
	}
	if err := setFormat(path, "rpm", true); err != nil {
		t.Fatal(err)
	}
	text := string(mustRead(t, path))
	if strings.Count(text, "\n") != strings.Count(text, "\r\n") {
		t.Fatalf("a line lost its ending:\n%q", text)
	}
}

// One field on the form, for every package that names someone.
func TestTheMaintainerGoesWhereEachPackageReadsIt(t *testing.T) {
	_, path := wakeProject(t, wakeManifest)
	if err := writeBuildInfo(path, "maintainer", "Grace <grace@example.org>"); err != nil {
		t.Fatal(err)
	}
	text := string(mustRead(t, path))
	for _, format := range linuxPackages {
		if got := readWakeValue(text, wakeField{[]string{"packages", format}, "maintainer"}); got != "Grace <grace@example.org>" {
			t.Errorf("%s: %q\n%s", format, got, text)
		}
	}
	if strings.Contains(text, "rpm: {}") {
		t.Fatalf("an empty block should have become a real one:\n%s", text)
	}
}

func TestAValueThatIsNotThereJoinsItsSection(t *testing.T) {
	_, path := wakeProject(t, "version: 3\nproject:\n  name: hello\n\n# Next, the build.\nbuild:\n  output: bin\n")
	if err := writeBuildInfo(path, "companyName", "Acme"); err != nil {
		t.Fatal(err)
	}
	want := "version: 3\nproject:\n  name: hello\n  company: \"Acme\"\n\n# Next, the build.\nbuild:\n  output: bin\n"
	if got := string(mustRead(t, path)); got != want {
		t.Fatalf("got:\n%s", got)
	}
}

func TestAProjectSectionIsRequired(t *testing.T) {
	_, path := wakeProject(t, "version: 3\n")
	if _, err := readBuildInfo(path); err == nil {
		t.Fatal("there is no project to read")
	}
}

func TestAValueWrittenAnotherWayIsLeftForThePerson(t *testing.T) {
	_, path := wakeProject(t, "project:\n  description: |\n    Two\n    lines\ndarwin:\n  formats:\n    - dmg\npackages:\n  deb: {maintainer: Ada}\n")
	if err := writeBuildInfo(path, "description", "x"); err == nil || !strings.Contains(err.Error(), "several lines") {
		t.Fatalf("description: %v", err)
	}
	if err := setFormat(path, "dmg", false); err == nil || !strings.Contains(err.Error(), "several lines") {
		t.Fatalf("formats: %v", err)
	}
	if err := writeBuildInfo(path, "maintainer", "x"); err == nil || !strings.Contains(err.Error(), "one line") {
		t.Fatalf("maintainer: %v", err)
	}
}

func TestChoosingAFormatChangesOnlyItsPlatformsList(t *testing.T) {
	_, path := wakeProject(t, wakeManifest)
	chosen, err := chosenFormats(path)
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"dmg", "nsis", "deb", "appimage"}; !slices.Equal(chosen, want) {
		t.Fatalf("chosen %v: windows lists none, so it has Wake's default", chosen)
	}
	if err := setFormat(path, "dmg", false); err != nil {
		t.Fatal(err)
	}
	if got := differs(t, wakeManifest, path); !slices.Equal(got, []string{"  formats: [] # just the one for now"}) {
		t.Fatalf("changed %q", got)
	}
	if chosen, _ = chosenFormats(path); slices.Contains(chosen, "dmg") {
		t.Fatalf("still chosen: %v", chosen)
	}
	if err := setFormat(path, "rpm", true); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(mustRead(t, path)), "  formats: [deb, rpm, appimage]\n") {
		t.Fatalf("linux:\n%s", mustRead(t, path))
	}
}

func TestChoosingForAPlatformWithNoListGivesItOne(t *testing.T) {
	_, path := wakeProject(t, "version: 3\nproject:\n  name: hello\n")
	if err := setFormat(path, "nsis", false); err != nil {
		t.Fatal(err)
	}
	want := "version: 3\nproject:\n  name: hello\nwindows:\n  formats: []\n"
	if got := string(mustRead(t, path)); got != want {
		t.Fatalf("got:\n%q", got)
	}
}

func TestABlockListIsRead(t *testing.T) {
	_, path := wakeProject(t, "linux:\n  formats:\n    - deb # for Ubuntu\n    - rpm\ndarwin:\n  formats: []\nwindows:\n  formats: []\n")
	if chosen, err := chosenFormats(path); err != nil || !slices.Equal(chosen, []string{"deb", "rpm"}) {
		t.Fatalf("chosen %v, %v", chosen, err)
	}
}

func TestAPictureGoesWhereTheManifestSays(t *testing.T) {
	dir, _ := wakeProject(t, wakeManifest)
	if _, err := setProjectIcon(dir, writePicture(t, "mine.png", 1024, 1024)); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "art", "hello.png")); err != nil {
		t.Fatalf("Wake reads project.icon: %v", err)
	}
	note, err := setBackdrop(dir, writePicture(t, "back.png", 540, 380))
	if err != nil {
		t.Fatal(err)
	}
	if note != "Saved art/backdrop.png" {
		t.Fatalf("note %q", note)
	}
	if _, err := os.Stat(filepath.Join(dir, "art", "backdrop.png")); err != nil {
		t.Fatalf("Wake reads packages.dmg.background: %v", err)
	}
}

// A project that names no pictures still has to get them, or Wake will not use them.
func TestAPictureNamesItselfInTheManifest(t *testing.T) {
	dir, path := wakeProject(t, "version: 3\nproject:\n  name: hello\n")
	if _, err := setProjectIcon(dir, writePicture(t, "mine.png", 1024, 1024)); err != nil {
		t.Fatal(err)
	}
	if _, err := setBackdrop(dir, writePicture(t, "back.png", 540, 380)); err != nil {
		t.Fatal(err)
	}
	text := string(mustRead(t, path))
	if got := readWakeValue(text, wakeIconField); got != wakeIcon {
		t.Fatalf("icon %q in\n%s", got, text)
	}
	if got := readWakeValue(text, wakeBackgroundField); got != wakeBackground {
		t.Fatalf("background %q in\n%s", got, text)
	}
}

func TestAnIcnsIsNotOverwrittenWithAPNG(t *testing.T) {
	dir, path := wakeProject(t, "project:\n  name: hello\n  icon: art/hello.icns\n")
	if _, err := setProjectIcon(dir, writePicture(t, "mine.png", 1024, 1024)); err != nil {
		t.Fatal(err)
	}
	if got := readWakeValue(string(mustRead(t, path)), wakeIconField); got != wakeIcon {
		t.Fatalf("icon %q", got)
	}
}

func TestWailsYamlIsTheConfigurationThatCounts(t *testing.T) {
	dir := packageProject(t)
	if err := os.MkdirAll(filepath.Join(dir, "views"), 0o755); err != nil {
		t.Fatal(err)
	}
	view := filepath.Join(dir, "views", "main.view.json")
	if got := buildConfigPath(view); filepath.Base(got) != "config.yml" {
		t.Fatalf("a project on Task: %q", got)
	}
	if err := os.WriteFile(filepath.Join(dir, wakeConfigName), []byte(wakeManifest), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := buildConfigPath(view); filepath.Base(got) != wakeConfigName {
		t.Fatalf("Wake ignores build/config.yml: %q", got)
	}
	if configDirectory(buildConfigPath(view)) != dir {
		t.Fatal("the project is where the file is")
	}
}
