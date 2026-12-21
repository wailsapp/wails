package gallery

import . "github.com/wailsapp/wails/v3/pkg/fluidui"

// TabsGallery demonstrates independent roots, vertical manual activation and
// nested retained panels. Every visible control uses the regular FluidUI tree.
func TabsGallery(theme Theme) (*UI, func(*Renderer)) {
	app := NewUI()
	add := func(w *Widget) { galleryAdd(app, w) }
	add(&Widget{ID: "tabs-viewport", Kind: FlexKind, Flex: &FlexStyle{Direction: Column}})
	add(&Widget{ID: "tabs-scroll", Kind: ScrollAreaKind, Parent: "tabs-viewport", Bounds: Rect{W: 772, H: 636}, Flex: &FlexStyle{Grow: 1, Basis: Px(0)}})
	add(&Widget{ID: "tabs-page", Kind: FlexKind, Parent: "tabs-scroll", Flex: &FlexStyle{Direction: Column, Width: Percent(100), Padding: AllEdges(24), Gap: 16}})
	wrapped := func(id, parent, text string, height float64) {
		w := &Widget{ID: id, Kind: CustomKind, Parent: parent, Text: text, Flex: &FlexStyle{Height: Px(height), NoShrink: true}}
		w.Paint = func(r *Renderer, b Rect) {
			r.Clip(b, 0, func() {
				for i, line := range r.WrapText(w.Text, b.W, 14, 400) {
					r.Text(Rect{b.X, b.Y + float64(i)*20, b.W, 20}, line, 14, 400, r.Theme.MutedForeground, false)
				}
			})
		}
		add(w)
	}
	add(&Widget{ID: "tabs-title", Kind: TextKind, Parent: "tabs-page", Text: "Tabs", Size: 24, Weight: 600, Flex: &FlexStyle{Height: Px(34), NoShrink: true}})
	wrapped("tabs-instructions", "tabs-page", "Arrow keys move through a list. Each tab set keeps its own selection.", 40)
	add(&Widget{ID: "tabs-examples", Kind: FlexKind, Parent: "tabs-page", Flex: &FlexStyle{Direction: Row, Wrap: Wrap, Gap: 24, NoShrink: true}})

	add(&Widget{ID: "profile-tabs", Kind: TabsKind, Parent: "tabs-examples", Tabs: &TabsOptions{Value: "account"}, Flex: &FlexStyle{Grow: 1, Basis: Px(280), MinWidth: Px(280), Height: Px(200), Gap: 12}})
	add(&Widget{ID: "profile-list", Kind: TabsListKind, Parent: "profile-tabs"})
	for _, tab := range []struct{ choice, text string }{{"account", "Account"}, {"password", "Password"}, {"locked", "Disabled"}} {
		add(&Widget{ID: "profile-" + tab.choice, Kind: TabKind, Parent: "profile-list", Choice: tab.choice, Text: tab.text, Disabled: tab.choice == "locked"})
	}
	add(&Widget{ID: "account-panel", Kind: TabsContentKind, Parent: "profile-tabs", Choice: "account", Flex: &FlexStyle{Direction: Column, Gap: 8}})
	account := Field(Input().ID("account-name").Value("Alex Lee")).ID("account").Label("Display name")
	account.Widget.Parent = "account-panel"
	if err := app.AddTree(account); err != nil {
		panic(err)
	}
	add(&Widget{ID: "account-help", Kind: TextKind, Parent: "account-panel", Text: "Your edits stay when you switch tabs.", Flex: &FlexStyle{Height: Px(22), NoShrink: true}})
	add(&Widget{ID: "account-save", Kind: ButtonKind, Parent: "account-panel", Text: "Save profile", Flex: &FlexStyle{Height: Px(36), AlignSelf: AlignStart, NoShrink: true}})
	add(&Widget{ID: "password-panel", Kind: TabsContentKind, Parent: "profile-tabs", Choice: "password", Flex: &FlexStyle{Direction: Column, Gap: 8}})
	add(&Widget{ID: "password-description", Kind: TextKind, Parent: "password-panel", Text: "Choose how to verify sign-in.", Flex: &FlexStyle{Height: Px(22), NoShrink: true}})
	add(&Widget{ID: "password-method", Kind: SelectKind, Parent: "password-panel", Choice: "email", Options: []SelectOption{{Value: "email", Label: "Email verification"}, {Value: "app", Label: "Authenticator app"}}, Flex: &FlexStyle{Height: Px(36), NoShrink: true}})
	add(&Widget{ID: "password-action", Kind: ButtonKind, Parent: "password-panel", Text: "Update verification", Variant: Outline, Flex: &FlexStyle{Height: Px(36), AlignSelf: AlignStart, NoShrink: true}})

	add(&Widget{ID: "manual-tabs", Kind: TabsKind, Parent: "tabs-examples", Tabs: &TabsOptions{Value: "overview", Orientation: TabsVertical, ActivationMode: TabsManual}, Flex: &FlexStyle{Grow: 1, Basis: Px(280), MinWidth: Px(280), Height: Px(200), Gap: 12}})
	add(&Widget{ID: "manual-list", Kind: TabsListKind, Parent: "manual-tabs", Variant: Line})
	for _, tab := range []struct{ choice, text string }{{"overview", "Overview"}, {"settings", "Settings"}, {"unavailable", "Disabled"}} {
		add(&Widget{ID: "manual-" + tab.choice, Kind: TabKind, Parent: "manual-list", Choice: tab.choice, Text: tab.text, Disabled: tab.choice == "unavailable"})
	}
	add(&Widget{ID: "overview-panel", Kind: TabsContentKind, Parent: "manual-tabs", Choice: "overview", Flex: &FlexStyle{Direction: Column, Gap: 8}})
	add(&Widget{ID: "overview-title", Kind: LabelKind, Parent: "overview-panel", Text: "Manual activation", Flex: &FlexStyle{Height: Px(22), NoShrink: true}})
	add(&Widget{ID: "overview-help", Kind: TextareaKind, Parent: "overview-panel", Text: "Use Up / Down to focus a tab. Press Enter or Space to show its panel.", Flex: &FlexStyle{Height: Px(100), NoShrink: true}})
	add(&Widget{ID: "settings-panel", Kind: TabsContentKind, Parent: "manual-tabs", Choice: "settings", Flex: &FlexStyle{Direction: Column, Gap: 12}})
	settings := Field(Switch().ID("settings-switch").Checked()).ID("settings").Label("Notifications")
	settings.Widget.Parent = "settings-panel"
	if err := app.AddTree(settings); err != nil {
		panic(err)
	}
	add(&Widget{ID: "settings-button", Kind: ButtonKind, Parent: "settings-panel", Text: "Apply", Variant: Outline, Flex: &FlexStyle{Height: Px(36), AlignSelf: AlignStart, NoShrink: true}})

	wrapped("nested-label", "tabs-page", "A separate tab set, with tabs inside its first panel", 40)
	add(&Widget{ID: "workspace-tabs", Kind: TabsKind, Parent: "tabs-page", Tabs: &TabsOptions{Value: "project"}, Flex: &FlexStyle{Height: Px(152), NoShrink: true, Gap: 12}})
	add(&Widget{ID: "workspace-list", Kind: TabsListKind, Parent: "workspace-tabs", Variant: Line})
	add(&Widget{ID: "workspace-project", Kind: TabKind, Parent: "workspace-list", Choice: "project", Text: "Project"})
	add(&Widget{ID: "workspace-team", Kind: TabKind, Parent: "workspace-list", Choice: "team", Text: "Team"})
	add(&Widget{ID: "project-panel", Kind: TabsContentKind, Parent: "workspace-tabs", Choice: "project"})
	add(&Widget{ID: "project-tabs", Kind: TabsKind, Parent: "project-panel", Tabs: &TabsOptions{Value: "details"}, Flex: &FlexStyle{Gap: 12}})
	add(&Widget{ID: "project-list", Kind: TabsListKind, Parent: "project-tabs"})
	add(&Widget{ID: "project-details", Kind: TabKind, Parent: "project-list", Choice: "details", Text: "Details"})
	add(&Widget{ID: "project-history", Kind: TabKind, Parent: "project-list", Choice: "history", Text: "History"})
	add(&Widget{ID: "details-panel", Kind: TabsContentKind, Parent: "project-tabs", Choice: "details"})
	add(&Widget{ID: "details-input", Kind: InputKind, Parent: "details-panel", Text: "GPU component library", Flex: &FlexStyle{Height: Px(36), Width: Percent(100), MaxWidth: Px(320), NoShrink: true}})
	add(&Widget{ID: "history-panel", Kind: TabsContentKind, Parent: "project-tabs", Choice: "history"})
	wrapped("history-text", "history-panel", "Nested selection survives switching the parent tabs.", 40)
	add(&Widget{ID: "team-panel", Kind: TabsContentKind, Parent: "workspace-tabs", Choice: "team"})
	add(&Widget{ID: "team-input", Kind: InputKind, Parent: "team-panel", Placeholder: "Invite a teammate by email", Flex: &FlexStyle{Height: Px(36), Width: Percent(100), MaxWidth: Px(320), NoShrink: true}})
	wrapped("tabs-status", "tabs-page", "Edit a field or switch tabs to see Go events.", 40)
	app.OnEvent = func(e Event) {
		if e.Type == Change || e.Type == Click || e.Type == Commit {
			byID(app, "tabs-status").Text = eventText(e)
		}
	}
	return app, func(*Renderer) {}
}
