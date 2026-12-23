//go:build darwin && !ios

// Command imecontextcheck checks the native host range bridge using explicit
// NSTextInputClient calls. It does not claim operating-system IME acceptance.
package main

import (
	"fmt"
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"os"
	"sync"
	"time"

	"github.com/ebitengine/purego/objc"
	"github.com/wailsapp/wails/v3/internal/fluidui/stage"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

type span struct{ Location, Length uintptr }

func main() {
	app := application.New(application.Options{Name: "FluidUI native range check", Mac: application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true}})
	result := make(chan error, 1)
	var once sync.Once
	finish := func(err error) {
		once.Do(func() {
			// macOS application termination may exit before Run returns.
			if err != nil {
				fmt.Fprintln(os.Stderr, "FAIL:", err)
				os.Exit(1)
			} else {
				fmt.Println("PASS: native UTF16 insertion, marked selection, commit/undo and blur ranges (explicit API calls, not OS IME)")
			}
			result <- err
			app.Quit()
		})
	}
	var win *window.Window
	var model *fluidui.UI
	var field *fluidui.Widget
	phase, frames := 0, 0
	var preedit fluidui.TextComposition
	var err error
	win, err = window.NewWindow(app, window.WindowOptions{
		Window:  application.WebviewWindowOptions{Title: "FluidUI native range check", Width: 640, Height: 240},
		OnError: finish,
		NewView: func() (*window.View, error) {
			model = fluidui.NewUI()
			input := fluidui.NewInput(fluidui.InputProps{Value: "A😀B"}).ID("range-input")
			field = input.Widget
			field.OnEvent = func(event fluidui.Event) {
				if event.Type == fluidui.CompositionChange {
					preedit, _ = event.Value.(fluidui.TextComposition)
				}
			}
			if err := model.AddTree(fluidui.NewFlex(fluidui.FlexStyle{Padding: fluidui.AllEdges(24)}, input).ID("root")); err != nil {
				return nil, err
			}
			if err := model.Focus(field.ID); err != nil {
				return nil, err
			}
			if err := model.SetSelection(field.ID, 2, 3); err != nil {
				return nil, err
			}
			hosted := &window.View{UI: model, Theme: fluidui.NeutralLight(), Update: func() bool { return false }}
			hosted.Host(uihost.Key{}).FrameObserver = func(stage.FrameMetrics) {
				frames++
				if frames == 1 {
					win.Native.Focus()
				}
				if frames > 120 {
					finish(fmt.Errorf("range phase %d did not settle", phase))
					return
				}
				var selection, marked span
				var view objc.ID
				application.InvokeSync(func() {
					native := objc.ID(uintptr(win.Native.NativeWindow()))
					view = objc.Send[objc.ID](native, objc.RegisterName("contentView"))
					selection = objc.Send[span](view, objc.RegisterName("selectedRange"))
					marked = objc.Send[span](view, objc.RegisterName("markedRange"))
				})
				switch phase {
				case 0:
					if selection != (span{3, 0}) {
						return // allow initial window focus and Composer session startup
					}
					application.InvokeSync(func() {
						text := objc.Send[objc.ID](objc.ID(objc.GetClass("NSString")), objc.RegisterName("stringWithUTF8String:"), "😀日本")
						objc.Send[struct{}](view, objc.RegisterName("setMarkedText:selectedRange:replacementRange:"), text, span{2, 2}, span{^uintptr(0) >> 1, 0})
					})
					phase++
				case 1:
					if preedit.Text != "😀日本" {
						return
					}
					if selection != (span{5, 2}) || marked != (span{3, 4}) || field.Text != "A😀B" || preedit.SelectionStart != 1 || preedit.SelectionEnd != 3 {
						finish(fmt.Errorf("preedit range mismatch: selection=%+v marked=%+v preview=%+v", selection, marked, preedit))
						return
					}
					application.InvokeSync(func() {
						text := objc.Send[objc.ID](objc.ID(objc.GetClass("NSString")), objc.RegisterName("stringWithUTF8String:"), "日本")
						objc.Send[struct{}](view, objc.RegisterName("insertText:replacementRange:"), text, span{^uintptr(0) >> 1, 0})
					})
					phase++
				case 2:
					if field.Text != "A😀日本" {
						return
					}
					if !model.Undo(field.ID) || field.Text != "A😀B" {
						finish(fmt.Errorf("composition commit/undo changed the replacement contract"))
						return
					}
					phase++
				case 3:
					if selection != (span{3, 0}) {
						return
					}
					model.Blur()
					phase++
				case 4:
					if selection.Location != ^uintptr(0)>>1 {
						return
					}
					finish(nil)
				}
			}
			return hosted, nil
		},
	})
	if err == nil {
		timer := time.AfterFunc(20*time.Second, func() { finish(fmt.Errorf("native range check timed out")) })
		err = app.Run()
		timer.Stop()
	}
	if err == nil {
		select {
		case err = <-result:
		default:
			err = fmt.Errorf("native range check closed before completion")
		}
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
