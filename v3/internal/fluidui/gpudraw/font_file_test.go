package gpudraw

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/assets"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/text"
)

func TestLargeFontFilesAreMappedOnce(t *testing.T) {
	if runtime.GOOS == "js" {
		t.Skip("nothing to map")
	}
	path := filepath.Join(t.TempDir(), "large.ttf")
	if err := os.WriteFile(path, assets.IoskeleyMonoTermRegular, 0o600); err != nil {
		t.Fatal(err)
	}
	open := func() mappedFont {
		resource, err := openFontFile(path)
		if err != nil {
			t.Fatal(err)
		}
		mapped, ok := resource.(mappedFont)
		if !ok {
			t.Fatalf("a %d byte font was opened as %T", len(assets.IoskeleyMonoTermRegular), resource)
		}
		return mapped
	}
	first, second := open(), open()
	a, _ := first.Section(0, 16)
	b, _ := second.Section(0, 16)
	if &a[0] != &b[0] {
		t.Fatal("the same file was mapped twice")
	}
	if data, err := io.ReadAll(first); err != nil || !bytes.Equal(data, assets.IoskeleyMonoTermRegular) {
		t.Fatalf("the mapping is not the file: %v", err)
	}
	source, err := loadFontSource(open(), 0)
	if err != nil {
		t.Fatal(err)
	}
	want, err := text.NewGoTextFaceSource(bytes.NewReader(assets.IoskeleyMonoTermRegular))
	if err != nil {
		t.Fatal(err)
	}
	w, h := text.Measure("func main() {}", &text.GoTextFace{Source: source, Size: 14}, 0)
	x, y := text.Measure("func main() {}", &text.GoTextFace{Source: want, Size: 14}, 0)
	if w != x || h != y || w <= 0 {
		t.Fatalf("mapped font measures %v,%v and a read one %v,%v", w, h, x, y)
	}
	small, err := openFontFile("../assets/Inter.ttf")
	if err != nil {
		t.Fatal(err)
	}
	defer small.Close()
	if _, ok := small.(*os.File); !ok {
		t.Fatalf("a small font was opened as %T", small)
	}
	if _, err := openFontFile(filepath.Join(t.TempDir(), "missing.ttf")); !os.IsNotExist(err) {
		t.Fatalf("missing font: %v", err)
	}
}

func TestMappedFontBudgetFallsBackToSeekableReads(t *testing.T) {
	path := filepath.Join(t.TempDir(), "large.ttf")
	if err := os.WriteFile(path, assets.IoskeleyMonoTermRegular, 0o600); err != nil {
		t.Fatal(err)
	}
	pool := fontMappings{remaining: mappedFontSize - 1}
	resource, err := pool.open(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := resource.(*os.File); !ok || len(pool.files) != 0 {
		resource.Close()
		t.Fatal("exceeded the mapping budget")
	}
	if _, err := loadFontSource(resource, 0); err != nil {
		t.Fatal(err)
	}
}
