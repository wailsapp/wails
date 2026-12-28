//go:build !windows || !amd64

package windows

import "github.com/wailsapp/wails/v3/pkg/fluidui"

type nativeAdapter struct{}

func newNativeAdapter(*Adapter, uintptr) (*nativeAdapter, error) { return nil, ErrUnsupported }
func (*nativeAdapter) publish(*snapshot) error                   { return ErrUnsupported }
func (*nativeAdapter) close() error                              { return ErrUnsupported }

func (*nativeAdapter) refreshGeometry() error { return ErrUnsupported }

func (*Adapter) PublishInvocations([]fluidui.AccessibilityInvocation) error { return ErrUnsupported }
