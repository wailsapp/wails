package gpudraw

import (
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/typesetting/font"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestBundledFontsAreSharedAndReadWhenUsed(t *testing.T) {
	first, err := newFontCache("")
	if err != nil {
		t.Fatal(err)
	}
	defer first.close()
	second, err := newFontCache("")
	if err != nil {
		t.Fatal(err)
	}
	defer second.close()
	a, b := first.source.UnsafeInternal().(*font.Face), second.source.UnsafeInternal().(*font.Face)
	if first.source == second.source || a == b || a.Font != b.Font {
		t.Fatal("two windows should share Inter's tables and nothing that shaping changes")
	}
	first.face(14, 14, 400)
	if first.mono != nil || first.monoBold != nil {
		t.Fatal("an interface with no monospace text read the monospace faces")
	}
	first.family, second.family = fluidui.MonospaceFont, fluidui.MonospaceFont
	regular, bold := first.face(14, 14, 400), first.face(14, 14, 700)
	if regular.Source != first.mono || bold.Source != first.monoBold || first.mono == first.monoBold || first.mono == first.source {
		t.Fatal("monospace text did not get the bundled faces")
	}
	if second.mono != nil {
		t.Fatal("one window's monospace text read the faces for another")
	}
}

func TestSystemFontsAreFoundWhenTextNeedsThem(t *testing.T) {
	f, err := newFontCacheWithOptions(Options{SystemFonts: true})
	if err != nil {
		t.Fatal(err)
	}
	defer f.close()
	resolve := func(label string) {
		f.fallback.resolve([]rune(label), f.source, fluidui.SansFont, 400)
	}
	resolve("A")
	if f.fallback.discover == nil || f.fallback.system != nil {
		t.Fatal("text in the bundled font looked for the system's")
	}
	resolve("\u4e16")
	if f.fallback.discover != nil {
		t.Fatal("text the bundled font has no glyph for did not look for the system's fonts")
	}
}
