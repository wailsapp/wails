//go:build windows

package fluidui

import (
	"fmt"
	"reflect"
	"strings"
	"sync"

	"github.com/ebitengine/purego"
	"github.com/wailsapp/wails/v3/internal/fluidui/dll"
	"golang.org/x/sys/windows"
)

const (
	cairoLibrary      = "libcairo-2.dll"
	pangoLibrary      = "libpangocairo-1.0-0.dll"
	fontconfigLibrary = "libfontconfig-1.dll"
)

var libraries = struct {
	sync.Mutex
	handles map[string]windows.Handle
}{handles: make(map[string]windows.Handle)}

func bindLibrary(name string, target any) error {
	libraries.Lock()
	defer libraries.Unlock()
	v := reflect.ValueOf(target).Elem()
	for i := 0; i < v.NumField(); i++ {
		symbol := v.Type().Field(i).Tag.Get("symbol")
		owner := name
		// Unlike dlsym, GetProcAddress does not search imported libraries.
		if name == pangoLibrary {
			switch {
			case strings.HasPrefix(symbol, "g_"):
				owner = "libgobject-2.0-0.dll"
			case !strings.HasPrefix(symbol, "pango_cairo_"):
				owner = "libpango-1.0-0.dll"
			}
		}
		h := libraries.handles[owner]
		if h == 0 {
			var err error
			h, err = dll.Load(owner)
			if err != nil {
				return err
			}
			libraries.handles[owner] = h
		}
		address, err := dll.Symbol(h, symbol)
		if err != nil {
			return fmt.Errorf("resolve %s in %s: %w", symbol, owner, err)
		}
		purego.RegisterFunc(v.Field(i).Addr().Interface(), address)
	}
	return nil
}
