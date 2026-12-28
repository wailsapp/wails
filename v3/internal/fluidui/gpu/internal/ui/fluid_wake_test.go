package ui

import (
	"testing"
	"time"
)

func TestSleepUnlessWokenEndsEarlyWhenWoken(t *testing.T) {
	for len(frameWake) > 0 {
		<-frameWake
	}
	start := time.Now()
	if sleepUnlessWoken(20 * time.Millisecond) {
		t.Fatal("woken without a wake-up")
	}
	if time.Since(start) < 15*time.Millisecond {
		t.Fatal("slept less than asked")
	}
	// a wake-up that came before the sleep ends it at once, and is used up
	WakeFrame()
	WakeFrame()
	start = time.Now()
	if !sleepUnlessWoken(time.Second) || time.Since(start) > 100*time.Millisecond {
		t.Fatal("a wake-up before the sleep did not end it")
	}
	if sleepUnlessWoken(5 * time.Millisecond) {
		t.Fatal("one wake-up woke two sleeps")
	}
	// one that comes meanwhile
	go func() {
		time.Sleep(10 * time.Millisecond)
		WakeFrame()
	}()
	start = time.Now()
	if !sleepUnlessWoken(time.Second) || time.Since(start) > 500*time.Millisecond {
		t.Fatal("a wake-up during the sleep did not end it")
	}
}

func TestFrameEventWaitModes(t *testing.T) {
	defer SetFrameEventWait(0)
	SetFrameEventWait(-1)
	if frameEventWait() != -1 {
		t.Fatal("indefinite wait was lost")
	}
	SetFrameEventWait(0)
	if frameEventWait() != 0 {
		t.Fatal("active frame should poll")
	}
	SetFrameEventWait(time.Second)
	if d := frameEventWait(); d <= 0 || d > time.Second {
		t.Fatalf("invalid deadline %v", d)
	}
	eventWait.Lock()
	eventWait.until = time.Now().Add(-time.Second)
	eventWait.Unlock()
	if frameEventWait() != 0 {
		t.Fatal("expired deadline waited again")
	}
}
