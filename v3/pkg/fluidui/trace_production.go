//go:build production

package fluidui

// A production build records nothing. These empty methods take the place of
// trace_dev.go, so the hooks compile away and viewtrace is not linked.

type uiTrace struct{}

func recordProperty(string, bool) propertyTrace { return nil }

func (*uiTrace) nameEvents(string, func(Event) (EventName, bool)) {}
func (*uiTrace) attached()                                        {}
func (*uiTrace) begin(*UI, Event) uint64                          { return 0 }
func (*uiTrace) end(uint64)                                       {}
func (*uiTrace) current() uint64                                  { return 0 }
func (*uiTrace) applied(_, _, _ string, _ uint64, _ bool)         {}
func (*uiTrace) sourceName() string                               { return "" }

func runRecorded(_ queuedAction, run func() error) error { return run() }
