//go:build !linux || (cgo && !gtk3)

// Command wakecheck verifies native committed text wakes a dormant FluidUI view.
// It injects at the OS toolkit event boundary, not through UI.TextInput.
package main

import (
	"fmt"
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"log"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/stage"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

func main() {
	app := application.New(application.Options{Name: "FluidUI dormant input check", Mac: application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: false}})
	ready := make(chan struct{})
	var model *fluidui.UI
	var input *fluidui.Widget
	var view *window.View
	updates := 0
	win, err := window.NewWindow(app, window.WindowOptions{Window: application.WebviewWindowOptions{Title: "FluidUI dormant input check", Width: 560, Height: 240}, NewView: func() (*window.View, error) {
		model = fluidui.NewUI()
		field := fluidui.Input().ID("input").WithFlex(fluidui.FlexStyle{Width: fluidui.Px(400), Height: fluidui.Px(36)})
		input = field.Widget
		if err := model.AddTree(fluidui.NewFlex(fluidui.FlexStyle{Padding: fluidui.AllEdges(24)}, field).ID("root")); err != nil {
			return nil, err
		}
		view = &window.View{UI: model, NextUpdate: func() time.Duration { return -1 }, Update: func() bool {
			updates++
			if updates == 2 {
				if err := model.Focus("input"); err != nil {
					log.Fatal(err)
				}
				close(ready)
				return true
			}
			return false
		}}
		view.Host(uihost.Key{}).Preferences = &stage.PreferenceBinding{}
		return view, nil
	}, OnError: func(err error) { log.Fatal(err) }})
	if err != nil {
		log.Fatal(err)
	}
	go func() {
		<-ready
		application.InvokeSync(func() { win.Native.Focus() })
		time.Sleep(350 * time.Millisecond)
		send := func(text, want string) {
			application.InvokeSync(func() { injectText(win.Native, text) })
			deadline := time.Now().Add(2 * time.Second)
			for {
				var got string
				application.InvokeSync(func() { got = input.Text })
				if got == want {
					break
				}
				if time.Now().After(deadline) {
					application.InvokeSync(func() {
						log.Fatalf("native text wake: got %q want %q focused=%q native_focus=%t updates=%d", got, want, model.Focused(), win.Native.IsFocused(), updates)
					})
				}
				time.Sleep(10 * time.Millisecond)
			}
		}
		send("first-é🙂", "first-é🙂")
		fmt.Println("WAKECHECK first native burst received")
		time.Sleep(350 * time.Millisecond)
		application.InvokeSync(func() { win.Native.Hide() })
		time.Sleep(100 * time.Millisecond)
		application.InvokeSync(func() { win.Native.SetSize(640, 280); win.Native.Show(); win.Native.Focus() })
		time.Sleep(150 * time.Millisecond)
		send("-after", "first-é🙂-after")
		application.InvokeSync(func() {
			if model.Focused() != "input" {
				log.Fatal("native restore lost retained focus")
			}
		})
		fmt.Println("WAKECHECK_PASS native_commit_burst=true unicode=true dormant_wake=true hide_show_resize=true retained_focus=true")
		app.Quit()
	}()
	go func() { time.Sleep(20 * time.Second); log.Fatal("native input wake timed out") }()
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
