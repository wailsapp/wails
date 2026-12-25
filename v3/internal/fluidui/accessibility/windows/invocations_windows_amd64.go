//go:build windows && amd64

package windows

import (
	"fmt"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

type invocationSource struct {
	event   fluidui.AccessibilityInvocation
	element *element
}

// PublishInvocations reports completed commands, not request acceptance. Hosts
// call it before replacing the semantic snapshot; an action may have removed its
// own source. Retained COM references survive callbacks and native reentrancy.
func (a *Adapter) PublishInvocations(events []fluidui.AccessibilityInvocation) error {
	sources, err := a.invocationSources(events)
	if err != nil {
		return err
	}
	defer func() {
		for _, source := range sources {
			if source.element != nil {
				source.element.release()
			}
		}
	}()
	for index, source := range sources {
		if source.element != nil {
			result, _, _ := raiseEvent.Call(source.element.address(simpleInterface), 20009) // UIA_Invoke_InvokedEventId
			if int32(result) < 0 {
				a.retryInvocations(sources[index:])
				return fmt.Errorf("UIA invocation completion: %#x", result)
			}
		}
		if source.event.Sequence != 0 {
			a.mu.Lock()
			a.invoked = source.event.Sequence
			a.mu.Unlock()
		}
	}
	return nil
}

func (a *Adapter) invocationSources(events []fluidui.AccessibilityInvocation) ([]invocationSource, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.closed {
		return nil, ErrClosed
	}
	var sources []invocationSource
	retain := func(event fluidui.AccessibilityInvocation) {
		source := invocationSource{event: event}
		if node := a.snapshot.node(event.ID); node.ID != 0 && patternIndex(node, 10000) >= 0 {
			if e := a.native.elements[event.ID]; e != nil && e.active {
				e.addRef()
				source.element = e
			}
		}
		sources = append(sources, source)
	}
	for _, id := range a.completed {
		retain(fluidui.AccessibilityInvocation{ID: id})
	}
	a.completed = nil
	after := a.invoked
	for _, event := range events {
		if event.Sequence > after {
			retain(event)
			after = event.Sequence
		}
	}
	return sources, nil
}

func (a *Adapter) retryInvocations(sources []invocationSource) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.closed {
		return
	}
	var pending []fluidui.AccessibilityID
	for _, source := range sources {
		if source.event.Sequence == 0 {
			pending = append(pending, source.event.ID)
		}
	}
	a.completed = append(pending, a.completed...)
}
