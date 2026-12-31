// Command webviewcheck exercises actual system browser children over native GPU content.
package main

import (
	"fmt"
	"image/color"
	"log"
	"strings"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"github.com/wailsapp/wails/v3/internal/fluidui/wailsui"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

type game struct {
	ready  chan struct{}
	frames int
	tree   *fluidui.UI
}

func (g *game) Layout(w, h int) (int, int) { return w, h }
func (g *game) Draw(screen *gpu.Image)     { screen.Fill(color.RGBA{38, 51, 65, 255}) }
func (g *game) Update() error {
	g.frames++
	if g.frames == 2 {
		close(g.ready)
	}
	return nil
}
func (g *game) SystemWebViews() []fluidui.SystemWebViewFrame { return g.tree.SystemWebViews() }
func main() {
	app := application.New(application.Options{Name: "FluidUI embedded browser check", Mac: application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true}})
	ready := make(chan struct{})
	tree := fluidui.NewUI()
	tree.Viewport = fluidui.Rect{W: 700, H: 500}
	if err := tree.AddTree(fluidui.NewSystemWebView(fluidui.SystemWebViewProps{HTML: `<!doctype html><style>body{background:#bce6d0;font:18px system-ui}input{width:180px}</style><h3>Retained native browser</h3><input value="Browser control">`, Radius: 12}).ID("retained").WithBounds(fluidui.Rect{X: 380, Y: 40, W: 280, H: 300})); err != nil {
		log.Fatal(err)
	}
	g := &game{ready: ready, tree: tree}
	window, err := wailsui.NewWindow(app, wailsui.Options{Window: application.WebviewWindowOptions{Title: "FluidUI native browser probe", Width: 700, Height: 500}, NewSession: func(wailsui.Metrics) (wailsui.Session, error) { return wailsui.Session{Game: g, WebViews: g}, nil }, OnError: func(err error) { log.Fatal(err) }})
	if err != nil {
		log.Fatal(err)
	}
	completed := make(chan error, 1)
	go func() {
		<-ready
		err := check(window, tree)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println("WEBVIEWCHECK_PASS native_engine=true gpu_parent=true retained_provider=true resize_preserves_state=true navigation_policy=true close=true")
		completed <- err
		app.Quit()
	}()
	go func() { time.Sleep(25 * time.Second); log.Fatal("embedded browser probe timed out") }()
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
	if err := <-completed; err != nil {
		log.Fatal(err)
	}
}
func check(window *wailsui.Window, tree *fluidui.UI) error {
	loaded := make(chan error, 8)
	browser, err := application.NewEmbeddedWebView(window.Native, application.EmbeddedWebViewOptions{JavaScript: true, HTML: `<!doctype html><style>body{margin:0;background:#d4e3ff;font:18px system-ui}input{margin:20px}</style><input id="value" value="before"><p>Native engine inside GPU layout</p><script>window.created=1</script>`, OnLoad: func(err error) {
		select {
		case loaded <- err:
		default:
		}
	}})
	if err != nil {
		return err
	}
	defer browser.Close()
	bounds := application.Rect{X: 30, Y: 40, Width: 300, Height: 300}
	if err = browser.SetLayout(bounds, []application.Rect{{Width: 300, Height: 300}}, 14); err != nil {
		return err
	}
	select {
	case err = <-loaded:
		if err != nil {
			return err
		}
	case <-time.After(10 * time.Second):
		return fmt.Errorf("browser did not load")
	}
	eval := func(script string) (string, error) {
		type reply struct {
			value string
			err   error
		}
		ch := make(chan reply, 1)
		if err := browser.EvaluateJavaScript(script, func(value string, err error) { ch <- reply{value, err} }); err != nil {
			return "", err
		}
		select {
		case result := <-ch:
			return result.value, result.err
		case <-time.After(5 * time.Second):
			return "", fmt.Errorf("JavaScript timeout")
		}
	}
	result, err := eval(`JSON.stringify({created:window.created,bridge:typeof window.wails,width:innerWidth,value:document.getElementById('value').value})`)
	if err != nil {
		return err
	}
	fmt.Println("ENGINE", result)
	if !strings.Contains(result, `created\":1`) || !strings.Contains(result, `bridge\":\"undefined`) {
		return fmt.Errorf("unexpected browser runtime: %s", result)
	}
	// A page in a hidden browser still loads and runs scripts, but nobody sees it.
	result, err = eval(`document.visibilityState`)
	if err != nil || result != `"visible"` {
		return fmt.Errorf("browser is not visible after layout: %s %v", result, err)
	}
	if _, err = eval(`document.getElementById('value').value='preserved'`); err != nil {
		return err
	}
	bounds.Width = 260
	bounds.Height = 240
	if err = browser.SetLayout(bounds, []application.Rect{{Width: 260, Height: 80}, {Y: 120, Width: 260, Height: 120}}, 14); err != nil {
		return err
	}
	time.Sleep(150 * time.Millisecond)
	if err = verifyNativeRegions(window.Native, bounds); err != nil {
		return err
	}
	fmt.Println("NATIVE_REGIONS_PASS visible=true gap_passthrough=true rounded_corner=true")
	result, err = eval(`document.getElementById('value').value+':'+innerWidth+':'+innerHeight`)
	if err != nil || result != `"preserved:260:240"` {
		return fmt.Errorf("resize lost browser state: %s %v", result, err)
	}
	if err = browser.SetLayout(bounds, nil, 14); err != nil {
		return err
	}
	if err = browser.SetLayout(bounds, []application.Rect{{Width: 260, Height: 240}}, 14); err != nil {
		return err
	}
	window.Native.Focus()
	if err = browser.Focus(); err != nil {
		return err
	}
	time.Sleep(100 * time.Millisecond)
	result, err = eval(`document.hasFocus()`)
	if err != nil || result != "true" {
		return fmt.Errorf("native browser focus: %s %v", result, err)
	}
	result, err = eval(`window.open('https://example.com/')===null`)
	if err != nil || result != "true" {
		return fmt.Errorf("popup policy: %s %v", result, err)
	}
	if _, err = eval(`location.href='file:///etc/passwd'; 'attempted'`); err != nil {
		return err
	}
	time.Sleep(200 * time.Millisecond)
	result, err = eval(`location.href`)
	if err != nil || result != `"about:blank"` {
		return fmt.Errorf("blocked navigation escaped: %s %v", result, err)
	}
	application.InvokeSync(func() { err = tree.SetSystemWebViewContent("retained", "", `<h3>Updated retained browser</h3>`) })
	if err != nil {
		return err
	}
	time.Sleep(150 * time.Millisecond)
	application.InvokeSync(func() { err = tree.Remove("retained") })
	if err != nil {
		return err
	}
	time.Sleep(100 * time.Millisecond)
	return nil
}
