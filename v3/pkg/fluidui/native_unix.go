//go:build linux || darwin

package fluidui

import (
	"fmt"
	"reflect"

	"github.com/ebitengine/purego"
	"github.com/wailsapp/wails/v3/internal/fluidui/nativelib"
)

func bindLibrary(name string, target any) error {
	h, err := nativelib.Open(name, name, purego.RTLD_NOW|purego.RTLD_GLOBAL)
	if err != nil {
		return err
	}
	v := reflect.ValueOf(target).Elem()
	for i := 0; i < v.NumField(); i++ {
		symbol := v.Type().Field(i).Tag.Get("symbol")
		address, err := purego.Dlsym(h, symbol)
		if err != nil {
			return fmt.Errorf("resolve %s: %w", symbol, err)
		}
		purego.RegisterFunc(v.Field(i).Addr().Interface(), address)
	}
	// Libraries remain loaded while their function pointers are in use.
	return nil
}
