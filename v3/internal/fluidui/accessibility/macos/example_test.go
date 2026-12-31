package macos_test

import (
	"github.com/wailsapp/wails/v3/internal/fluidui/accessibility/macos"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func ExampleAdapter_Publish() {
	// The native host supplies a synchronous AppKit-main-thread dispatcher.
	// Run this helper from the UI update goroutine after layout, without holding
	// locks needed by the host. Create and close the adapter on the main thread.
	syncTree := func(adapter *macos.Adapter, provider fluidui.AccessibilityProvider, onMain func(func())) error {
		adapter.DrainActions(provider)
		nodes := provider.AccessibilityTree()
		var err error
		onMain(func() { err = adapter.Publish(nodes) })
		return err
	}
	_ = syncTree
}
