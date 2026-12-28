//go:build (freebsd || linux || netbsd) && !android

package opengl

import (
	"reflect"
	"testing"
)

type immediatePresenter struct {
	immediate bool
	intervals []int
	swaps     int
}

func (*immediatePresenter) MakeContextCurrent() error { return nil }
func (p *immediatePresenter) SwapInterval(interval int) error {
	p.intervals = append(p.intervals, interval)
	return nil
}
func (p *immediatePresenter) SwapBuffers() error       { p.swaps++; return nil }
func (p *immediatePresenter) PresentImmediately() bool { return p.immediate }

func TestResizeSwapPresentsImmediately(t *testing.T) {
	presenter := &immediatePresenter{}
	g := &Graphics{vsync: true}
	g.SetPresenter(presenter)
	if err := g.swapBuffers(); err != nil {
		t.Fatal(err)
	}
	if g.ConsumeImmediatePresent() {
		t.Fatal("ordinary swap reported as immediate")
	}
	presenter.immediate = true
	if err := g.swapBuffers(); err != nil {
		t.Fatal(err)
	}
	if !g.ConsumeImmediatePresent() || g.ConsumeImmediatePresent() {
		t.Fatal("immediate swap was not consumed exactly once")
	}
	presenter.immediate = false
	if err := g.swapBuffers(); err != nil {
		t.Fatal(err)
	}
	if g.ConsumeImmediatePresent() || presenter.swaps != 3 || !reflect.DeepEqual(presenter.intervals, []int{1, 0, 1}) {
		t.Fatalf("swap intervals %v after %d swaps", presenter.intervals, presenter.swaps)
	}
	// Vsync disabled by the application already presents immediately; nothing to report.
	g.SetVsyncEnabled(false)
	presenter.immediate = true
	if err := g.swapBuffers(); err != nil {
		t.Fatal(err)
	}
	if g.ConsumeImmediatePresent() || presenter.intervals[3] != 0 {
		t.Fatalf("vsync-off swap reported as immediate: %v", presenter.intervals)
	}
}
