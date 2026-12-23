package fluidui

import "fmt"

type removalObserver struct{ fn func() }

// OnRemove observes the current incarnation of a registered widget. Removing
// or replacing it calls fn after detachment and component cleanup, even if its
// ID is reused. The returned function unregisters the callback. Both run on the UI goroutine.
// This is intended for disposing bindings/subscriptions owned by a component.
func (ui *UI) OnRemove(id string, fn func()) (func(), error) {
	w := ui.byID[id]
	if w == nil {
		return nil, fmt.Errorf("unknown widget %q", id)
	}
	if fn == nil {
		return nil, fmt.Errorf("nil removal callback for %q", id)
	}
	if ui.removalObservers == nil {
		ui.removalObservers = make(map[AccessibilityID][]*removalObserver)
	}
	key := w.accessibilityID
	o := &removalObserver{fn: fn}
	ui.removalObservers[key] = append(ui.removalObservers[key], o)
	return func() {
		o.fn = nil
		observers := ui.removalObservers[key]
		for i, current := range observers {
			if current == o {
				copy(observers[i:], observers[i+1:])
				observers[len(observers)-1] = nil
				observers = observers[:len(observers)-1]
				break
			}
		}
		if len(observers) == 0 {
			delete(ui.removalObservers, key)
		} else {
			ui.removalObservers[key] = observers
		}
	}, nil
}

func (ui *UI) takeRemovalObservers(w *Widget) []*removalObserver {
	observers := ui.removalObservers[w.accessibilityID]
	delete(ui.removalObservers, w.accessibilityID)
	return observers
}

func notifyRemoved(observers []*removalObserver) {
	for _, o := range observers {
		if o.fn != nil {
			fn := o.fn
			o.fn = nil
			fn()
		}
	}
}
