//go:build linux && !android

package systemprefs

import (
	"context"
	"fmt"
	"image/color"
	"sync"
	"sync/atomic"
	"time"

	"github.com/godbus/dbus/v5"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// colorSchemeReported remembers that the portal has given a scheme of its own. Until
// then "no preference" says nothing, and the application's theme stands. After that it
// is a person turning dark mode off, which is what GNOME's Light reports.
var colorSchemeReported atomic.Bool

const (
	portalName      = "org.freedesktop.portal.Desktop"
	portalPath      = "/org/freedesktop/portal/desktop"
	portalInterface = "org.freedesktop.portal.Settings"
)

// All windows share a session bus connection and a single portal subscription.
var session sessionBus

type sessionBus struct {
	sync.Mutex
	conn    *dbus.Conn
	changed chan struct{}
}

func (s *sessionBus) connect() (*dbus.Conn, error) {
	s.Lock()
	defer s.Unlock()
	if s.conn != nil && s.conn.Connected() {
		return s.conn, nil
	}
	conn, err := dbus.ConnectSessionBus()
	if err != nil {
		return nil, err
	}
	s.reset()
	s.conn = conn
	return conn, nil
}

// drop forgets a connection that the bus has closed, for the next read to replace.
func (s *sessionBus) drop(conn *dbus.Conn) {
	s.Lock()
	defer s.Unlock()
	if s.conn == conn {
		s.reset()
		s.conn = nil
	}
	_ = conn.Close()
}

func read() (fluidui.SystemPreferences, error) {
	p := fluidui.SystemPreferences{Locale: environmentLocale()}
	if p.Locale != "" {
		p.Known |= fluidui.PreferenceLocale
	}
	conn, err := session.connect()
	if err != nil {
		return p, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()
	var settings map[string]map[string]dbus.Variant
	err = conn.Object(portalName, portalPath).CallWithContext(ctx,
		portalInterface+".ReadAll", 0, []string{"org.freedesktop.appearance", "org.gnome.desktop.interface", "org.gnome.desktop.a11y.interface"}).Store(&settings)
	if err != nil {
		if !conn.Connected() {
			session.drop(conn)
		}
		return p, fmt.Errorf("read settings portal: %w", err)
	}
	applyPortal(&p, settings)
	return p, nil
}

func applyPortal(p *fluidui.SystemPreferences, all map[string]map[string]dbus.Variant) {
	appearance := all["org.freedesktop.appearance"]
	if v, ok := appearance["color-scheme"].Value().(uint32); ok {
		if v != 0 {
			colorSchemeReported.Store(true)
		}
		if colorSchemeReported.Load() {
			p.Dark = v == 1
			p.Known |= fluidui.PreferenceColorScheme
		}
	}
	if v, ok := appearance["contrast"].Value().(uint32); ok {
		p.HighContrast = v == 1
		p.Known |= fluidui.PreferenceHighContrast
	}
	if v, ok := appearance["reduced-motion"].Value().(uint32); ok {
		p.ReducedMotion = v == 1
		p.Known |= fluidui.PreferenceReducedMotion
	}
	if values, ok := appearance["accent-color"].Value().([]interface{}); ok && len(values) == 3 {
		var channels [3]uint8
		valid := true
		for i, v := range values {
			n, ok := v.(float64)
			if !ok || n < 0 || n > 1 {
				valid = false
				break
			}
			channels[i] = uint8(n*255 + .5)
		}
		if valid {
			p.Accent = color.NRGBA{channels[0], channels[1], channels[2], 255}
			p.Known |= fluidui.PreferenceAccent
		}
	}
	desktop := all["org.gnome.desktop.interface"]
	if v, ok := desktop["enable-animations"].Value().(bool); ok && p.Known&fluidui.PreferenceReducedMotion == 0 {
		p.ReducedMotion = !v
		p.Known |= fluidui.PreferenceReducedMotion
	}
	if v, ok := desktop["text-scaling-factor"].Value().(float64); ok && v >= .5 && v <= 4 {
		p.TextScale = v
		p.Known |= fluidui.PreferenceTextScale
	}
	if v, ok := desktop["clock-format"].Value().(string); ok {
		p.Hour24 = v == "24h"
		p.Known |= fluidui.PreferenceHourCycle
	}
	if v, ok := all["org.gnome.desktop.a11y.interface"]["high-contrast"].Value().(bool); ok && p.Known&fluidui.PreferenceHighContrast == 0 {
		p.HighContrast = v
		p.Known |= fluidui.PreferenceHighContrast
	}
}

// Changes returns a channel closed on the next settings change or disconnect.
// A nil channel means the caller should poll. Closing a shared channel wakes all
// windows without keeping a reference to any window after it closes.
func Changes() <-chan struct{} {
	conn, err := session.connect()
	if err != nil {
		return nil
	}
	return session.changes(conn)
}

func (s *sessionBus) changes(conn *dbus.Conn) <-chan struct{} {
	s.Lock()
	defer s.Unlock()
	if conn != s.conn || !conn.Connected() {
		return nil
	}
	if s.changed != nil {
		return s.changed
	}
	signals := make(chan *dbus.Signal, 8)
	conn.Signal(signals)
	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()
	if err := conn.AddMatchSignalContext(ctx, dbus.WithMatchSender(portalName),
		dbus.WithMatchObjectPath(portalPath), dbus.WithMatchInterface(portalInterface),
		dbus.WithMatchMember("SettingChanged")); err != nil {
		conn.RemoveSignal(signals)
		return nil
	}
	s.changed = make(chan struct{})
	go s.listen(conn, signals)
	return s.changed
}

func (s *sessionBus) listen(conn *dbus.Conn, signals <-chan *dbus.Signal) {
	for signal := range signals {
		if signal.Name != portalInterface+".SettingChanged" || len(signal.Body) == 0 {
			continue
		}
		switch signal.Body[0] {
		case "org.freedesktop.appearance", "org.gnome.desktop.interface", "org.gnome.desktop.a11y.interface":
			s.Lock()
			if s.conn == conn {
				s.reset()
				s.changed = make(chan struct{})
			}
			s.Unlock()
		}
	}
	s.Lock()
	if s.conn == conn {
		s.reset()
	}
	s.Unlock()
}

// reset wakes readers of the old snapshot. The caller holds the session lock.
func (s *sessionBus) reset() {
	if s.changed != nil {
		close(s.changed)
		s.changed = nil
	}
}
