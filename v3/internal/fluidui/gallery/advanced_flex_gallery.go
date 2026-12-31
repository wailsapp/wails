package gallery

import (
	. "github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

func addAdvancedGalleryCards(app *UI, card func(string, string)) {
	add := func(w *Widget) { galleryAdd(app, w) }
	card("commands", "Search and modal panels")
	byID(app, "commands").Flex.Height = Px(400)
	add(&Widget{ID: "command-palette", Kind: CommandKind, Parent: "commands", Command: &CommandOptions{
		Items:  []CommandItem{{ID: "search", Text: "Search files", Icons: IconSlots{Leading: lucide.Search}, Group: "workspace"}, {ID: "profile", Text: "Edit profile", Icons: IconSlots{Leading: lucide.UserRound}, Group: "workspace"}, {ID: "delete", Text: "Delete account", Icons: IconSlots{Leading: lucide.Trash}, Group: "workspace"}, {ID: "disabled", Text: "Unavailable command", Icons: IconSlots{Leading: lucide.LockKeyhole}, Disabled: true, Group: "workspace"}},
		Groups: []CommandGroup{{ID: "workspace", Heading: "Workspace"}},
	}, Flex: &FlexStyle{Grow: 1, Basis: Px(0), MinHeight: Px(200)}, OnEvent: func(e Event) {
		if e.Type != Commit {
			return
		}
		selection := e.Value.(CommandSelection)
		switch selection.ID {
		case "profile":
			_ = app.OpenOverlay("profile-sheet")
		case "delete":
			_ = app.OpenOverlay("account-alert")
		}
	}})
	add(&Widget{ID: "modal-actions", Parent: "commands", Kind: FlexKind, Flex: &FlexStyle{Gap: 8, Height: Px(36), NoShrink: true}})
	add(&Widget{ID: "show-sheet", Parent: "modal-actions", Kind: ButtonKind, Text: "Edit profile", Icons: IconSlots{Leading: lucide.UserRound}, Variant: Outline, Trigger: "profile-sheet", Flex: &FlexStyle{Grow: 1, Height: Px(36)}})
	add(&Widget{ID: "show-alert", Parent: "modal-actions", Kind: ButtonKind, Text: "Confirm", Icons: IconSlots{Leading: lucide.CircleCheck}, Variant: Outline, Trigger: "account-alert", Flex: &FlexStyle{Grow: 1, Height: Px(36)}})
	addProfileSheet(app, false)
	addAccountAlert(app, false)
	card("panels", "Resizable workspace")
	add(&Widget{ID: "workspace-panels", Parent: "panels", Kind: ResizableKind, Resizable: &ResizableOptions{WithHandle: true, Panels: map[string]ResizablePanelOptions{"workspace-nav": {Size: 35, MinSize: 20, Collapsible: true}, "workspace-editor": {Size: 65, MinSize: 35}}}, Flex: &FlexStyle{Grow: 1, Basis: Px(0), MinHeight: Px(170)}})
	add(&Widget{ID: "workspace-nav", Parent: "workspace-panels", Kind: FlexKind, Flex: &FlexStyle{Direction: Column, Padding: AllEdges(8), Gap: 8}})
	for _, name := range []string{"Files", "Pages", "Media"} {
		add(&Widget{ID: "nav-" + name, Parent: "workspace-nav", Kind: ButtonKind, Text: name, Variant: Ghost, Flex: &FlexStyle{Height: Px(36), NoShrink: true}})
	}
	add(&Widget{ID: "workspace-editor", Parent: "workspace-panels", Kind: FlexKind, Flex: &FlexStyle{Direction: Column, Padding: AllEdges(12), Gap: 10}})
	add(&Widget{ID: "editor-label", Parent: "workspace-editor", Kind: LabelKind, Text: "Editor", Flex: &FlexStyle{Height: Px(22), NoShrink: true}})
	add(&Widget{ID: "editor-title", Parent: "workspace-editor", Kind: InputKind, Text: "Project notes", Flex: &FlexStyle{Height: Px(36), NoShrink: true}})
	add(&Widget{ID: "editor-notes", Parent: "workspace-editor", Kind: TextareaKind, Text: "Drag the divider.\nYour edits remain.", Flex: &FlexStyle{Grow: 1, Basis: Px(0), MinHeight: Px(64)}})
	add(&Widget{ID: "panel-hint", Parent: "panels", Kind: TextKind, Text: "Tab to the handle, then use arrow keys.", Size: 12, Flex: &FlexStyle{Height: Px(20), NoShrink: true}})
	card("disclosure", "Collapsible details")
	add(&Widget{ID: "project-section", Parent: "disclosure", Kind: CollapsibleKind, Open: true, Flex: &FlexStyle{Direction: Column, Gap: 12, Grow: 1, Basis: Px(0)}})
	add(&Widget{ID: "project-toggle", Parent: "project-section", Kind: ButtonKind, Text: "Project details", Trigger: "project-section", Variant: Outline, Flex: &FlexStyle{Height: Px(36), NoShrink: true}})
	add(&Widget{ID: "project-content", Parent: "project-section", Kind: CollapsibleContentKind, Flex: &FlexStyle{Direction: Column, Gap: 12}})
	add(&Widget{ID: "project-name-label", Parent: "project-content", Kind: LabelKind, Text: "Name", Flex: &FlexStyle{Height: Px(22), NoShrink: true}})
	add(&Widget{ID: "project-name", Parent: "project-content", Kind: InputKind, Text: "Native UI", Flex: &FlexStyle{Height: Px(36), NoShrink: true}})
	add(&Widget{ID: "project-note", Parent: "project-content", Kind: TextKind, Text: "Close and reopen: values are preserved.", Size: 12, Flex: &FlexStyle{Height: Px(20), NoShrink: true}})
	add(&Widget{ID: "project-sibling", Parent: "project-section", Kind: ButtonKind, Text: "I move with the section", Icons: IconSlots{Leading: lucide.ArrowUpDown}, Variant: Ghost, Flex: &FlexStyle{Height: Px(32), NoShrink: true}})
}
