package maps

import (
	"context"
	"errors"
	"testing"
	"time"
)

type delayedGeocoder struct {
	delay time.Duration
	calls chan string
}

func (g *delayedGeocoder) Suggest(ctx context.Context, query string, _ int) ([]Place, error) {
	if g.calls != nil {
		g.calls <- query
	}
	select {
	case <-time.After(g.delay):
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	if query == "fail" {
		return nil, errors.New("geocoder failed")
	}
	return []Place{{ID: query, Name: query, Label: query, LatLng: LatLng{1, 2}}}, nil
}

func pollSearch(t *testing.T, session *SearchSession, want string) SearchState {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if state, ok := session.Poll(); ok && state.Query == want && !state.Loading {
			return state
		}
		time.Sleep(2 * time.Millisecond)
	}
	t.Fatalf("search %q did not complete", want)
	return SearchState{}
}

func TestSearchSessionCompletes(t *testing.T) {
	session := NewSearchSession(&delayedGeocoder{delay: 5 * time.Millisecond})
	defer session.Close()
	session.Query("paris", 3)
	state := pollSearch(t, session, "paris")
	if len(state.Results) != 1 || state.Results[0].Name != "paris" || state.Err != nil {
		t.Fatalf("state = %+v", state)
	}
	if state, ok := session.Poll(); ok || state.Query != "" {
		t.Fatalf("poll repeated state: %+v, %t", state, ok)
	}
}

func TestSearchSessionError(t *testing.T) {
	session := NewSearchSession(&delayedGeocoder{delay: time.Millisecond})
	defer session.Close()
	session.Query("fail", 3)
	state := pollSearch(t, session, "fail")
	if state.Err == nil {
		t.Fatal("expected an error")
	}
}

func TestSearchSessionClearsEmptyQuery(t *testing.T) {
	session := NewSearchSession(&delayedGeocoder{delay: time.Millisecond})
	defer session.Close()
	session.Query("paris", 3)
	pollSearch(t, session, "paris")
	session.Query("   ", 3)
	state, ok := session.Poll()
	if !ok || state.Query != "" || len(state.Results) != 0 || state.Loading {
		t.Fatalf("cleared state = %+v, %t", state, ok)
	}
}

func TestSearchSessionLatestWins(t *testing.T) {
	geocoder := &delayedGeocoder{delay: 40 * time.Millisecond}
	session := NewSearchSession(geocoder)
	defer session.Close()
	session.Query("slow", 3)
	time.Sleep(5 * time.Millisecond)
	session.Query("fast", 3)
	// The first request is cancelled, so only the second should be delivered.
	state := pollSearch(t, session, "fast")
	if len(state.Results) != 1 || state.Results[0].Name != "fast" {
		t.Fatalf("final state = %+v", state)
	}
}

func TestSearchSessionClosed(t *testing.T) {
	session := NewSearchSession(&delayedGeocoder{delay: time.Millisecond})
	session.Query("paris", 3)
	session.Close()
	if _, ok := session.Poll(); !ok {
		// Close increments the version; the snapshot is still allowed.
		t.Log("close did not produce a snapshot")
	}
	session.Query("again", 3)
	if state := session.State(); state.Query != "paris" || state.Loading {
		t.Fatalf("closed session accepted a query: %+v", state)
	}
}
