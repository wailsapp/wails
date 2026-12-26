// Command wasm is an application that runs on the desktop and, compiled with
// GOOS=js GOARCH=wasm, inside a web page without a server. See README.md.
package main

import (
	"errors"
	"log"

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

// Remember and Recall use a store that is a file on the desktop and localStorage in
// the browser. Which one is compiled in depends on GOOS, see store_*.go.
func (GreetService) Remember(name string) error { return newStore().Save(name) }

func (GreetService) Recall() (string, error) { return newStore().Load() }

func main() {
	app := application.New(application.Options{
		Name:     "WebAssembly",
		Services: []application.Service{application.NewService(&GreetService{})},
		Assets:   assetOptions(),
	})
	app.Window.NewWithOptions(application.WebviewWindowOptions{Title: "WebAssembly"})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
