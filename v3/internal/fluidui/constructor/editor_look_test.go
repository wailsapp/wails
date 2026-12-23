package constructor

import (
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/skins"
)

func styleOf(t *testing.T, name string) Style {
	t.Helper()
	family, ok := skins.Lookup(name)
	if !ok {
		t.Fatalf("no family %s", name)
	}
	return Style{Skin: family.Skin, Light: family.Light, Dark: family.Dark}
}

func TestTheLookReachesTheCanvasAndNothingElse(t *testing.T) {
	doc, err := NewDocument(viewdoc.NewProject())
	if err != nil {
		t.Fatal(err)
	}
	e, err := NewEditorWithStyle(doc, styleOf(t, skins.Borealis), false)
	if err != nil {
		t.Fatal(err)
	}
	chrome, sizes := e.Theme, e.UI.Skin().Metrics()
	e.style = styleOf(t, skins.Australis)
	e.wearChrome()
	e.refresh()
	e.Tick()
	if e.Theme != chrome || e.UI.Skin().Metrics() != sizes {
		t.Fatal("the chrome followed the project's look")
	}
	root, ok := e.UI.Lookup(viewdoc.WidgetID(e.Document.CurrentWindow().Root.ID))
	if !ok || root.Theme == nil || *root.Theme != e.look.canvas || root.Theme.Background != e.style.Light.Background {
		t.Fatalf("the canvas's root does not carry the project's theme: %+v", root.Theme)
	}
}

func TestPaintGoesToTheLookOfWhatIsBeingPainted(t *testing.T) {
	chrome, design := styleOf(t, skins.Borealis), styleOf(t, skins.Australis)
	look := &lookSkin{chrome: chrome.Skin, design: design.Skin, canvas: design.Light}
	if got := look.painting(&fluidui.Renderer{Theme: design.Light}); got != design.Skin {
		t.Fatalf("the canvas painted with %T", got)
	}
	if got := look.painting(&fluidui.Renderer{Theme: chrome.Light}); got != chrome.Skin {
		t.Fatalf("the chrome painted with %T", got)
	}
	if look.Metrics() != chrome.Skin.Metrics() {
		t.Fatal("what has no renderer to ask should be the chrome's")
	}
}

func TestTheCanvasUsesTheProjectsSizes(t *testing.T) {
	doc, err := NewDocument(viewdoc.NewProject())
	if err != nil {
		t.Fatal(err)
	}
	style := styleOf(t, skins.Borealis)
	style.Skin = compactSkin{}
	e, err := NewEditorWithStyle(doc, style, false)
	if err != nil {
		t.Fatal(err)
	}
	if e.UI.Skin().Metrics().ButtonHeight == 28 {
		t.Fatal("the chrome took the project's sizes")
	}
	save, ok := e.UI.Lookup(viewdoc.WidgetID("save"))
	if !ok || save.Flex.Height.Value != 28 {
		t.Fatalf("canvas button %+v", save)
	}
}
