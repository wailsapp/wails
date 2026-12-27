// Command wasm is an application that runs on the desktop and, compiled with
// GOOS=js GOARCH=wasm, inside a web page without a server. See README.md.
package main

import (
	"context"
	"errors"
	"log"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
)

type GreetService struct{}

func (GreetService) Greet(name string) (string, error) {
	if name == "" {
		return "", errors.New("please enter a name")
	}
	application.Get().Event.Emit("greeted", map[string]any{"name": name})
	return "Hello " + name + "!", nil
}

// Wait answers after a while, or fails if the call is cancelled.
func (GreetService) Wait(ctx context.Context, milliseconds int) error {
	select {
	case <-time.After(time.Duration(milliseconds) * time.Millisecond):
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// ServiceShutdown runs when the application quits. In the browser that takes app.Quit():
// closing the page ends it without this, so save changes when they happen.
func (GreetService) ServiceShutdown() error {
	time.Sleep(50 * time.Millisecond) // as if there were something to save
	log.Print("saved")
	return nil
}

// Remember and Recall use a store that is a file on the desktop and localStorage in
// the browser. Which one is compiled in depends on GOOS, see store_*.go.
func (GreetService) Remember(name string) error { return newStore().Save(name) }

func (GreetService) Recall() (string, error) { return newStore().Load() }

func main() {
	app := application.New(application.Options{
		Name:     "WebAssembly",
		Services: []application.Service{application.NewService(&GreetService{})},
		Assets:   assetOptions(),
		Mac:      application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewWithOptions(application.WebviewWindowOptions{Title: "WebAssembly"})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
