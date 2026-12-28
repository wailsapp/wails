package fluidui

import (
	"errors"
	"image"
	"testing"
	"time"
)

// Hold worker completion independently from UI steps, so a missing pending
// declaration cannot accidentally pass because a fast provider already finished.
type heldPDFProvider struct {
	renders chan chan error
	fits    chan chan error
	stop    chan struct{}
}

func newHeldPDFProvider(t *testing.T) *heldPDFProvider {
	t.Helper()
	p := &heldPDFProvider{make(chan chan error, 8), make(chan chan error, 8), make(chan struct{})}
	t.Cleanup(func() { close(p.stop) })
	return p
}

func (*heldPDFProvider) PageCount() int { return 2 }

func (p *heldPDFProvider) wait(requests chan chan error) error {
	reply := make(chan error, 1)
	requests <- reply
	select {
	case err := <-reply:
		return err
	case <-p.stop:
		return errors.New("test finished")
	}
}

func (p *heldPDFProvider) PageSize(int) (float64, float64, error) {
	return 100, 200, p.wait(p.fits)
}

func (p *heldPDFProvider) RenderPage(int, float64) (image.Image, error) {
	return image.NewRGBA(image.Rect(0, 0, 2, 4)), p.wait(p.renders)
}

func pdfRequest(t *testing.T, requests chan chan error) chan error {
	t.Helper()
	select {
	case reply := <-requests:
		return reply
	case <-time.After(2 * time.Second):
		t.Fatal("PDF worker did not start")
		return nil
	}
}

func finishPDFRequest(t *testing.T, p *PDFViewer, reply chan error, err error) {
	t.Helper()
	reply <- err
	deadline := time.Now().Add(2 * time.Second)
	for len(p.results) == 0 {
		if time.Now().After(deadline) {
			t.Fatal("PDF worker did not publish its result")
		}
		time.Sleep(time.Millisecond)
	}
	if !p.root.OnStepPending() {
		t.Fatal("unconsumed PDF result must keep UI updates pending")
	}
	p.root.OnStep(nil, p.root)
}

func TestPDFPendingUntilPageCompletion(t *testing.T) {
	for _, failure := range []bool{false, true} {
		name := "success"
		var renderErr error
		if failure {
			name = "error"
			renderErr = errors.New("render failed")
		}
		t.Run(name, func(t *testing.T) {
			provider := newHeldPDFProvider(t)
			p := NewPDFViewer("pdf", PDFViewerProps{Provider: provider})
			reply := pdfRequest(t, provider.renders)
			p.root.OnStep(nil, p.root) // consume construction dirtiness
			if !p.root.OnStepPending() {
				t.Fatal("blocked page render must remain pending")
			}
			finishPDFRequest(t, p, reply, renderErr)
			if p.root.OnStepPending() {
				t.Fatal("completed page keeps an idle viewer awake")
			}
			if !errors.Is(p.err, renderErr) {
				t.Fatalf("render error = %v, want %v", p.err, renderErr)
			}
			p.SetZoom(2)
			if !p.root.OnStepPending() {
				t.Fatal("zoom change must resume updates")
			}
			finishPDFRequest(t, p, pdfRequest(t, provider.renders), nil)
			p.SetPage(1)
			if !p.root.OnStepPending() {
				t.Fatal("page change must resume updates")
			}
			finishPDFRequest(t, p, pdfRequest(t, provider.renders), nil)
			if p.root.OnStepPending() || p.Page() != 1 || p.Zoom() != 2 {
				t.Fatal("page/zoom update did not settle")
			}
		})
	}
}

func TestPDFPendingUntilSupersededFitsComplete(t *testing.T) {
	provider := newHeldPDFProvider(t)
	p := NewPDFViewer("pdf", PDFViewerProps{Provider: provider})
	finishPDFRequest(t, p, pdfRequest(t, provider.renders), nil)
	p.surface.Bounds = Rect{W: 136, H: 300} // fit reuses the cached 100-point page
	p.FitWidth()
	old := pdfRequest(t, provider.fits)
	p.FitWidth()
	latest := pdfRequest(t, provider.fits)
	if !p.root.OnStepPending() {
		t.Fatal("fit geometry in flight must remain pending even with a cached page")
	}
	finishPDFRequest(t, p, latest, nil)
	if !p.root.OnStepPending() {
		t.Fatal("superseded worker result still needs draining")
	}
	finishPDFRequest(t, p, old, errors.New("obsolete fit"))
	if p.root.OnStepPending() || p.err != nil {
		t.Fatal("obsolete fit did not settle without replacing current state")
	}
	p.FitWidth()
	finishPDFRequest(t, p, pdfRequest(t, provider.fits), errors.New("fit failed"))
	if p.root.OnStepPending() || p.err == nil {
		t.Fatal("failed fit must report its error and settle")
	}
}

func TestPDFPendingFitWaitsForLayout(t *testing.T) {
	provider := newHeldPDFProvider(t)
	p := NewPDFViewer("pdf", PDFViewerProps{Provider: provider, FitWidth: true})
	p.surface.Bounds = Rect{}
	finishPDFRequest(t, p, pdfRequest(t, provider.renders), nil)
	if p.root.OnStepPending() {
		t.Fatal("fit with no viewport must wait for layout, not poll")
	}
	p.surface.Bounds = Rect{W: 136, H: 300}
	if !p.root.OnStepPending() {
		t.Fatal("layout must make the deferred fit runnable")
	}
	p.root.OnStep(nil, p.root)
	finishPDFRequest(t, p, pdfRequest(t, provider.fits), nil)
	if p.root.OnStepPending() {
		t.Fatal("fitted viewer did not settle")
	}

	empty := NewPDFViewer("empty", PDFViewerProps{FitWidth: true})
	empty.surface.Bounds = Rect{W: 136, H: 300}
	empty.root.OnStep(nil, empty.root)
	if empty.root.OnStepPending() {
		t.Fatal("viewer without a provider must not poll forever")
	}
}

// TestPDFRailThumbnailsEveryPageItShows holds that the rail has a thumbnail
// for each page it shows, not only for pages that have been opened, and that
// a viewer nobody can see renders none.
func TestPDFRailThumbnailsEveryPageItShows(t *testing.T) {
	provider := newHeldPDFProvider(t)
	p := NewPDFViewer("pdf", PDFViewerProps{Provider: provider})
	finishPDFRequest(t, p, pdfRequest(t, provider.renders), nil)
	p.rail.Bounds = Rect{W: pdfRailWidth, H: 300}
	p.root.OnStep(nil, p.root)
	if p.thumbBusy || p.root.OnStepPending() {
		t.Fatal("a rail that was never drawn asked for thumbnails")
	}
	r, err := newTestRenderer(400, 400, 1, NeutralLight())
	if err != nil {
		t.Fatal(err)
	}
	p.paintRail(r, p.rail.Bounds)
	for page := 0; page < 2; page++ {
		p.root.OnStep(nil, p.root)
		if !p.thumbBusy {
			t.Fatalf("page %d: no thumbnail was asked for", page+1)
		}
		finishPDFRequest(t, p, pdfRequest(t, provider.renders), nil)
		if p.thumbs[page] == nil {
			t.Fatalf("page %d has no thumbnail", page+1)
		}
	}
	p.root.OnStep(nil, p.root)
	if p.thumbBusy || p.root.OnStepPending() {
		t.Fatal("the rail kept asking once every page it shows had a thumbnail")
	}
}

// TestPDFPagesRenderForTheDisplayDensity holds that a page drawn on a 2x display
// is rendered again at twice the pixels, and keeps its logical size.
func TestPDFPagesRenderForTheDisplayDensity(t *testing.T) {
	provider := newHeldPDFProvider(t)
	p := NewPDFViewer("pdf", PDFViewerProps{Provider: provider})
	finishPDFRequest(t, p, pdfRequest(t, provider.renders), nil)
	if p.requested.scale != 1 {
		t.Fatalf("first render at scale %v, want 1", p.requested.scale)
	}
	width, height := p.displaySize()
	r, err := newTestRenderer(200, 200, 2, NeutralLight())
	if err != nil {
		t.Fatal(err)
	}
	p.paintPage(r, Rect{W: 100, H: 100})
	if !p.root.OnStepPending() {
		t.Fatal("a new display density did not ask for a step")
	}
	p.root.OnStep(nil, p.root)
	if p.requested.scale != 2 {
		t.Fatalf("after drawing at 2x the render is for scale %v", p.requested.scale)
	}
	finishPDFRequest(t, p, pdfRequest(t, provider.renders), nil)
	if w, h := p.displaySize(); w != width/2 || h != height/2 {
		// The held provider returns the same 2x4 picture at any dpi, so at scale 2
		// it stands for a page half the size: the size divides by the density.
		t.Fatalf("display size %vx%v, want %vx%v", w, h, width/2, height/2)
	}
}
