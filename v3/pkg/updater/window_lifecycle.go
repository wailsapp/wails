package updater

import (
	"context"
	"errors"
)

// User-action event names emitted by the default window and any custom
// template that follows the same contract. The Updater listens to these to
// drive the flow without ever calling into the window directly.
const (
	EventWindowReady = "wails:updater:window:ready"
	EventUserInstall = "wails:updater:user:install"
	EventUserSkip    = "wails:updater:user:skip"
	EventUserRemind  = "wails:updater:user:remind"
	EventUserCancel  = "wails:updater:user:cancel"
	EventUserRestart = "wails:updater:user:restart"
)

// windowSession captures the window the Updater opened for the current
// CheckAndInstall flow, plus all the event-subscription cancel funcs that
// need to be invoked when the session ends.
type windowSession struct {
	mode    windowMode
	ownPage bool // the updater's own page, which starts with "Checking for Updates…"
	native  bool // drawn by the host, without a page that says when it is ready
	late    bool // a page in place of a native window, which has missed what came before
	handle  WindowHandle
	cancel  []func()
}

// raise brings the window to the front. It returns false if there is none any more: the
// updater does not hear of a click on the title bar that closed it. Windows of the
// application's own are not touched.
func (s *windowSession) raise() bool {
	if s == nil {
		return false
	}
	window, ok := s.handle.(interface{ BringToFront() bool })
	return !ok || s.mode != windowModeBuiltin || window.BringToFront()
}

func (s *windowSession) close() {
	if s == nil {
		return
	}
	for _, c := range s.cancel {
		if c != nil {
			c()
		}
	}
	s.cancel = nil
	if s.handle != nil {
		s.handle.Close()
		s.handle = nil
	}
}

// openSession opens (or attaches to) a window for the current flow and
// wires up the user-action listeners. The returned session must be Closed
// when the flow ends (success, error, or user dismiss).
func (u *Updater) openSession(ctx context.Context) *windowSession {
	u.mu.RLock()
	cfg := u.cfg
	u.mu.RUnlock()
	if cfg == nil {
		return &windowSession{mode: windowModeNone}
	}

	mode, bw, byo := classifyWindowOption(cfg.Window)
	sess := &windowSession{mode: mode}

	switch mode {
	case windowModeNone:
		// No window. Listeners still wire up so user-action events fired
		// from a custom-built UI continue to work.
	case windowModeBYO:
		sess.handle = byo
		// User-managed window — we don't show/hide it. We do load the same
		// default HTML so the bindings work out of the box, but only when
		// the user has not already populated it themselves. We can't detect
		// that, so we leave the contents alone.
	case windowModeBuiltin:
		opts := composeWindowOptions(bw)
		if s := u.State(); s.inDownload() {
			opts.Width, opts.Height = windowSize(s) // on Linux, a new size right after opening can get lost
		}
		sess.ownPage = bw == nil || bw.HTML == ""
		// HTML and CSS of the application's own are for the page.
		if host, ok := u.host.(nativeWindowHost); ok && (bw == nil || bw.HTML == "" && bw.CSS == "") {
			sess.handle = host.OpenNativeWindow(opts, func() { u.openPageInstead(sess, bw) })
		}
		sess.native = sess.handle != nil
		if !sess.native {
			opts.InitialHTML = composeHTML(bw)
			sess.handle = u.host.OpenWindow(opts)
		}
	}

	sess.cancel = append(sess.cancel,
		u.host.OnEvent(EventUserInstall, func(any) {
			go func() { _ = u.install(ctx) }()
		}),
		u.host.OnEvent(EventUserCancel, func(any) {
			u.closeWindow()
		}),
		u.host.OnEvent(EventUserSkip, func(any) {
			u.handleSkip()
		}),
		u.host.OnEvent(EventUserRemind, func(any) {
			u.closeWindow()
		}),
		u.host.OnEvent(EventUserRestart, func(any) {
			go func() { _ = u.Restart(ctx) }()
		}),
		// The default window template fires updater:window:ready on load to
		// rehydrate from current state — e.g. when a periodic-check timer
		// already advanced the flow before the window opened. Re-emit the
		// state-appropriate lifecycle event so the same handlers that drive
		// live updates also drive initial paint.
		u.host.OnEvent(EventWindowReady, func(any) {
			u.replayStateSnapshot()
		}),
	)
	return sess
}

// nativeWindowHost is a Host that can show the built-in window without a web
// page. OpenNativeWindow returns nil when it cannot, and the page is opened. If it
// turns out later that the window cannot be drawn, the host calls instead, which
// opens the page then. It waits for OpenNativeWindow to return.
type nativeWindowHost interface {
	OpenNativeWindow(opts WindowOptions, instead func()) WindowHandle
}

// openPageInstead gives a session whose native window could not be drawn the page, at the
// size that the window has by now, unless the session is over.
func (u *Updater) openPageInstead(sess *windowSession, bw *BuiltinWindow) {
	u.sessMu.Lock()
	defer u.sessMu.Unlock()
	if u.session != sess {
		return
	}
	opts := composeWindowOptions(bw)
	if s := u.State(); s != StateIdle && s != StateChecking {
		opts.Width, opts.Height = windowSize(s)
	}
	opts.InitialHTML = composeHTML(bw)
	sess.native, sess.late = false, true
	sess.handle = u.host.OpenWindow(opts)
}

// install is what Install Update and Try Again do. A check that failed left
// nothing to install, so trying again starts with the check. A second click does
// nothing while the first is at work.
func (u *Updater) install(ctx context.Context) error {
	if !u.tryMu.TryLock() {
		return ErrDownloadInProgress
	}
	defer u.tryMu.Unlock()
	err := u.DownloadAndInstall(ctx)
	if !errors.Is(err, ErrNoPendingRelease) {
		return err
	}
	if rel, err := u.Check(ctx); err != nil || rel == nil {
		return err
	}
	return u.DownloadAndInstall(ctx)
}

// replayStateSnapshot re-emits the lifecycle event corresponding to the
// current state. The default window subscribes to these events for normal
// updates; replaying the latest one whenever the window asks for a snapshot
// is enough for it to render correctly on (re)open.
//
// EventMeta is emitted first so the page has the host-side context
// (currentVersion, skipped version) before the state-specific event lands —
// the default template's renderSubtitle uses currentVersion to draw the
// "from" version in the Update Available pill and the "v1.2.3 · This is
// the latest version" pill in the Up-to-Date state.
func (u *Updater) replayStateSnapshot() {
	u.mu.RLock()
	state := u.state
	release := u.pending
	if state.inDownload() {
		release = u.underway
	}
	currentVersion := ""
	if u.cfg != nil {
		currentVersion = u.cfg.CurrentVersion
	}
	skipped := u.skipped
	failure := u.failure
	u.mu.RUnlock()

	u.host.Emit(EventMeta, Meta{
		CurrentVersion: currentVersion,
		SkippedVersion: skipped,
	})

	switch state {
	case StateChecking:
		// The own page knows. It would take this for another check, and wait for that one's
		// result if the check has ended by now.
		u.sessMu.Lock()
		known := u.session != nil && u.session.ownPage
		u.sessMu.Unlock()
		if !known {
			u.host.Emit(EventCheckStarted)
		}
	case StateAvailable:
		u.host.Emit(EventUpdateAvailable, release)
	case StateDownloading:
		u.host.Emit(EventDownloadStarted, release)
	case StateVerifying:
		u.host.Emit(EventVerifying, release)
	case StateInstalling:
		u.host.Emit(EventInstalling, release)
	case StateReady:
		u.host.Emit(EventUpdateReady, release)
	case StateUpToDate:
		u.host.Emit(EventNoUpdate)
	case StateError:
		// The other windows were there when it happened.
		u.sessMu.Lock()
		late := u.session != nil && u.session.late
		u.sessMu.Unlock()
		if late {
			u.host.Emit(EventError, failure)
		}
	}
	// StateIdle / StateUnconfigured: nothing useful to replay.
}

func (u *Updater) closeWindow() {
	u.sessMu.Lock()
	sess := u.session
	u.session = nil
	u.sessMu.Unlock()
	sess.close()
}

func (u *Updater) handleSkip() {
	u.mu.Lock()
	if u.cfg != nil && u.pending != nil {
		u.skipped = u.pending.Version
	}
	u.mu.Unlock()
	u.closeWindow()
}

// SkipVersion records the supplied version as skipped — subsequent Checks
// will treat that version as "no update." Used by the default window's Skip
// This Version button and by callers driving headless flows.
func (u *Updater) SkipVersion(v string) {
	u.mu.Lock()
	defer u.mu.Unlock()
	u.skipped = v
}

// SkippedVersion returns the currently-skipped version, if any.
func (u *Updater) SkippedVersion() string {
	u.mu.RLock()
	defer u.mu.RUnlock()
	return u.skipped
}

// shouldSkip returns whether the supplied release should be ignored because
// its version has been marked skipped.
func (u *Updater) shouldSkip(version string) bool {
	if version == "" {
		return false
	}
	u.mu.RLock()
	defer u.mu.RUnlock()
	return u.skipped != "" && u.skipped == version
}
