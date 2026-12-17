package gallery

import (
	. "github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

func addGalleryIconActions(app *UI) {
	galleryAdd(app, &Widget{ID: "icon-actions", Parent: "buttons", Kind: FlexKind, Flex: &FlexStyle{Gap: 8, AlignItems: AlignCenter, NoShrink: true}})
	galleryAdd(app, &Widget{ID: "icon-play", Parent: "icon-actions", Kind: ButtonKind, Variant: Outline, Icons: IconSlots{Leading: lucide.Play}, Tooltip: "Play", Flex: &FlexStyle{NoShrink: true}})
	galleryAdd(app, &Widget{ID: "icon-favorite", Parent: "icon-actions", Kind: ToggleKind, Checked: true, Icons: IconSlots{Leading: lucide.Star}, Tooltip: "Favourite", Flex: &FlexStyle{NoShrink: true}})
	galleryAdd(app, &Widget{ID: "icon-disabled", Parent: "icon-actions", Kind: ButtonKind, Variant: Outline, Disabled: true, Icons: IconSlots{Leading: lucide.LockKeyhole}, Tooltip: "Locked", Flex: &FlexStyle{NoShrink: true}})
	galleryAdd(app, &Widget{ID: "icon-verified", Parent: "icon-actions", Kind: BadgeKind, Variant: Secondary, Text: "Verified", Icons: IconSlots{Leading: lucide.BadgeCheck}, Flex: &FlexStyle{NoShrink: true}})
}
