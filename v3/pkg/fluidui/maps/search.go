package maps

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"
)

// SearchState is a detached snapshot of a SearchSession.
type SearchState struct {
	Query   string
	Results []Place
	Err     error
	Loading bool
}

// SearchSession runs the latest geocoder query and exposes completed results
// through Poll. It discards stale responses, so a host can debounce freely: the
// UI typically starts a search after a short pause and calls Poll from its
// update loop instead of blocking on the network.
type SearchSession struct {
	geocoder Geocoder
	timeout  time.Duration

	mu        sync.Mutex
	query     string
	results   []Place
	err       error
	request   uint64
	completed uint64
	version   uint64
	polled    uint64
	closed    bool
	cancel    context.CancelFunc
}

// NewSearchSession creates a session around a geocoder. A nil geocoder returns
// an error for every nonempty query.
func NewSearchSession(geocoder Geocoder) *SearchSession {
	return &SearchSession{geocoder: geocoder, timeout: 15 * time.Second}
}

// Query starts a search, cancelling an earlier request. Empty input clears the
// results immediately. The method never blocks.
func (s *SearchSession) Query(query string, limit int) {
	if s == nil {
		return
	}
	query = strings.TrimSpace(query)
	if limit <= 0 {
		limit = 8
	}
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return
	}
	if s.cancel != nil {
		s.cancel()
		s.cancel = nil
	}
	s.request++
	s.query = query
	if query == "" {
		s.results, s.err = nil, nil
		s.completed = s.request
		s.version++
		s.mu.Unlock()
		return
	}
	request := s.request
	ctx, cancel := context.WithTimeout(context.Background(), s.timeout)
	s.cancel = cancel
	s.mu.Unlock()

	geocoder := s.geocoder
	go func() {
		var results []Place
		var err error
		if geocoder == nil {
			err = fmt.Errorf("no geocoder configured")
		} else {
			results, err = geocoder.Suggest(ctx, query, limit)
		}
		cancel()
		s.mu.Lock()
		defer s.mu.Unlock()
		if s.closed || request != s.request {
			return
		}
		s.results, s.err, s.completed = results, err, request
		s.cancel = nil
		s.version++
	}()
}

// Poll returns the latest completed state when it changed since the previous
// call. It is safe to call every update tick.
func (s *SearchSession) Poll() (SearchState, bool) {
	if s == nil {
		return SearchState{}, false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.version == s.polled {
		return SearchState{}, false
	}
	s.polled = s.version
	state := SearchState{
		Query: s.query, Results: append([]Place(nil), s.results...), Err: s.err,
		Loading: !s.closed && s.request > s.completed,
	}
	return state, true
}

// State returns the current snapshot without consuming a Poll notification.
func (s *SearchSession) State() SearchState {
	if s == nil {
		return SearchState{}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return SearchState{
		Query: s.query, Results: append([]Place(nil), s.results...), Err: s.err,
		Loading: !s.closed && s.request > s.completed,
	}
}

// Close cancels an in-flight query and makes the session inert.
func (s *SearchSession) Close() {
	if s == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return
	}
	s.closed = true
	if s.cancel != nil {
		s.cancel()
		s.cancel = nil
	}
	s.version++
}
