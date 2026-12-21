// Command preferencescheck verifies asynchronous native preference delivery
// through a Wails-owned FluidUI View without starting Ebitengine's window loop.
package main

import (
	"fmt"
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"log"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/borealis"
	"github.com/wailsapp/wails/v3/internal/fluidui/stage"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

func main() {
	app := application.New(application.Options{Name: "FluidUI preference delivery check", Mac: application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true}})
	ready := make(chan fluidui.SystemPreferences, 1)
	_, err := window.NewWindow(app, window.WindowOptions{Window: application.WebviewWindowOptions{Title: "FluidUI preference delivery check", Width: 500, Height: 240}, NewView: func() (*window.View, error) {
		model := fluidui.NewUI()
		if err := model.AddTree(fluidui.NewTypography("Native preference delivery", fluidui.TypographyProps{}).ID("title")); err != nil {
			return nil, err
		}
		binding := stage.FollowSystemPreferences(borealis.Light(), borealis.Dark(), fluidui.PreferenceAll)
		binding.OnError = func(err error) { log.Print(err) }
		binding.OnChange = func(p fluidui.SystemPreferences, _ fluidui.Theme) {
			select {
			case ready <- p:
			default:
			}
		}
		view := &window.View{UI: model, Theme: borealis.Light()}
		view.Host(uihost.Key{}).Preferences = binding
		return view, nil
	}, OnError: func(err error) { log.Fatal(err) }})
	if err != nil {
		log.Fatal(err)
	}
	completed := make(chan struct{})
	go func() {
		select {
		case p := <-ready:
			if p.Known&(fluidui.PreferenceColorScheme|fluidui.PreferenceReducedMotion|fluidui.PreferenceLocale) == 0 {
				log.Fatal("empty native preference snapshot")
			}
			fmt.Printf("PREFERENCESCHECK_PASS known=%d locale=%s dark=%t hosted_native=true\n", p.Known, p.Locale, p.Dark)
			close(completed)
			app.Quit()
		case <-time.After(20 * time.Second):
			log.Fatal("native preference delivery timed out")
		}
	}()
	if err = app.Run(); err != nil {
		log.Fatal(err)
	}
	<-completed
}
