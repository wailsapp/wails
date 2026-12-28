// Command tabcancelcheck exposes an owned native workspace drag fixture.
package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"log"
	"os"

	"github.com/wailsapp/wails/v3/internal/fluidui/borealis"
	"github.com/wailsapp/wails/v3/internal/fluidui/internal/fluiduidemo"
	"github.com/wailsapp/wails/v3/internal/fluidui/stage"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

type snapshot struct {
	PID                                          int
	Tab                                          fluidui.Rect
	NormalKeys, Started, Ended, Detached         int
	Active, Cancelled, Accepted, LayoutPreserved bool
	Text                                         string
}

func main() {
	stateFile := flag.String("state", "", "owned state output")
	flag.Parse()
	if *stateFile == "" {
		log.Fatal("-state required")
	}
	app := application.New(application.Options{Name: "FluidUI tab cancellation audit"})
	state := snapshot{PID: os.Getpid()}
	var win *window.Window
	var before []byte
	manager := window.NewWorkspaceWindows(app, window.WorkspaceWindowOptions{
		Window:  application.WebviewWindowOptions{Title: "FluidUI detached audit", Width: 700, Height: 450},
		OnError: func(err error) { log.Print(err) },
		NewView: func() (*window.View, *fluidui.DockWorkspace, error) {
			state.Detached++
			d, err := fluiduidemo.NewWorkspace(false)
			if err != nil {
				return nil, nil, err
			}
			return &window.View{UI: d.UI, Theme: borealis.Light(), Close: d.Close}, d.Workspace, nil
		},
	})
	var err error
	win, err = window.NewWindow(app, window.WindowOptions{
		Window:  application.WebviewWindowOptions{Title: "FluidUI tab cancellation audit", Width: 1000, Height: 700},
		OnError: func(err error) { log.Fatal(err) },
		NewView: func() (*window.View, error) {
			d, err := fluiduidemo.NewWorkspace(false)
			if err != nil {
				return nil, err
			}
			d.UI.OnKey = func(key fluidui.Key, _ fluidui.Modifiers) bool {
				if key == fluidui.KeyEscape {
					state.NormalKeys++
					log.Print("UI_ESCAPE")
				}
				return false
			}
			view := &window.View{UI: d.UI, Theme: borealis.Light(), Close: d.Close}
			view.Host(uihost.Key{}).Preferences = &stage.PreferenceBinding{}
			if err = manager.BindMain(win, view, d.Workspace); err != nil {
				return nil, err
			}
			prepare, end := view.DragDrop.Prepare, view.DragDrop.End
			view.DragDrop.Prepare = func(x, y float64) string {
				token := prepare(x, y)
				if token != "" {
					state.Started++
					state.Active = true
					before, _ = d.Workspace.SaveJSON()
					log.Printf("DRAG_STARTED token=%t", token != "")
				}
				return token
			}
			view.DragDrop.End = func(token string, accepted, cancelled bool) {
				end(token, accepted, cancelled)
				state.Active = false
				state.Ended++
				state.Accepted = accepted
				state.Cancelled = cancelled
				after, _ := d.Workspace.SaveJSON()
				state.LayoutPreserved = bytes.Equal(before, after)
				log.Printf("DRAG_ENDED accepted=%t cancelled=%t preserved=%t detached=%d", accepted, cancelled, state.LayoutPreserved, state.Detached)
			}
			view.Host(uihost.Key{}).FrameObserver = func(stage.FrameMetrics) {
				state.Tab, _ = d.UI.Bounds(d.Workspace.PanelTabID("layers"))
				if field, ok := d.UI.Lookup("workspace-notes"); ok {
					state.Text = field.Text
				}
				data, _ := json.Marshal(state)
				if err := os.WriteFile(*stateFile+".tmp", data, 0600); err != nil {
					log.Fatal(err)
				}
				if err := os.Rename(*stateFile+".tmp", *stateFile); err != nil {
					log.Fatal(err)
				}
			}
			return view, nil
		},
	})
	if err != nil {
		log.Fatal(err)
	}
	if err = app.Run(); err != nil {
		log.Fatal(err)
	}
}
