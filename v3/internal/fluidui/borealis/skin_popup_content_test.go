package borealis

import (
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

func TestMenuContentReservesMarksShortcutsAndSubmenus(t *testing.T) {
	for _, theme := range []fluidui.Theme{Light(), Dark()} {
		for _, disabled := range []bool{false, true} {
			g := &actionContentGPU{opacity: 1}
			r, err := fluidui.NewGPURenderer(uihost.Key{}, 300, 100, 1, theme, g)
			if err != nil {
				t.Fatal(err)
			}
			item := fluidui.MenuItemPaint{
				Bounds: fluidui.Rect{X: 10, Y: 20, W: 230, H: 32}, Owner: fluidui.DropdownKind, FontSize: 13,
				State: fluidui.State{Focused: true, Disabled: disabled},
				Option: fluidui.SelectOption{Label: "Long 日本語 project action", Icons: fluidui.IconSlots{Leading: lucide.Folder, Trailing: lucide.ArrowRight},
					Kind: fluidui.MenuCheckbox, Checked: true, Shortcut: "Ctrl+P", Children: []fluidui.SelectOption{{Value: "child", Label: "Open"}}},
			}
			Skin().PaintMenuItem(r, item)
			r.Close()
			if len(g.icons) != 2 || len(g.labels) != 2 || g.polygons < 2 {
				t.Fatalf("menu lost label, icons, shortcut, check or submenu: icons=%+v labels=%+v marks=%d", g.icons, g.labels, g.polygons)
			}
			shortcut, label := g.labels[0], g.labels[1]
			if label.bounds.X < item.Bounds.X+32 || g.icons[1].bounds.X+16+16 > shortcut.bounds.X || shortcut.bounds.X+shortcut.bounds.W > item.Bounds.X+item.Bounds.W-32 {
				t.Fatalf("menu slots overlap: icons=%+v labels=%+v", g.icons, g.labels)
			}
			wantOpacity, wantInk := 1., theme.AccentForeground
			if disabled {
				wantOpacity, wantInk = .45, theme.PopoverForeground
			}
			if label.opacity != wantOpacity || label.ink != wantInk {
				t.Fatalf("menu active/disabled state = %+v", label)
			}
		}
	}
}
