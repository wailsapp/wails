package gallery

import (
	. "github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

// Compound controls reuse the same editing, layout and event paths as their
// standalone counterparts in a responsive, scrollable card.
func addCompositionGalleryCard(app *UI, card func(string, string)) {
	add := func(w *Widget) { galleryAdd(app, w) }
	card("verification", "Composed controls")
	byID(app, "verification").Flex.Height = Px(408)
	add(&Widget{ID: "verification-label", Parent: "verification", Kind: LabelKind, Text: "Workspace", Flex: &FlexStyle{Height: Px(22), NoShrink: true}})
	add(&Widget{ID: "verification-group", Parent: "verification", Kind: InputGroupKind, Flex: &FlexStyle{Height: Px(36), NoShrink: true}})
	add(&Widget{ID: "verification-workspace", Parent: "verification-group", Kind: InputKind, Text: "native-ui"})
	add(&Widget{ID: "verification-prefix", Parent: "verification-group", Kind: InputGroupAddonKind})
	add(&Widget{ID: "verification-prefix-text", Parent: "verification-prefix", Kind: InputGroupTextKind, Icons: IconSlots{Leading: lucide.AtSign}})
	add(&Widget{ID: "verification-suffix", Parent: "verification-group", Kind: InputGroupAddonKind, InputGroupAddon: &InputGroupAddonOptions{Align: InputGroupInlineEnd}})
	add(&Widget{ID: "verification-copy", Parent: "verification-suffix", Kind: InputGroupButtonKind, Tooltip: "Copy workspace", Icons: IconSlots{Leading: lucide.Copy}, InputGroupButton: &InputGroupButtonOptions{Size: InputGroupButtonIconXS}, OnEvent: func(e Event) {
		if e.Type == Click && app.Clipboard != nil {
			if err := app.Clipboard.WriteText(byID(app, "verification-workspace").Text); err != nil {
				app.OnEvent(Event{ID: "verification-copy", Type: ClipboardError, Value: err})
			}
		}
	}})
	add(&Widget{ID: "verification-code-label", Parent: "verification", Kind: LabelKind, Text: "Verification code", Flex: &FlexStyle{Height: Px(22), NoShrink: true}})
	code := &Widget{ID: "verification-code", Parent: "verification", Kind: InputOTPKind, InputOTP: &InputOTPOptions{Groups: []int{3, 3}, Pattern: OTPDigits}, Flex: &FlexStyle{Height: Px(36), NoShrink: true, AlignSelf: AlignStart}}
	add(code)
	add(&Widget{ID: "verification-actions", Parent: "verification", Kind: ButtonGroupKind, Flex: &FlexStyle{Height: Px(36), NoShrink: true, AlignSelf: AlignStart}})
	add(&Widget{ID: "verification-send", Parent: "verification-actions", Kind: ButtonKind, Text: "Send code", Icons: IconSlots{Leading: lucide.Send}, Variant: Outline})
	add(&Widget{ID: "verification-reset", Parent: "verification-actions", Kind: ButtonKind, Text: "Reset", Icons: IconSlots{Leading: lucide.RotateCcw}, Variant: Outline, OnEvent: func(e Event) {
		if e.Type == Click {
			_ = app.SetInputOTPValue(code.ID, "")
		}
	}})
	add(&Widget{ID: "verification-help", Parent: "verification", Kind: ButtonKind, Text: "About verification", Icons: IconSlots{Trailing: lucide.CircleQuestionMark}, Variant: Link, Flex: &FlexStyle{Height: Px(36), NoShrink: true, AlignSelf: AlignStart}})
	add(&Widget{ID: "verification-preview", Kind: HoverCardKind, Text: "One-time codes", Content: "Paste a code, or type each digit. Arrow keys move between slots.", HoverCard: &HoverCardOptions{AnchorID: "verification-help"}})
	add(&Widget{ID: "verification-hint", Parent: "verification", Kind: TextKind, Text: "Hover or focus the help link for details.", Size: 12, Flex: &FlexStyle{Height: Px(20), NoShrink: true}})
}
