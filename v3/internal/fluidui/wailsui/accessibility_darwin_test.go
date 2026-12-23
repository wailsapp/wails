//go:build darwin && !ios

package wailsui

import (
	"errors"
	"reflect"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

type bridgeStub struct {
	calls    *[]string
	accepted int
	err      error
}

func (b bridgeStub) DrainActions(fluidui.AccessibilityProvider) int {
	*b.calls = append(*b.calls, "drain")
	return b.accepted
}
func (b bridgeStub) Publish(nodes []fluidui.AccessibilityNode) error {
	*b.calls = append(*b.calls, "publish")
	if len(nodes) != 1 {
		panic("snapshot missing")
	}
	return b.err
}

type providerStub struct{ calls *[]string }

func (p providerStub) AccessibilityTree() []fluidui.AccessibilityNode {
	*p.calls = append(*p.calls, "snapshot")
	return []fluidui.AccessibilityNode{{ID: 1}}
}
func (providerStub) PerformAccessibilityAction(fluidui.AccessibilityID, fluidui.AccessibilityAction) bool {
	return true
}

type gameStub struct {
	calls *[]string
	err   error
}

func (g *gameStub) Update() error            { *g.calls = append(*g.calls, "update"); return g.err }
func (*gameStub) Draw(*gpu.Image)            {}
func (*gameStub) Layout(w, h int) (int, int) { return w, h }
func (g *gameStub) Invalidate()              { *g.calls = append(*g.calls, "invalidate") }

type fractionalGame struct {
	*gameStub
	drawn bool
}

func (*fractionalGame) LayoutF(w, h float64) (float64, float64) { return w, h }
func (g *fractionalGame) DrawFinalScreen(gpu.FinalScreen, *gpu.Image, gpu.GeoM) {
	g.drawn = true
}

func TestAccessibilityUpdateOrderAndErrors(t *testing.T) {
	failure := errors.New("failure")
	for _, tc := range []struct {
		name                  string
		accepted              int
		updateErr, publishErr error
		want                  []string
	}{
		{"action", 1, nil, nil, []string{"drain", "invalidate", "update", "snapshot", "dispatch", "publish"}},
		{"idle", 0, nil, nil, []string{"drain", "update", "snapshot", "dispatch", "publish"}},
		{"update error", 0, failure, nil, []string{"drain", "update"}},
		{"publish error", 0, nil, failure, []string{"drain", "update", "snapshot", "dispatch", "publish"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var calls []string
			g := &accessibleGame{Game: &gameStub{&calls, tc.updateErr}, bridge: bridgeStub{&calls, tc.accepted, tc.publishErr}, provider: providerStub{&calls}, dispatch: func(f func()) { calls = append(calls, "dispatch"); f() }}
			err := g.Update()

			wantErr := tc.updateErr
			if wantErr == nil {
				wantErr = tc.publishErr
			}
			if !errors.Is(err, wantErr) {
				t.Fatalf("error=%v want=%v", err, wantErr)
			}
			if !reflect.DeepEqual(calls, tc.want) {
				t.Fatalf("calls=%v want=%v", calls, tc.want)
			}
		})
	}
}
func TestAccessibilityPreservesPresentationAndOptOut(t *testing.T) {
	var calls []string
	plain := &gameStub{calls: &calls}
	untouched, close, err := attachAccessibility(plain, nil, nil)
	if err != nil || untouched != plain || close() != nil {
		t.Fatal("opt-out touched host")
	}
	g := &accessibleGame{Game: plain}
	if w, h := g.LayoutF(12.5, 20.75); w != 12 || h != 20 {
		t.Fatal(w, h)
	}
	fractional := &fractionalGame{gameStub: plain}
	g.Game = fractional
	if w, h := g.LayoutF(12.5, 20.75); w != 12.5 || h != 20.75 {
		t.Fatal(w, h)
	}
	g.DrawFinalScreen(nil, nil, gpu.GeoM{})
	if !fractional.drawn {
		t.Fatal("Retina final presentation not forwarded")
	}
}
