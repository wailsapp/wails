//go:build windows || (darwin && !ios) || (linux && !android)

package ui

type hostedTextSelection struct {
	clear func()
}

// BeginHostedTextInputSelection publishes the insertion point in the Composer's
// virtual document. Call on the main thread. The returned lease ends on this
// exact host even if a different window/backend is active when it is released.
func (u *UserInterface) BeginHostedTextInputSelection(caretUTF16 int) func() {
	b, ok := u.runningBackend().(*hostBackend)
	if !ok {
		return func() {}
	}
	return b.beginHostedTextInputSelection(caretUTF16)
}

func (b *hostBackend) beginHostedTextInputSelection(caretUTF16 int) func() {
	host, ok := b.host.(interface{ SetTextInputSelection(int, bool) })
	if !ok {
		return func() {}
	}
	selection := &hostedTextSelection{clear: func() { host.SetTextInputSelection(0, false) }}
	b.textSelection = selection
	host.SetTextInputSelection(max(0, caretUTF16), true)
	dispatch := b.host.Dispatch
	return func() {
		dispatch(func() {
			if b.textSelection == selection {
				b.clearHostedTextInputSelection()
			}
		})
	}
}

func (b *hostBackend) clearHostedTextInputSelection() {
	if selection := b.textSelection; selection != nil {
		b.textSelection = nil
		selection.clear()
	}
}

func (b *hostBackend) clearHostedTextInputSelectionOnMainThread() {
	if b.host != nil {
		b.host.Dispatch(b.clearHostedTextInputSelection)
	}
}
