//go:build windows || (darwin && !ios)

package textinput

import "testing"

func TestHostedSessionReusesChannelWithoutResettingNativePreedit(t *testing.T) {
	events := &textInputEvents{tick: func() int64 { return 1 }}
	var lease hostedTextSession
	begins, ends := 0, 0
	begin := func() func() { begins++; return func() { ends++ } }
	first, _ := events.start()
	firstEnd := lease.bind(first, begin)
	events.send(textInputState{Text: "日本", CommitKind: commitNone})
	again, _ := events.start()
	lease.bind(again, begin)
	if first != again || begins != 1 || ends != 0 {
		t.Fatal("repeated Start reset native composition lease")
	}
	select {
	case state := <-first:
		if state.Text != "日本" {
			t.Fatal("preedit changed")
		}
	default:
		t.Fatal("preedit lost")
	}
	endHostedSession(events, first, firstEnd)
	second, _ := events.start()
	secondEnd := lease.bind(second, begin)
	endHostedSession(events, first, firstEnd)
	if !events.isOpen() || events.ch != second {
		t.Fatal("obsolete end closed newer event session")
	}
	endHostedSession(events, second, secondEnd)
	if events.isOpen() {
		t.Fatal("current event session did not close")
	}
}

func TestHostedCaretCountsUTF16WithoutPublishingText(t *testing.T) {
	for text, want := range map[string]int{"": 0, "FluidUI": 7, "a🦊界": 4, "e\u0301": 2} {
		if got := hostedCaretUTF16(text); got != want {
			t.Errorf("UTF16 offset for %q = %d, want %d", text, got, want)
		}
	}
}

func TestHostedCommitWithoutNextSessionClearsNativeLease(t *testing.T) {
	events := &textInputEvents{tick: func() int64 { return 1 }}
	var lease hostedTextSession
	active := false
	channel, _ := events.start()
	lease.bind(channel, func() func() { active = true; return func() { active = false } })
	ended := commitHostedText(events, "日本")
	lease.endIfChannel(ended)
	if active || events.isOpen() {
		t.Fatal("commit retained native selection without a replacement session")
	}
	state := <-channel
	if state.Text != "日本" || state.CommitKind != commitRegular {
		t.Fatal("commit event lost")
	}
	if _, open := <-channel; open {
		t.Fatal("committed channel still open")
	}
	// A queued callback for an older channel must not clear a new channel's lease.
	newChannel, _ := events.start()
	lease.bind(newChannel, func() func() { active = true; return func() { active = false } })
	lease.endIfChannel(ended)
	if !active {
		t.Fatal("old commit cleared replacement native lease")
	}
}
