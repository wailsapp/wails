package gallery

import . "github.com/wailsapp/wails/v3/pkg/fluidui"

// SheetGallery demonstrates a responsive modal sheet, including ordinary input
// widgets, a pinned footer and the generated close control.
func SheetGallery(theme Theme) (*UI, func(*Renderer)) {
	app := NewUI()
	galleryAdd(app, &Widget{ID: "open-sheet", Kind: ButtonKind, Text: "Edit profile", Variant: Outline, Bounds: Rect{32, 80, 160, 36}, Trigger: "profile-sheet"})
	addProfileSheet(app, true)
	return app, modalPanelGalleryBackground
}

func addProfileSheet(app *UI, open bool) {
	galleryAdd(app, &Widget{ID: "profile-sheet", Kind: SheetKind, Text: "Edit profile", Content: "Make changes to your profile here. Click save when you are done.", Open: open, Sheet: &SheetOptions{FooterID: "sheet-footer"}})
	galleryAdd(app, &Widget{ID: "sheet-form", Kind: FlexKind, Parent: "profile-sheet", Bounds: Rect{Y: 128}, Flex: &FlexStyle{Direction: Column, Gap: 16, Width: Percent(100), Padding: Edges{Left: 16, Right: 16}}})
	for _, field := range []struct{ id, label, value string }{{"name", "Name", "Lea"}, {"username", "Username", "@lea"}} {
		id := "sheet-" + field.id
		galleryAdd(app, &Widget{ID: id + "-group", Kind: FlexKind, Parent: "sheet-form", Flex: &FlexStyle{Direction: Column, Gap: 8}})
		galleryAdd(app, &Widget{ID: id + "-label", Kind: LabelKind, Parent: id + "-group", Text: field.label, Bounds: Rect{H: 22}})
		galleryAdd(app, &Widget{ID: id, Kind: InputKind, Parent: id + "-group", Text: field.value, Bounds: Rect{H: 36}})
	}
	galleryAdd(app, &Widget{ID: "sheet-footer", Kind: FlexKind, Parent: "profile-sheet"})
	galleryAdd(app, &Widget{ID: "sheet-save", Kind: ButtonKind, Parent: "sheet-footer", Text: "Save changes", CloseTarget: "profile-sheet", Bounds: Rect{H: 36}})
	galleryAdd(app, &Widget{ID: "sheet-cancel", Kind: ButtonKind, Parent: "sheet-footer", Text: "Cancel", Variant: Outline, CloseTarget: "profile-sheet", Bounds: Rect{H: 36}})
}

// AlertDialogGallery demonstrates an explicit confirmation. Reopening with its
// trigger focuses Cancel; selecting Continue emits the usual Go Click event.
func AlertDialogGallery(theme Theme) (*UI, func(*Renderer)) {
	app := NewUI()
	galleryAdd(app, &Widget{ID: "open-alert-dialog", Kind: ButtonKind, Text: "Delete account", Variant: Outline, Bounds: Rect{32, 80, 160, 36}, Trigger: "account-alert"})
	addAccountAlert(app, true)
	return app, modalPanelGalleryBackground
}

func addAccountAlert(app *UI, open bool) {
	galleryAdd(app, &Widget{ID: "account-alert", Kind: AlertDialogKind, Text: "Are you absolutely sure?", Content: "This action cannot be undone. This will permanently delete your account and remove your data from our servers.", Open: open, AlertDialog: &AlertDialogOptions{CancelID: "alert-cancel", FooterID: "alert-footer"}})
	galleryAdd(app, &Widget{ID: "alert-footer", Kind: FlexKind, Parent: "account-alert"})
	galleryAdd(app, &Widget{ID: "alert-cancel", Kind: ButtonKind, Text: "Cancel", Variant: Outline, Parent: "alert-footer", CloseTarget: "account-alert", Bounds: Rect{W: 80, H: 36}, Flex: &FlexStyle{Width: Px(80)}})
	galleryAdd(app, &Widget{ID: "alert-continue", Kind: ButtonKind, Text: "Continue", Parent: "alert-footer", CloseTarget: "account-alert", Bounds: Rect{W: 96, H: 36}, Flex: &FlexStyle{Width: Px(96)}})
}

func modalPanelGalleryBackground(r *Renderer) {
	r.Text(Rect{32, 24, 708, 28}, "Australis · Sheets and alert dialogs", 22, 600, r.Theme.Foreground, false)
	galleryFooter(r, "Modal panels retain focus and follow the viewport.")
}
