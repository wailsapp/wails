package updater_test

import (
	"context"
	"errors"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/pkg/updater"
)

// changingProvider lets a test change what a provider answers between two tries.
type changingProvider struct {
	fakeProvider
	tries chan func(*fakeProvider)
}

func (p *changingProvider) Check(ctx context.Context, request updater.CheckRequest) (*updater.Release, error) {
	select {
	case change := <-p.tries:
		change(&p.fakeProvider)
	default:
	}
	return p.fakeProvider.Check(ctx, request)
}

func (p *changingProvider) Download(ctx context.Context, release *updater.Release, dst io.Writer, progress func(int64, int64)) error {
	select {
	case change := <-p.tries:
		change(&p.fakeProvider)
	default:
	}
	return p.fakeProvider.Download(ctx, release, dst, progress)
}

// Try Again starts where it went wrong: a check that failed is made again, and a download
// that failed needs no other check.
func TestUserInstall_TriesAgain(t *testing.T) {
	release := &updater.Release{Version: "2.0.0", Artifact: updater.Artifact{Filename: "app.bin", Size: 1}}
	offline := errors.New("offline")
	for _, test := range []struct {
		name              string
		provider          fakeProvider
		change            func(*fakeProvider)
		state             updater.State
		checks, downloads int
	}{
		{"after a failed check", fakeProvider{checkErr: offline}, func(p *fakeProvider) { p.rel, p.checkErr, p.body = release, nil, []byte("x") }, updater.StateReady, 2, 1},
		{"after a failed check, with nothing new", fakeProvider{checkErr: offline}, func(p *fakeProvider) { p.checkErr = nil }, updater.StateUpToDate, 2, 0},
		{"after a failed download", fakeProvider{rel: release, dlErr: offline}, func(p *fakeProvider) { p.dlErr, p.body = nil, []byte("x") }, updater.StateReady, 1, 2},
	} {
		t.Run(test.name, func(t *testing.T) {
			test.provider.name = "p"
			provider := &changingProvider{test.provider, make(chan func(*fakeProvider), 1)}
			host := &fakeHost{}
			u := newConfigured(t, host, provider)
			if err := u.CheckAndInstall(context.Background()); err == nil || !strings.Contains(err.Error(), "offline") {
				t.Fatalf("the first try: %v", err)
			}
			if u.State() != updater.StateError || host.window.closed {
				t.Fatalf("the window does not show the failure: %s, closed %v", u.State(), host.window.closed)
			}
			provider.tries <- test.change
			host.Emit(updater.EventUserInstall)
			for deadline := time.Now().Add(10 * time.Second); u.State() != test.state; time.Sleep(time.Millisecond) {
				if time.Now().After(deadline) {
					t.Fatalf("got to %s, want %s", u.State(), test.state)
				}
			}
			if provider.calls != test.checks || provider.downloads != test.downloads {
				t.Errorf("%d checks and %d downloads, want %d and %d", provider.calls, provider.downloads, test.checks, test.downloads)
			}
		})
	}
}
