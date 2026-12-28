package gallery

import (
	. "github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

func addChoiceGalleryCard(app *UI, card func(string, string)) {
	card("choices", "Search and context menus")
	galleryAdd(app, &Widget{ID: "choice-label", Parent: "choices", Kind: LabelKind, Text: "Framework", Flex: &FlexStyle{Height: Px(22), NoShrink: true}})
	galleryAdd(app, &Widget{ID: "choice-framework", Parent: "choices", Kind: ComboboxKind, Placeholder: "Select a framework", Combobox: &ComboboxOptions{
		ShowClear: true, AutoHighlight: true,
		Options: []ComboboxOption{{Value: "next", Text: "Next.js", Icons: IconSlots{Leading: lucide.FileCode}}, {Value: "svelte", Text: "SvelteKit", Icons: IconSlots{Leading: lucide.FileCode}}, {Value: "nuxt", Text: "Nuxt", Icons: IconSlots{Leading: lucide.FileCode}}, {Value: "remix", Text: "Remix", Icons: IconSlots{Leading: lucide.FileCode}}, {Value: "astro", Text: "Astro", Icons: IconSlots{Leading: lucide.FileCode}}},
	}, Flex: &FlexStyle{Height: Px(36), NoShrink: true}})
	galleryAdd(app, &Widget{ID: "choice-context", Parent: "choices", Kind: ContextMenuKind, Text: "Right-click for actions", Flex: &FlexStyle{Height: Px(80), NoShrink: true}, PopupBounds: Rect{W: 224}, Options: []SelectOption{
		{Value: "open", Label: "Open", Icons: IconSlots{Leading: lucide.FolderOpen}},
		{Value: "share", Label: "Share", Icons: IconSlots{Leading: lucide.Share2}, Children: []SelectOption{{Value: "copy-link", Label: "Copy link", Icons: IconSlots{Leading: lucide.Link}}, {Value: "send-copy", Label: "Send a copy", Icons: IconSlots{Leading: lucide.Send}}}},
		{Kind: MenuSeparator},
		{Value: "pin", Label: "Pin to workspace", Icons: IconSlots{Leading: lucide.Pin}, Kind: MenuCheckbox},
		{Value: "archive", Label: "Archive", Icons: IconSlots{Leading: lucide.Archive}, Disabled: true},
	}, Paint: func(r *Renderer, b Rect) {
		drawBox(r, b, 8, r.Theme.Muted, r.Theme.Border)
		r.Text(b.Inset(12), "Right-click for actions", 14, 400, r.Theme.Foreground, true)
	}})
	galleryAdd(app, &Widget{ID: "choice-hint", Parent: "choices", Kind: CustomKind, Flex: &FlexStyle{Height: Px(40), NoShrink: true}, Paint: func(r *Renderer, b Rect) {
		for i, line := range r.WrapText("Type to filter. Shift+F10 opens the focused context menu.", b.W, 12, 400) {
			r.Text(Rect{b.X, b.Y + float64(i)*16, b.W, 16}, line, 12, 400, r.Theme.MutedForeground, false)
		}
	}})
}
