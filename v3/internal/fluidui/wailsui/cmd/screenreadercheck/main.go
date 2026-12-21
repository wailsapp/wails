// Command screenreadercheck is an interactive native screen-reader acceptance
// fixture. It logs application events; those logs do not prove spoken output.
package main

import (
	"flag"
	"fmt"
	"log"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/borealis"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

func main() {
	dark := flag.Bool("dark", false, "use the dark palette")
	lifetime := flag.Duration("timeout", 10*time.Minute, "close after this duration; zero waits for window close")
	flag.Parse()
	if *lifetime < 0 {
		log.Fatal("timeout must be nonnegative")
	}
	app := application.New(application.Options{Name: "FluidUI screen reader check", Mac: application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true}})
	_, err := window.NewWindow(app, window.WindowOptions{
		Window: application.WebviewWindowOptions{Title: "FluidUI screen reader check", Width: 840, Height: 780},
		NewView: func() (*window.View, error) {
			model, err := newModel()
			theme := borealis.Light()
			if *dark {
				theme = borealis.Dark()
			}
			return &window.View{UI: model, Theme: theme}, err
		},
		OnError: func(err error) { log.Print(err); app.Quit() },
	})
	if err != nil {
		log.Fatal(err)
	}
	if *lifetime > 0 {
		time.AfterFunc(*lifetime, app.Quit)
	}
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}

func newModel() (*fluidui.UI, error) {
	model := fluidui.NewUI()
	model.SetSkin(borealis.Skin())
	labelled := func(name string, e fluidui.Element) fluidui.Element {
		e.Widget.Accessibility = &fluidui.AccessibilityOptions{Label: &name}
		return e
	}
	line := func(id, label string, control fluidui.Element) fluidui.Element {
		return fluidui.NewFlex(fluidui.FlexStyle{Gap: 12, AlignItems: fluidui.AlignCenter, NoShrink: true},
			fluidui.NewText(label, fluidui.TextProps{Truncate: true}).ID(id+"-label").For(control.Widget.ID).Width(fluidui.Px(160)), control).ID(id + "-row")
	}
	name := labelled("Audit name", fluidui.NewInput(fluidui.InputProps{Value: "FluidUI"}).ID("name")).Width(fluidui.Px(440))
	password := labelled("Audit password", fluidui.NewInput(fluidui.InputProps{Value: "example-only"}).ID("password")).Width(fluidui.Px(440))
	password.Widget.Password = true
	checkbox := labelled("Remember settings", fluidui.NewCheckbox(fluidui.CheckboxProps{}).ID("remember"))
	enabled := labelled("Enable preview", fluidui.NewSwitch(fluidui.SwitchProps{}).ID("enabled"))
	volume := labelled("Output volume", fluidui.NewSlider(fluidui.SliderProps{Value: 50, Step: 5}).ID("volume")).Width(fluidui.Px(440))
	volume.Widget.Accessibility.FormatValue = func(value float64) string { return fmt.Sprintf("%.0f percent", value) }
	choice := labelled("Quality", fluidui.NewSelect(fluidui.SelectProps{Value: "normal", Options: []fluidui.SelectOption{{Value: "normal", Label: "Normal"}, {Value: "high", Label: "High"}}}).ID("quality")).Width(fluidui.Px(200))
	trigger := fluidui.NewButton("Advanced settings", fluidui.ButtonProps{Variant: fluidui.Outline}).ID("advanced-trigger")
	trigger.Widget.Trigger = "advanced"
	advanced := fluidui.NewCollapsible(fluidui.CollapsibleProps{}, trigger,
		fluidui.NewCollapsibleContent(line("normalize", "Normalise audio", labelled("Normalise audio", fluidui.NewCheckbox(fluidui.CheckboxProps{}).ID("normalize")))).ID("advanced-content")).ID("advanced")
	tabs := fluidui.NewTabs(fluidui.TabsProps{Items: []fluidui.TabItem{
		{Value: "general", Text: "General", Children: []fluidui.Element{fluidui.NewText("General settings panel", fluidui.TextProps{Truncate: true}).ID("general-text")}},
		{Value: "details", Text: "Details", Children: []fluidui.Element{fluidui.NewText("Details settings panel", fluidui.TextProps{Truncate: true}).ID("details-text")}},
	}}).ID("tabs")
	announce := fluidui.NewButton("Save changes", fluidui.ButtonProps{OnClick: func() { model.Announce("Settings saved successfully") }}).ID("announce")
	open := fluidui.NewButton("Open confirmation", fluidui.ButtonProps{Variant: fluidui.Outline}).ID("open-dialog")
	open.Widget.Trigger = "confirmation"
	dialog := fluidui.NewDialog(fluidui.DialogProps{Title: "Confirm settings", Description: "This dialog contains one action. Escape closes it."},
		fluidui.NewButton("Confirm", fluidui.ButtonProps{OnClick: func() { model.Announce("Settings confirmed") }}).ID("confirm")).ID("confirmation")
	root := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Padding: fluidui.AllEdges(24), Gap: 16, Width: fluidui.Percent(100)},
		fluidui.NewText("Native screen reader acceptance", fluidui.TextProps{Size: 16, Weight: 600, Truncate: true}).ID("title"),
		line("name", "Audit name", name), line("password", "Audit password", password),
		line("remember", "Remember settings", checkbox), line("enabled", "Enable preview", enabled),
		line("volume", "Output volume", volume), line("quality", "Quality", choice), advanced, tabs,
		fluidui.NewFlex(fluidui.FlexStyle{Gap: 12}, announce, open).ID("actions")).ID("content")
	var observe func(fluidui.Element)
	observe = func(e fluidui.Element) {
		if w := e.Widget; w != nil {
			previous := w.OnEvent
			w.OnEvent = func(event fluidui.Event) {
				if previous != nil {
					previous(event)
				}
				if event.Type == fluidui.Focus || event.Type == fluidui.Change || event.Type == fluidui.Click || event.Type == fluidui.OpenChange {
					// Do not log event.Value: protected controls must stay redacted.
					log.Printf("EVENT id=%q type=%s", event.ID, event.Type)
				}
			}
		}
		for _, child := range e.Children {
			observe(child)
		}
	}
	observe(root)
	observe(dialog)
	page := fluidui.NewScrollArea(fluidui.ScrollAreaProps{}, root).ID("page").WithFlex(fluidui.FlexStyle{Width: fluidui.Percent(100), Height: fluidui.Percent(100)})
	if err := model.AddTree(page, dialog); err != nil {
		return nil, err
	}
	return model, nil
}
