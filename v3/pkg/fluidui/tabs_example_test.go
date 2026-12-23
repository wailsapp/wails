package fluidui_test

import (
	"fmt"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func ExampleNewTabs() {
	app := fluidui.NewUI()
	tabs := fluidui.NewTabs(fluidui.TabsProps{
		Orientation:    fluidui.TabsVertical,
		ActivationMode: fluidui.TabsManual,
		Items: []fluidui.TabItem{
			{Value: "account", Text: "Account", Children: []fluidui.Element{
				fluidui.NewInput(fluidui.InputProps{Value: "Alex"}).ID("name"),
			}},
			{Value: "security", Text: "Security", Children: []fluidui.Element{
				fluidui.NewSwitch(fluidui.SwitchProps{Checked: true}).ID("notifications"),
			}},
		},
		OnChange: func(value string) { fmt.Println("Selected:", value) },
	}).ID("settings")
	if err := app.AddTree(tabs); err != nil {
		panic(err)
	}
	if err := app.SetTabsValue("settings", "security"); err != nil {
		panic(err)
	}
	value, err := app.TabsValue("settings")
	if err != nil {
		panic(err)
	}
	fmt.Println(value)
	// Output:
	// Selected: security
	// security
}

func ExampleUI_SetTabsValue() {
	app := fluidui.NewUI()
	widgets := []*fluidui.Widget{
		{ID: "settings", Kind: fluidui.TabsKind, Tabs: &fluidui.TabsOptions{Value: "account"}},
		{ID: "list", Kind: fluidui.TabsListKind, Parent: "settings"},
		{ID: "account", Kind: fluidui.TabKind, Parent: "list", Choice: "account", Text: "Account"},
		{ID: "password", Kind: fluidui.TabKind, Parent: "list", Choice: "password", Text: "Password"},
		{ID: "account-panel", Kind: fluidui.TabsContentKind, Parent: "settings", Choice: "account"},
		{ID: "name", Kind: fluidui.InputKind, Parent: "account-panel", Text: "Alex"},
		{ID: "password-panel", Kind: fluidui.TabsContentKind, Parent: "settings", Choice: "password"},
		{ID: "help", Kind: fluidui.TextKind, Parent: "password-panel", Text: "Manage your sign-in settings."},
	}
	for _, widget := range widgets {
		if err := app.Add(widget); err != nil {
			panic(err)
		}
	}
	if err := app.SetTabsValue("settings", "password"); err != nil {
		panic(err)
	}
	value, err := app.TabsValue("settings")
	if err != nil {
		panic(err)
	}
	fmt.Println(value)
	// Output: password
}
