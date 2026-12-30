package window

import (
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/borealis"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestViewsUseBorealisAndAnimateByDefault(t *testing.T) {
	view := &View{UI: fluidui.NewUI()}
	view.applyDefaults()
	if view.UI.Skin() != borealis.Skin() {
		t.Fatalf("default skin = %T", view.UI.Skin())
	}
	if view.UI.Motion == nil {
		t.Fatal("a view without its own motion theme stayed instant")
	}
}

type otherSkin struct{ fluidui.DefaultSkin }

func TestViewsKeepTheirOwnSkinAndMotion(t *testing.T) {
	chosen := &fluidui.MotionTheme{}
	view := &View{UI: fluidui.NewUI()}
	view.UI.Motion = chosen
	view.UI.SetSkin(otherSkin{})
	view.applyDefaults()
	if view.UI.Motion != chosen {
		t.Fatal("the default replaced the application's motion theme")
	}
	if view.UI.Skin() != (otherSkin{}) {
		t.Fatalf("the host replaced the chosen skin with %T", view.UI.Skin())
	}
}
