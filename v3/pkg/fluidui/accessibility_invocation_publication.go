package fluidui

import "fmt"

// PublishAccessibilityInvocations is optional on both provider and adapter.
// Invoke before publishing a replacement semantic snapshot, including idle
// frames. The adapter owns its sequence cursor and native object references.
func PublishAccessibilityInvocations(provider AccessibilityProvider, adapter any) error {
	source, _ := provider.(AccessibilityInvocationSource)
	return publishAccessibilityInvocations(source, adapter)
}

func publishAccessibilityInvocations(source AccessibilityInvocationSource, adapter any) error {
	sink, ok := adapter.(interface {
		PublishInvocations([]AccessibilityInvocation) error
	})
	if !ok {
		return nil
	}
	var events []AccessibilityInvocation
	if source != nil {
		var after uint64
		if cursor, ok := adapter.(interface{ AccessibilityInvocationCursor() (uint64, uint64) }); ok {
			id, sequence := cursor.AccessibilityInvocationCursor()
			if id != source.AccessibilityInvocationSourceID() {
				return fmt.Errorf("accessibility invocation source is not bound")
			}
			after = sequence
		}
		events = source.AccessibilityInvocations(after)
	}
	return sink.PublishInvocations(events)
}

// AccessibilityInvocationPublication keeps the entry producer alive across an
// update that may replace its UI. Begin runs before actions/input, Publish after
// callbacks and before native tree replacement. A newly attached stream starts
// at its current tail; returning to an old UI never replays its past commands.
// All methods belong on the UI goroutine.
type AccessibilityInvocationPublication struct {
	provider AccessibilityInvocationSource
	adapter  any
	pending  bool
}

// PrepareBegin captures provider-owned data on the UI goroutine. Run its
// returned function synchronously on the native adapter's actor before input.
func (p *AccessibilityInvocationPublication) PrepareBegin(provider AccessibilityProvider, adapter any) func() error {
	previous := p.capturePendingSource()
	if !consumesAccessibilityInvocations(adapter) {
		return func() error { p.provider = previous; return p.flush() }
	}
	current := captureInvocationSource(provider)
	return func() error {
		p.provider = previous
		if err := p.flush(); err != nil {
			return err
		}
		if err := bindAccessibilityInvocations(current, adapter); err != nil {
			return err
		}
		p.provider, _ = provider.(AccessibilityInvocationSource)
		p.adapter, p.pending = adapter, true
		return nil
	}
}

// Begin is the convenience form for hosts whose UI and native adapter share an actor.
func (p *AccessibilityInvocationPublication) Begin(provider AccessibilityProvider, adapter any) error {
	return p.PrepareBegin(provider, adapter)()
}

// PreparePublish detaches completed commands after input. Run its returned
// function synchronously on the native actor before replacing the native tree.
// A failed delivery retains only detached records for the next attempt.
func (p *AccessibilityInvocationPublication) PreparePublish(provider AccessibilityProvider, adapter any) func() error {
	previous := p.capturePendingSource()
	if !consumesAccessibilityInvocations(adapter) {
		return func() error { p.provider = previous; return p.flush() }
	}
	current := captureInvocationSource(provider)
	return func() error {
		p.provider = previous
		if err := p.flush(); err != nil {
			return err
		}
		if err := bindAccessibilityInvocations(current, adapter); err != nil {
			return err
		}
		return publishAccessibilityInvocations(current, adapter)
	}
}

// Publish is the convenience form for hosts whose UI and native adapter share an actor.
func (p *AccessibilityInvocationPublication) Publish(provider AccessibilityProvider, adapter any) error {
	return p.PreparePublish(provider, adapter)()
}
func (p *AccessibilityInvocationPublication) flush() error {
	if !p.pending {
		return nil
	}
	if err := publishAccessibilityInvocations(p.provider, p.adapter); err != nil {
		return err
	}
	p.provider, p.adapter, p.pending = nil, nil, false
	return nil
}

func bindAccessibilityInvocations(source AccessibilityInvocationSource, adapter any) error {
	sink, ok := adapter.(interface {
		AccessibilityInvocationCursor() (uint64, uint64)
		BindAccessibilityInvocations(uint64, uint64) error
	})
	if !ok {
		return nil
	}
	var id, sequence uint64
	journaled := source != nil
	if journaled {
		id = source.AccessibilityInvocationSourceID()
		if id == 0 {
			return fmt.Errorf("accessibility invocation source identity must be nonzero")
		}
	}
	current, _ := sink.AccessibilityInvocationCursor()
	if current == id {
		return nil
	}
	if journaled {
		events := source.AccessibilityInvocations(0)
		if len(events) > 0 {
			sequence = events[len(events)-1].Sequence
		}
	}
	return sink.BindAccessibilityInvocations(id, sequence)
}

// Only the source protocol is retained: no synthetic semantic-provider methods
// are needed, and borrowed journal storage never crosses the actor boundary.
type detachedInvocationSource struct {
	id     uint64
	events []AccessibilityInvocation
}

func (s *detachedInvocationSource) AccessibilityInvocationSourceID() uint64 { return s.id }
func (s *detachedInvocationSource) AccessibilityInvocations(after uint64) []AccessibilityInvocation {
	for i, event := range s.events {
		if event.Sequence > after {
			return s.events[i:]
		}
	}
	return nil
}
func captureInvocationSource(provider any) AccessibilityInvocationSource {
	if detached, ok := provider.(*detachedInvocationSource); ok {
		return detached
	}
	source, ok := provider.(AccessibilityInvocationSource)
	if !ok {
		return nil
	}
	return &detachedInvocationSource{id: source.AccessibilityInvocationSourceID(), events: append([]AccessibilityInvocation(nil), source.AccessibilityInvocations(0)...)}
}

func consumesAccessibilityInvocations(adapter any) bool {
	_, ok := adapter.(interface {
		PublishInvocations([]AccessibilityInvocation) error
	})
	return ok
}
func (p *AccessibilityInvocationPublication) capturePendingSource() AccessibilityInvocationSource {
	if !p.pending || !consumesAccessibilityInvocations(p.adapter) {
		return nil
	}
	return captureInvocationSource(p.provider)
}
