package fluidui

import "testing"

type borrowedInvocationJournal struct {
	id     uint64
	events []AccessibilityInvocation
}

func (s *borrowedInvocationJournal) AccessibilityInvocationSourceID() uint64 { return s.id }
func (s *borrowedInvocationJournal) AccessibilityInvocations(uint64) []AccessibilityInvocation {
	return s.events
}

func TestInvocationCaptureDetachesBorrowedProviderStorage(t *testing.T) {
	source := &borrowedInvocationJournal{id: 19, events: []AccessibilityInvocation{{Sequence: 4, ID: 100}, {Sequence: 5, ID: 200}}}
	captured := captureInvocationSource(source).(AccessibilityInvocationSource)
	source.id = 20
	source.events[0].ID = 300
	source.events[1].Sequence = 6
	events := captured.AccessibilityInvocations(4)
	if captured.AccessibilityInvocationSourceID() != 19 || len(events) != 1 || events[0].Sequence != 5 || events[0].ID != 200 {
		t.Fatal("native batch retained mutable provider storage", events)
	}
	if first := captured.AccessibilityInvocations(0)[0]; first.ID != 100 {
		t.Fatal("first record changed", first)
	}
}

type unreadInvocationProvider struct {
	*UI
	t *testing.T
}

func (p *unreadInvocationProvider) AccessibilityInvocationSourceID() uint64 {
	p.t.Fatal("unsupported adapter read source identity")
	return 0
}
func (p *unreadInvocationProvider) AccessibilityInvocations(uint64) []AccessibilityInvocation {
	p.t.Fatal("unsupported adapter read journal")
	return nil
}

type publicationSink struct {
	source, sequence uint64
	events           []AccessibilityInvocation
}

func (s *publicationSink) AccessibilityInvocationCursor() (uint64, uint64) {
	return s.source, s.sequence
}
func (s *publicationSink) BindAccessibilityInvocations(id, sequence uint64) error {
	s.source, s.sequence = id, sequence
	return nil
}
func (s *publicationSink) PublishInvocations(items []AccessibilityInvocation) error {
	s.events = append(s.events, items...)
	if len(items) > 0 {
		s.sequence = items[len(items)-1].Sequence
	}
	return nil
}
func TestUnsupportedInvocationAdapterSkipsNewSourceAndFlushesPriorSink(t *testing.T) {
	for _, phase := range []string{"begin", "publish"} {
		t.Run(phase, func(t *testing.T) {
			unread := &unreadInvocationProvider{UI: NewUI(), t: t}
			var publication AccessibilityInvocationPublication
			if err := publication.Begin(unread, struct{}{}); err != nil {
				t.Fatal(err)
			}
			if err := publication.Publish(unread, struct{}{}); err != nil {
				t.Fatal(err)
			}
			old := NewUI()
			button := &Widget{ID: "run", Kind: ButtonKind}
			if err := old.Add(button); err != nil {
				t.Fatal(err)
			}
			id := old.AccessibilityTree()[0].ID
			sink := &publicationSink{}
			if err := publication.Begin(old, sink); err != nil {
				t.Fatal(err)
			}
			if !old.PerformAccessibilityAction(id, AccessibilityActivate) {
				t.Fatal("activation rejected")
			}
			var err error
			if phase == "begin" {
				err = publication.Begin(unread, struct{}{})
			} else {
				err = publication.Publish(unread, struct{}{})
			}
			if err != nil {
				t.Fatal(err)
			}
			if len(sink.events) != 1 || sink.events[0].ID != id {
				t.Fatal("prior supported completion lost", sink.events)
			}
			if publication.provider != nil || publication.pending {
				t.Fatal("unsupported producer retained")
			}
		})
	}
}
