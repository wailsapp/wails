package atspi

import (
	"testing"

	components "github.com/wailsapp/wails/v3/internal/templates/fluid-components/gallery"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestFullGalleryNativeSemantics(t *testing.T) {
	d, err := components.New(false)
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	if err = d.UI.Layout(fluidui.Rect{W: 1200, H: 800}); err != nil {
		t.Fatal(err)
	}
	nodes := d.UI.AccessibilityTree()
	entries, _, err := buildSnapshot(nodes, Options{Geometry: Geometry{Width: 1200, Height: 800, Scale: 1}})
	if err != nil {
		t.Fatal(err)
	}
	links := 0
	for _, node := range nodes {
		if node.Role != fluidui.AccessibilityLink {
			continue
		}
		links++
		if entries[nodePath(node.ID)].role != 88 || entries[nodePath(node.ID)].roleName != "link" {
			t.Fatalf("incorrect native link role: %+v", node)
		}
		if node.Actions&fluidui.AccessibilityActivate == 0 || node.Name == "" {
			t.Fatalf("link lost label or activation: %+v", node)
		}
	}
	if links == 0 {
		t.Fatal("full gallery omitted its Markdown links")
	}

}
