package main

import (
	"syscall/js"

	"github.com/wailsapp/wails/v3/pkg/application"
)

type localStorage struct{}

func newStore() Store { return localStorage{} }

func (localStorage) Save(value string) error {
	js.Global().Get("localStorage").Call("setItem", "name", value)
	return nil
}

func (localStorage) Load() (string, error) {
	value := js.Global().Get("localStorage").Call("getItem", "name")
	if value.IsNull() {
		return "", nil
	}
	return value.String(), nil
}

// The web host serves the frontend, so it is not part of the module.
func assetOptions() application.AssetOptions { return application.AssetOptions{} }
