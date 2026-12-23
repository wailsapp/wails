//go:build !darwin || ios

package macos

import "github.com/wailsapp/wails/v3/pkg/fluidui"

type nativeAdapter struct{}

func newNativeAdapter(*Adapter, uintptr) (*nativeAdapter, error) { return nil, ErrUnsupported }
func (*nativeAdapter) publish([]fluidui.AccessibilityNode) error { return ErrUnsupported }
func (*nativeAdapter) close() error                              { return ErrUnsupported }

func (*nativeAdapter) focusedElement() (uintptr, error) { return 0, ErrUnsupported }
