package constructor

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/deploytargets"
)

const targetManifest = `# Our project. Keep this comment.
version: 3
project:
  name: notes # the short name
  product_name: Notes
  identifier: com.example.notes
  version: 1.0.0
# Windows settings
windows:
  formats: [nsis] # just the installer
packages:
  # Debian wants these
  deb:
    dependencies:
      # the toolkit
      - libgtk-3-0
      - libwebkit2gtk-4.1-0
    maintainer: Ada # me
  nsis:
    language: French # Bonjour
`

func targetFile(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), wakeConfigName)
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func targetField(t *testing.T, id string) deploytargets.Field {
	t.Helper()
	field, ok := deploytargets.Find(id)
	if !ok {
		t.Fatalf("no field %s", id)
	}
	return field
}

func projectText(t *testing.T, path, id string) (string, bool) {
	t.Helper()
	document, err := readTargetValues(path)
	if err != nil {
		t.Fatal(err)
	}
	return projectValue(document, targetField(t, id))
}

func fileText(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func keptComments(t *testing.T, text string, except ...string) {
	t.Helper()
	for _, comment := range []string{"# Our project. Keep this comment.", "# the short name", "# Windows settings", "# just the installer", "# Debian wants these", "# the toolkit", "# me", "# Bonjour"} {
		kept := strings.Contains(text, comment)
		wanted := true
		for _, gone := range except {
			if gone == comment {
				wanted = false
			}
		}
		if kept != wanted {
			t.Errorf("%q: kept is %v in\n%s", comment, kept, text)
		}
	}
}

func TestValuesAreReadHoweverTheyAreWritten(t *testing.T) {
	path := targetFile(t, targetManifest)
	for id, want := range map[string]string{"nsis.language": "French", "deb.dependencies": "libgtk-3-0, libwebkit2gtk-4.1-0", "linux.maintainer": "Ada"} {
		if got, set := projectText(t, path, id); !set || got != want {
			t.Errorf("%s is %q %v", id, got, set)
		}
	}
	if _, set := projectText(t, path, "nsis.install_scope"); set {
		t.Fatal("a value out of nowhere")
	}
}

func TestSettingAValueLeavesTheCommentsWhereTheyAre(t *testing.T) {
	path := targetFile(t, targetManifest)
	if err := setTargetValue(path, targetField(t, "nsis.language"), "Welsh"); err != nil {
		t.Fatal(err)
	}
	text := fileText(t, path)
	keptComments(t, text)
	if !strings.Contains(text, `language: "Welsh" # Bonjour`) {
		t.Fatalf("wrote\n%s", text)
	}
	if err := setTargetValue(path, targetField(t, "nsis.install_scope"), "user"); err != nil {
		t.Fatal(err)
	}
	if got, _ := projectText(t, path, "nsis.install_scope"); got != "user" {
		t.Fatalf("scope is %q", got)
	}
	keptComments(t, fileText(t, path))
}

func TestAListWrittenOverSeveralLinesCanBeChanged(t *testing.T) {
	path := targetFile(t, targetManifest)
	if err := setTargetValue(path, targetField(t, "deb.dependencies"), "libgtk-4-1, curl"); err != nil {
		t.Fatal(err)
	}
	text := fileText(t, path)
	keptComments(t, text)
	if strings.Contains(text, "webkit") || !strings.Contains(text, `dependencies: ["libgtk-4-1", "curl"]`) {
		t.Fatalf("wrote\n%s", text)
	}
	if got, _ := projectText(t, path, "linux.maintainer"); got != "Ada" {
		t.Fatalf("maintainer went: %q", got)
	}
}

func TestASettingEveryPackageSharesIsWrittenToEach(t *testing.T) {
	path := targetFile(t, targetManifest)
	if err := setTargetValue(path, targetField(t, "linux.maintainer"), "Bob <b@example.com>"); err != nil {
		t.Fatal(err)
	}
	text := fileText(t, path)
	if strings.Count(text, `maintainer: "Bob <b@example.com>"`) != 4 {
		t.Fatalf("wrote\n%s", text)
	}
	if !strings.Contains(text, `maintainer: "Bob <b@example.com>" # me`) {
		t.Fatalf("lost the comment\n%s", text)
	}
	if err := clearTargetValue(path, targetField(t, "linux.maintainer")); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(fileText(t, path), "maintainer") {
		t.Fatalf("left\n%s", fileText(t, path))
	}
}

func TestNumbersAndSwitchesAreWrittenAsThemselves(t *testing.T) {
	path := targetFile(t, targetManifest)
	if err := setTargetValue(path, targetField(t, "dmg.window_width"), "640"); err != nil {
		t.Fatal(err)
	}
	if err := setTargetValue(path, targetField(t, "appimage.checksum"), "false"); err != nil {
		t.Fatal(err)
	}
	text := fileText(t, path)
	if !strings.Contains(text, "window_width: 640\n") || !strings.Contains(text, "checksum: false\n") {
		t.Fatalf("wrote\n%s", text)
	}
	if got, set := projectText(t, path, "appimage.checksum"); !set || got != "false" {
		t.Fatalf("a switch set off does not count as set: %q %v", got, set)
	}
	if err := setTargetValue(path, targetField(t, "dmg.window_width"), "wide"); err == nil {
		t.Fatal("wrote a word as a number")
	}
}

func TestDefinesAreWrittenAsABlock(t *testing.T) {
	path := targetFile(t, targetManifest)
	field := targetField(t, "nsis.defines")
	if err := setTargetValue(path, field, "CHANNEL=beta\nA_FLAG=1"); err != nil {
		t.Fatal(err)
	}
	if got, set := projectText(t, path, "nsis.defines"); !set || got != "A_FLAG=1\nCHANNEL=beta" {
		t.Fatalf("defines are %q %v", got, set)
	}
	if err := setTargetValue(path, field, "CHANNEL=stable"); err != nil {
		t.Fatal(err)
	}
	if got, _ := projectText(t, path, "nsis.defines"); got != "CHANNEL=stable" {
		t.Fatalf("defines are %q", got)
	}
	keptComments(t, fileText(t, path))
	if _, err := readTargetValues(path); err != nil {
		t.Fatal(err)
	}
}

func TestGoingBackToInheritingLeavesTheRest(t *testing.T) {
	path := targetFile(t, targetManifest)
	if err := clearTargetValue(path, targetField(t, "nsis.language")); err != nil {
		t.Fatal(err)
	}
	text := fileText(t, path)
	keptComments(t, text, "# Bonjour")
	if strings.Contains(text, "  nsis:") {
		t.Fatalf("left an empty block\n%s", text)
	}
	if err := clearTargetValue(path, targetField(t, "deb.dependencies")); err != nil {
		t.Fatal(err)
	}
	text = fileText(t, path)
	if strings.Contains(text, "libgtk") || !strings.Contains(text, "maintainer: Ada") || !strings.Contains(text, "# the toolkit") {
		t.Fatalf("wrote\n%s", text)
	}
	if _, err := readTargetValues(path); err != nil {
		t.Fatal(err)
	}
}

func TestClearingWhatIsNotThereChangesNothing(t *testing.T) {
	path := targetFile(t, targetManifest)
	if err := clearTargetValue(path, targetField(t, "dmg.window_width")); err != nil {
		t.Fatal(err)
	}
	if fileText(t, path) != targetManifest {
		t.Fatal("the file changed")
	}
}

func TestAValueWrittenOnOneLineIsLeftToBeEditedThere(t *testing.T) {
	path := targetFile(t, "version: 3\nproject: {name: a}\npackages: {nsis: {language: French}}\n")
	if err := clearTargetValue(path, targetField(t, "nsis.language")); err == nil {
		t.Fatal("said it was done")
	}
	if !strings.Contains(fileText(t, path), "French") {
		t.Fatal("the file changed")
	}
}

func TestSettingsSurviveWindowsLineEndings(t *testing.T) {
	path := targetFile(t, strings.ReplaceAll(targetManifest, "\n", "\r\n"))
	if err := setTargetValue(path, targetField(t, "nsis.language"), "Welsh"); err != nil {
		t.Fatal(err)
	}
	if err := clearTargetValue(path, targetField(t, "deb.dependencies")); err != nil {
		t.Fatal(err)
	}
	text := fileText(t, path)
	if strings.Count(text, "\n") != strings.Count(text, "\r\n") {
		t.Fatalf("mixed line endings\n%q", text)
	}
	if got, _ := projectText(t, path, "nsis.language"); got != "Welsh" {
		t.Fatalf("language is %q", got)
	}
}

func TestAFileThatDoesNotParseIsReported(t *testing.T) {
	if _, err := readTargetValues(targetFile(t, "project: [\n")); err == nil {
		t.Fatal("no error")
	}
}
