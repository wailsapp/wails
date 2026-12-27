package main

import (
	"errors"
	"syscall/js"

	"github.com/wailsapp/wails/v3/pkg/application"
)

type localStorage struct{}

func newStore() Store { return localStorage{} }

// call runs a method of localStorage. A browser that blocks storage throws an exception as
// soon as the property is read, and Go only survives those of Call, Invoke and New.
func (localStorage) call(method string, args ...any) (result js.Value, err error) {
	defer func() {
		if e := recover(); e != nil {
			err = errors.New("the browser does not allow storage")
			if e, ok := e.(js.Error); ok {
				err = e
			}
		}
	}()
	storage := js.Global().Get("Reflect").Call("get", js.Global(), "localStorage")
	return storage.Call(method, args...), nil
}

func (s localStorage) Save(value string) error {
	_, err := s.call("setItem", "name", value)
	return err
}

func (s localStorage) Load() (string, error) {
	value, err := s.call("getItem", "name")
	if err != nil {
		return "", err
	}
	if value.IsNull() {
		return "", nil
	}
	return value.String(), nil
}

// The web host serves the frontend, so it is not part of the module.
func assetOptions() application.AssetOptions { return application.AssetOptions{} }
