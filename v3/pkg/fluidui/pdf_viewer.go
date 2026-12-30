package fluidui

import (
	"fmt"
	"image"
	"math"
	"strconv"

	"github.com/wailsapp/wails/v3/internal/fluidui/pdf"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

// PDFPageProvider supplies page geometry and raster page content. RenderPage
// may be slow; the viewer calls it from a worker goroutine and publishes the
// result through Poll. Implementations must be safe for the viewer's small
// number of concurrent render calls and must not mutate UI state.
//
// This is intentionally a native page-provider abstraction. The ASMR/HTML
// renderer can render HTML chrome but not PDF page content, so the viewer does
// not route pages through it. A host that wants an HTML preview can embed this
// viewer beside an ASMR surface, but the page bitmap and text layer remain here.
type PDFPageProvider interface {
	PageCount() int
	PageSize(page int) (width, height float64, err error)
	RenderPage(page int, dpi float64) (image.Image, error)
}

// PDFViewerProps configures a provider-backed page viewer. Page is a zero-based
// initial page index. Zoom is a multiplier where 1 means 72 DPI; zero defaults
// to 1. FitWidth starts in fit-to-width mode once layout supplies a viewport.
// Callbacks receive zero-based page indexes and never run for programmatic
// setters.
type PDFViewerProps struct {
	Provider     PDFPageProvider
	Page         int
	Zoom         float64
	Label        string
	FitWidth     bool
	OnPageChange func(page int)
	OnError      func(error)
}

// PDFViewer is a multi-page document viewer with a toolbar, a page rail and a
// scrolling page surface. Rendered pages are cached as Bitmaps and painted
// with Renderer.DrawBitmap. Use Poll (or a host update loop that calls it) to
// deliver completed renders; the UI goroutine never blocks on the provider.
type PDFViewer struct {
	Element Element
	id      string
	props   PDFViewerProps

	root, surface, rail, pageWidget *Widget
	pageInput, pageLabel, zoomLabel *Widget
	status, railContent             *Widget

	pageCount int
	page      int
	zoom      float64
	fit       bool
	bitmap    *Bitmap
	loading   bool
	err       error
	statusMsg string

	pageSizes  map[int][2]float64
	cache      map[pdfRenderKey]*Bitmap
	cacheAge   []pdfRenderKey
	requested  pdfRenderKey
	queued     *pdfRenderKey
	busy       bool
	seq        int
	fitSeq     int
	fitJobs    int
	pendingFit bool
	dirty      bool
	results    chan pdfResult

	// The rail's thumbnails, rendered small, one at a time, for the rows it
	// shows, while no page render is running. thumbSeq drops one started
	// before a Reload.
	thumbs      map[int]*Bitmap
	thumbAge    []int
	thumbFailed map[int]bool
	thumbBusy   bool
	thumbSeq    int
	railShown   bool

	// ui is known once the viewer has been laid out. dragging is a press on the
	// page surface that is scrolling it, last seen at dragX, dragY in the view.
	ui           *UI
	dragging     bool
	dragX, dragY float64

	// pixelScale is the display density pages are rendered for, and seenScale
	// the one the page was last drawn at; a difference renders the page again.
	pixelScale, seenScale float64
}

type pdfRenderKey struct {
	page int
	zoom float64
	// scale is the display's pixels per logical pixel the page is rendered for.
	scale float64
}

type pdfResult struct {
	key           pdfRenderKey
	seq           int
	bitmap        *Bitmap
	err           error
	fit           bool
	thumb         bool
	width, height float64
}

const (
	pdfRailWidth   = 148.0
	pdfRailRow     = 168.0
	pdfPagePadding = 18.0
)

// NewPDFViewer creates the viewer but does not add it to a UI. Add Element once
// with UI.AddTree and call Layout before interaction. A nil provider is a valid
// empty state; it reports a configuration message rather than panicking.
// NewPDFViewerFromFile opens a real PDF with the in-repository native reader
// and returns a viewer backed by it. The document is parsed once; page
// rasterisation remains asynchronous through the viewer's worker. The viewer
// does not own the file after opening.
func NewPDFViewerFromFile(id, path string, props PDFViewerProps) (*PDFViewer, error) {
	doc, err := pdf.Open(path)
	if err != nil {
		return nil, err
	}
	props.Provider = doc
	if props.Label == "" {
		props.Label = path
	}
	return NewPDFViewer(id, props), nil
}

// NewPDFViewerFromFileWithPassword is NewPDFViewerFromFile with a password for
// Standard Security Handler protected documents. Password errors are returned
// as pdf.ErrPasswordRequired (for Open) or pdf.ErrInvalidPassword.
func NewPDFViewerFromFileWithPassword(id, path, password string, props PDFViewerProps) (*PDFViewer, error) {
	doc, err := pdf.OpenWithPassword(path, password)
	if err != nil {
		return nil, err
	}
	props.Provider = doc
	if props.Label == "" {
		props.Label = path
	}
	return NewPDFViewer(id, props), nil
}

// NewPDFViewerFromBytes is the in-memory equivalent of NewPDFViewerFromFile.
func NewPDFViewerFromBytes(id string, data []byte, props PDFViewerProps) (*PDFViewer, error) {
	doc, err := pdf.OpenBytes(data)
	if err != nil {
		return nil, err
	}
	props.Provider = doc
	return NewPDFViewer(id, props), nil
}

// NewPDFViewerFromBytesWithPassword is the encrypted in-memory equivalent of
// NewPDFViewerFromFileWithPassword.
func NewPDFViewerFromBytesWithPassword(id string, data []byte, password string, props PDFViewerProps) (*PDFViewer, error) {
	doc, err := pdf.OpenBytesWithPassword(data, password)
	if err != nil {
		return nil, err
	}
	props.Provider = doc
	return NewPDFViewer(id, props), nil
}

func NewPDFViewer(id string, props PDFViewerProps) *PDFViewer {
	if props.Label == "" {
		props.Label = "PDF document"
	}
	if props.Zoom <= 0 || math.IsNaN(props.Zoom) || math.IsInf(props.Zoom, 0) {
		props.Zoom = 1
	}
	p := &PDFViewer{
		id: id, props: props, zoom: clampFloat(props.Zoom, .1, 4), fit: props.FitWidth,
		pageSizes: make(map[int][2]float64), cache: make(map[pdfRenderKey]*Bitmap),
		thumbs: map[int]*Bitmap{}, thumbFailed: map[int]bool{},
		results: make(chan pdfResult, 16),
	}
	if props.Provider != nil {
		p.pageCount = max(0, props.Provider.PageCount())
	}
	p.page = clampPDFInt(props.Page, 0, max(0, p.pageCount-1))
	if props.Provider == nil {
		p.statusMsg = "No PDF provider configured"
		p.err = fmt.Errorf("PDF viewer %q requires a PDFPageProvider", id)
	}

	previous := pdfIconButton(id+"::previous", "Previous page", lucide.ArrowLeft, ButtonProps{Variant: Outline, OnClick: func() { p.previous(true) }})
	next := pdfIconButton(id+"::next", "Next page", lucide.ArrowRight, ButtonProps{Variant: Outline, OnClick: func() { p.next(true) }})
	pageField := idNewInput(id+"::page-field", InputProps{Value: p.pageField(), Placeholder: "Page", OnCommit: func(value string) { p.commitPageField(value) }}).WithFlex(FlexStyle{Width: Px(64), NoShrink: true})
	p.pageInput = pageField.Widget
	p.pageInput.Accessibility = &AccessibilityOptions{Role: AccessibilityText, Label: label("Page number")}
	p.pageInput.OnKey = func(key Key, mods Modifiers) bool {
		switch key {
		case KeyUp, KeyPageUp, KeyLeft:
			p.previous(true)
			return true
		case KeyDown, KeyPageDown, KeyRight:
			p.next(true)
			return true
		case KeyHome:
			p.goToPage(0, true)
			return true
		case KeyEnd:
			p.goToPage(p.pageCount-1, true)
			return true
		}
		return false
	}
	zoomOutButton := idNewButton(id+"::zoom-out", "−", ButtonProps{Variant: Outline, OnClick: func() { p.setZoom(p.zoom/1.25, true) }}).WithFlex(FlexStyle{Width: Px(32), Height: Px(32), NoShrink: true}).WithTooltip("Zoom out")
	zoomOutButton.Widget.Accessibility = &AccessibilityOptions{Label: label("Zoom out")}
	zoomOut := zoomOutButton
	zoomInButton := idNewButton(id+"::zoom-in", "+", ButtonProps{Variant: Outline, OnClick: func() { p.setZoom(p.zoom*1.25, true) }}).WithFlex(FlexStyle{Width: Px(32), Height: Px(32), NoShrink: true}).WithTooltip("Zoom in")
	zoomInButton.Widget.Accessibility = &AccessibilityOptions{Label: label("Zoom in")}
	zoomIn := zoomInButton
	fitWidth := pdfIconButton(id+"::fit-width", "Fit width", lucide.Maximize, ButtonProps{Variant: Outline, OnClick: func() { p.requestFit() }})
	reload := pdfIconButton(id+"::reload", "Reload page", lucide.RefreshCw, ButtonProps{Variant: Outline, OnClick: func() { p.Reload() }})
	p.pageLabel = idNewText(id+"::page-label", p.pageLabelText(), TextProps{}).WithFlex(FlexStyle{Height: Px(20), NoShrink: true}).Widget
	p.zoomLabel = idNewText(id+"::zoom-label", p.zoomLabelText(), TextProps{}).WithFlex(FlexStyle{Height: Px(20), NoShrink: true}).Widget
	spacer := idNewFlex(id+"::spacer", FlexStyle{Grow: 1, MinWidth: Px(0)})

	toolbar := pdfToolbar(id+"::toolbar", previous, next, p.pageInputElement(), p.pageLabelElement(), spacer,
		zoomOut, p.zoomLabelElement(), zoomIn, fitWidth, reload)

	p.railContent = idNewCustom(id+"::rail-content", p.paintRail).Widget
	p.railContent.Accessibility = &AccessibilityOptions{Role: AccessibilityGroup, Label: label("Page thumbnails")}
	p.railContent.OnPointer = p.railPointer
	rail := idNewScrollArea(id+"::rail", ScrollAreaProps{}, Element{Widget: p.railContent})
	p.rail = rail.Widget
	p.rail.Flex = &FlexStyle{Width: Px(pdfRailWidth), NoShrink: true, Grow: 0}
	p.rail.OnKey = p.railKey
	p.rail.Accessibility = &AccessibilityOptions{Role: AccessibilityGroup, Label: label("Page thumbnails")}

	p.pageWidget = idNewCustom(id+"::page", p.paintPage).Widget
	p.pageWidget.Accessibility = &AccessibilityOptions{Role: AccessibilityText, Label: label("Page surface")}
	p.pageWidget.OnPointer = p.pagePointer
	p.pageWidget.component = &componentHooks{afterLayout: func(ui *UI, _ *Widget) {
		p.ui = ui
		p.updateCursor()
	}}
	surface := idNewScrollArea(id+"::surface", ScrollAreaProps{}, Element{Widget: p.pageWidget})
	p.surface = surface.Widget
	p.surface.Flex = &FlexStyle{Grow: 1, Basis: Px(0), MinWidth: Px(0), MinHeight: Px(0)}
	p.surface.OnKey = p.surfaceKey
	p.surface.Accessibility = &AccessibilityOptions{Role: AccessibilityGroup, Label: label("Page surface")}

	body := idNewFlex(id+"::body", FlexStyle{Direction: Row, Gap: 8, Grow: 1, Basis: Px(0), MinHeight: Px(120)},
		rail, surface)

	p.status = idNewCustom(id+"::status", func(r *Renderer, b Rect) {
		r.Text(b, fitLabel(r, p.statusMessage(), b.W, 10.5, 400), 10.5, 400, r.Theme.MutedForeground, false)
	}).Widget
	p.status.Flex = &FlexStyle{Height: Px(16), NoShrink: true}

	rootElement := idNewFlex(id, FlexStyle{Direction: Column, Padding: AllEdges(12), Gap: 8}, toolbar, body, Element{Widget: p.status})
	p.root = rootElement.Widget
	p.root.Accessibility = &AccessibilityOptions{Role: AccessibilityGroup, Label: label(props.Label), Description: "Provider-backed PDF viewer"}
	p.root.OnStep = func(*UI, *Widget) bool {
		if p.pendingFit && p.surface.Bounds.W > 0 {
			p.requestFit()
		}
		changed := p.Poll()
		if p.seenScale > 0 && p.seenScale != p.pixelScale {
			p.pixelScale = p.seenScale
			p.requestRender()
			p.updateSurface()
			changed = true
		}
		p.requestThumb()
		if p.dirty {
			p.dirty = false
			return true
		}
		return changed
	}
	p.root.OnStepPending = func() bool {
		return p.dirty || p.busy || p.fitJobs > 0 || len(p.results) > 0 || p.thumbBusy || p.nextThumb() >= 0 ||
			p.seenScale > 0 && p.seenScale != p.pixelScale ||
			(p.pendingFit && p.surface.Bounds.W > 0 && p.props.Provider != nil && p.pageCount > 0)
	}
	p.Element = rootElement
	p.updateRail()
	p.updateSurface()
	p.updateLabels()
	p.requestRender()
	if p.fit {
		p.pendingFit = true
	}
	return p
}

func (p *PDFViewer) pageInputElement() Element {
	return Element{Widget: p.pageInput}
}
func (p *PDFViewer) pageLabelElement() Element {
	return Element{Widget: p.pageLabel}
}
func (p *PDFViewer) zoomLabelElement() Element {
	return Element{Widget: p.zoomLabel}
}

// Root returns the viewer's root widget for host layout inspection.
func (p *PDFViewer) Root() *Widget { return p.root }

// Page returns the current zero-based page index.
func (p *PDFViewer) Page() int { return p.page }

// PageCount returns the provider's current page count at construction.
func (p *PDFViewer) PageCount() int { return p.pageCount }

// Zoom returns the current logical zoom multiplier.
func (p *PDFViewer) Zoom() float64 { return p.zoom }

// SetPage changes the page programmatically. It clamps to the page range and
// does not invoke OnPageChange, matching the suite's programmatic-setter rule.
func (p *PDFViewer) SetPage(page int) {
	p.goToPage(page, false)
}

// SetZoom changes zoom programmatically without firing callbacks.
func (p *PDFViewer) SetZoom(zoom float64) { p.setZoom(zoom, false) }

// FitWidth recomputes the zoom from the current surface width. Page geometry is
// queried off the UI goroutine and applied by Poll.
func (p *PDFViewer) FitWidth() { p.requestFit() }

// Next advances one page when possible.
func (p *PDFViewer) Next() { p.next(true) }

// Previous retreats one page when possible.
func (p *PDFViewer) Previous() { p.previous(true) }

// Reload discards cached renders and requests the current page again.
func (p *PDFViewer) Reload() {
	p.cache = make(map[pdfRenderKey]*Bitmap)
	p.cacheAge = nil
	p.thumbs, p.thumbAge, p.thumbFailed = map[int]*Bitmap{}, nil, map[int]bool{}
	p.thumbSeq++
	p.bitmap = nil
	p.err = nil
	p.loading = false
	p.requestRender()
	p.updateSurface()
	p.updateRail()
	p.dirty = true
}

// Status reports the visible loading/empty/error message.
func (p *PDFViewer) Status() string { return p.statusMessage() }

// Poll delivers completed page renders and fit calculations. It returns true
// when visible state changed and is safe to call from UI.Update. Hosts may call
// it directly; the component also drains itself through OnStep.
func (p *PDFViewer) Poll() bool {
	changed := false
	for {
		select {
		case result := <-p.results:
			if p.apply(result) {
				changed = true
			}
		default:
			return changed
		}
	}
}

func (p *PDFViewer) apply(result pdfResult) bool {
	if result.thumb {
		p.thumbBusy = false
		if result.seq != p.thumbSeq {
			return false
		}
		if result.err != nil || result.bitmap == nil {
			p.thumbFailed[result.key.page] = true
			return false
		}
		p.storeThumb(result.key.page, result.bitmap)
		p.dirty = true
		return true
	}
	if result.fit {
		p.fitJobs--
		if result.seq != p.fitSeq || result.key.page != p.page {
			return false
		}
		if result.err != nil {
			p.err = result.err
			p.loading = false
			p.statusMsg = "Cannot fit page: " + result.err.Error()
			p.updateSurface()
			p.report(result.err)
			p.dirty = true
			return true
		}
		p.pageSizes[result.key.page] = [2]float64{result.width, result.height}
		width := p.surface.Bounds.W - 36
		if width <= 0 || result.width <= 0 {
			return false
		}
		p.zoom = clampFloat(width/result.width, .1, 4)
		p.fit = true
		p.err = nil
		p.requestRender()
		p.updateSurface()
		p.updateLabels()
		p.dirty = true
		return true
	}
	if result.bitmap != nil {
		p.store(result.key, result.bitmap)
	}
	if result.key != p.requested || result.seq != p.seq {
		p.busy = false
		p.startQueued()
		return false
	}
	p.loading = false
	p.busy = false
	if result.err != nil {
		p.err = result.err
		p.statusMsg = "Cannot render page: " + result.err.Error()
		p.updateSurface()
		p.report(result.err)
		p.startQueued()
		p.dirty = true
		return true
	}
	p.bitmap = result.bitmap
	p.err = nil
	p.statusMsg = ""
	p.updateSurface()
	p.updateRail()
	p.startQueued()
	p.dirty = true
	return true
}

func (p *PDFViewer) report(err error) {
	if p.props.OnError != nil {
		p.props.OnError(err)
	}
}

func (p *PDFViewer) goToPage(page int, notify bool) {
	if p.pageCount == 0 {
		return
	}
	page = clampPDFInt(page, 0, p.pageCount-1)
	if page == p.page {
		return
	}
	p.page = page
	p.bitmap = nil
	p.err = nil
	p.loading = false
	p.statusMsg = ""
	p.updateLabels()
	p.updateSurface()
	if p.fit {
		p.requestFit()
	} else {
		p.requestRender()
	}
	p.updateRail()
	p.dirty = true
	if notify && p.props.OnPageChange != nil {
		p.props.OnPageChange(page)
	}
}

func (p *PDFViewer) next(notify bool) { p.goToPage(p.page+1, notify) }
func (p *PDFViewer) previous(notify bool) {
	p.goToPage(p.page-1, notify)
}

func (p *PDFViewer) commitPageField(value string) {
	number := 0
	if _, err := fmt.Sscanf(value, "%d", &number); err != nil || number <= 0 {
		p.pageInput.Text = p.pageField()
		return
	}
	p.goToPage(number-1, true)
	p.pageInput.Text = p.pageField()
}

func (p *PDFViewer) setZoom(zoom float64, notify bool) {
	if math.IsNaN(zoom) || math.IsInf(zoom, 0) {
		return
	}
	zoom = math.Round(clampFloat(zoom, .1, 4)*1000) / 1000
	if zoom == p.zoom {
		return
	}
	p.zoom = zoom
	p.fit = false
	p.bitmap = nil
	p.err = nil
	p.loading = false
	p.statusMsg = ""
	p.updateLabels()
	p.updateSurface()
	p.requestRender()
	p.dirty = true
}

func (p *PDFViewer) requestFit() {
	if p.props.Provider == nil || p.pageCount == 0 {
		return
	}
	if p.surface.Bounds.W <= 0 {
		p.pendingFit = true
		return
	}
	p.pendingFit = false
	p.fitSeq++
	// Keep polling until every fit result is consumed, including superseded
	// requests. A page render may already be cached while geometry is in flight.
	p.fitJobs++
	page := p.page
	seq := p.fitSeq
	go func() {
		width, height, err := p.props.Provider.PageSize(page)
		p.results <- pdfResult{fit: true, seq: seq, key: pdfRenderKey{page: page}, width: width, height: height, err: err}
	}()
}

func (p *PDFViewer) requestRender() {
	if p.props.Provider == nil || p.pageCount == 0 {
		return
	}
	key := p.renderKey(p.page)
	if cached := p.cache[key]; cached != nil {
		p.bitmap = cached
		p.loading = false
		p.requested = key
		p.statusMsg = ""
		p.updateSurface()
		p.dirty = true
		return
	}
	if p.requested == key && p.loading {
		return
	}
	if p.busy {
		copy := key
		p.queued = &copy
		return
	}
	p.requested = key
	p.loading = true
	p.busy = true
	p.err = nil
	p.statusMsg = ""
	p.seq++
	seq := p.seq
	p.updateSurface()
	p.dirty = true
	dpi := math.Max(1, 72*key.zoom*key.scale)
	provider := p.props.Provider
	go func() {
		rendered, err := provider.RenderPage(key.page, dpi)
		var bitmap *Bitmap
		if err == nil {
			bitmap, err = NewBitmap(rendered)
		}
		p.results <- pdfResult{key: key, seq: seq, bitmap: bitmap, err: err}
	}()
}

// startQueued begins the most recent request postponed while a render was in
// flight. At most one page render runs at a time, so rapid navigation cannot
// build a queue of stale frames.
func (p *PDFViewer) startQueued() {
	if p.queued == nil {
		return
	}
	key := *p.queued
	p.queued = nil
	if key == p.requested {
		return
	}
	p.requestRender()
}

// pdfThumbBox is the room a thumbnail has in its row, and pdfThumbHeight its
// height in pixels: twice the box's, so it is sharp on a dense display.
// pdfThumbs is how many are kept.
const (
	pdfThumbBoxW, pdfThumbBoxH = 104.0, 132.0
	pdfThumbHeight             = 2 * pdfThumbBoxH
	pdfThumbs                  = 256
)

// railPages is the first and last page whose row the rail shows, and one more
// on each side.
func (p *PDFViewer) railPages() (int, int) {
	if p.rail == nil {
		return 0, -1
	}
	first := max(0, int(p.rail.ScrollY/pdfRailRow)-1)
	last := min(p.pageCount-1, int((p.rail.ScrollY+p.rail.Bounds.H)/pdfRailRow)+1)
	return first, last
}

// nextThumb is a page the rail shows that has no thumbnail yet, or -1.
func (p *PDFViewer) nextThumb() int {
	if !p.railShown || p.props.Provider == nil || p.pageCount == 0 || p.rail == nil || p.rail.Bounds.H <= 0 {
		return -1
	}
	first, last := p.railPages()
	for page := first; page <= last; page++ {
		if p.thumbs[page] == nil && !p.thumbFailed[page] {
			return page
		}
	}
	return -1
}

// requestThumb renders the next thumbnail the rail needs, unless one is
// already running or the page itself is rendering, which comes first.
func (p *PDFViewer) requestThumb() {
	if p.thumbBusy || p.busy || p.fitJobs > 0 {
		return
	}
	page := p.nextThumb()
	if page < 0 {
		return
	}
	// Size it from the page's height when known; a US Letter page otherwise.
	height := 792.0
	if size, ok := p.pageSizes[page]; ok && size[1] > 0 {
		height = size[1]
	}
	dpi := math.Max(4, 72*pdfThumbHeight/height)
	p.thumbBusy = true
	seq, provider := p.thumbSeq, p.props.Provider
	go func() {
		rendered, err := provider.RenderPage(page, dpi)
		var bitmap *Bitmap
		if err == nil {
			bitmap, err = NewBitmap(rendered)
		}
		p.results <- pdfResult{key: pdfRenderKey{page: page}, seq: seq, bitmap: bitmap, err: err, thumb: true}
	}()
}

func (p *PDFViewer) storeThumb(page int, bitmap *Bitmap) {
	if _, exists := p.thumbs[page]; !exists {
		p.thumbAge = append(p.thumbAge, page)
	}
	p.thumbs[page] = bitmap
	for len(p.thumbAge) > pdfThumbs {
		delete(p.thumbs, p.thumbAge[0])
		p.thumbAge = p.thumbAge[1:]
	}
}

func (p *PDFViewer) store(key pdfRenderKey, bitmap *Bitmap) {
	if _, exists := p.cache[key]; exists {
		return
	}
	p.cache[key] = bitmap
	p.cacheAge = append(p.cacheAge, key)
	for len(p.cacheAge) > 16 {
		delete(p.cache, p.cacheAge[0])
		p.cacheAge = p.cacheAge[1:]
	}
}

func (p *PDFViewer) surfaceKey(key Key, mods Modifiers) bool {
	switch key {
	case KeyRight, KeyPageDown, KeyDown:
		p.next(true)
		return true
	case KeyLeft, KeyPageUp, KeyUp:
		p.previous(true)
		return true
	case KeyHome:
		p.goToPage(0, true)
		return true
	case KeyEnd:
		p.goToPage(p.pageCount-1, true)
		return true
	}
	return false
}

func (p *PDFViewer) railKey(key Key, mods Modifiers) bool {
	switch key {
	case KeyUp, KeyLeft:
		p.previous(true)
		return true
	case KeyDown, KeyRight:
		p.next(true)
		return true
	case KeyHome:
		p.goToPage(0, true)
		return true
	case KeyEnd:
		p.goToPage(p.pageCount-1, true)
		return true
	}
	return false
}

func (p *PDFViewer) railPointer(event PointerEvent) bool {
	if event.Phase != PointerPress || p.pageCount == 0 {
		return false
	}
	index := int((event.Y - 6) / pdfRailRow)
	if index < 0 || index >= p.pageCount {
		return false
	}
	p.goToPage(index, true)
	return true
}

// pagePointer scrolls the page surface by a drag on it, the page following the
// pointer. A page that fits its view leaves the press alone.
func (p *PDFViewer) pagePointer(event PointerEvent) bool {
	// The event is relative to the page, which moves as it scrolls: take the
	// offset off to have the pointer's place in the view.
	x, y := event.X-p.surface.ScrollX, event.Y-p.surface.ScrollY
	switch event.Phase {
	case PointerPress:
		if !p.scrollable() {
			return false
		}
		p.dragging, p.dragX, p.dragY = true, x, y
	case PointerMove:
		if !p.dragging {
			return false
		}
		// Only fails for a surface that has left the tree.
		_ = p.ui.ScrollTo(p.surface.ID, p.surface.ScrollX-(x-p.dragX), p.surface.ScrollY-(y-p.dragY))
		p.dragX, p.dragY = x, y
	case PointerRelease, PointerCancel:
		if !p.dragging {
			return false
		}
		p.dragging = false
	}
	p.updateCursor()
	return true
}

func (p *PDFViewer) scrollable() bool {
	if p.ui == nil {
		return false
	}
	limits := p.ui.scrollLimits(p.surface)
	return limits.X > 0 || limits.Y > 0
}

// updateCursor offers a hand over a page that a drag can scroll.
func (p *PDFViewer) updateCursor() {
	cursor := CursorDefault
	switch {
	case p.dragging:
		cursor = CursorGrabbing
	case p.scrollable():
		cursor = CursorGrab
	}
	p.pageWidget.CursorOverride = &cursor
}

// renderKey is the render a page needs at the current zoom and display density.
func (p *PDFViewer) renderKey(page int) pdfRenderKey {
	return pdfRenderKey{page: page, zoom: math.Round(p.zoom*1000) / 1000, scale: max(1, p.pixelScale)}
}

func (p *PDFViewer) displaySize() (float64, float64) {
	if p.bitmap != nil {
		// The page is rendered at the display's density: its logical size is
		// its pixels over that.
		width, height := p.bitmap.Size()
		scale := max(1, p.requested.scale)
		return float64(width) / scale, float64(height) / scale
	}
	if size, ok := p.pageSizes[p.page]; ok {
		return size[0] * p.zoom, size[1] * p.zoom
	}
	return 612 * p.zoom, 792 * p.zoom
}

func (p *PDFViewer) updateSurface() {
	width, height := p.displaySize()
	p.pageWidget.Bounds = Rect{W: width + 2*pdfPagePadding, H: height + 2*pdfPagePadding}
	p.surface.ContentWidth = p.pageWidget.Bounds.W
	p.surface.ContentHeight = p.pageWidget.Bounds.H
	p.updateCursor()
}

func (p *PDFViewer) updateRail() {
	p.railContent.Bounds = Rect{W: pdfRailWidth - 2, H: float64(p.pageCount)*pdfRailRow + 12}
	p.rail.ContentWidth = p.railContent.Bounds.W
	p.rail.ContentHeight = p.railContent.Bounds.H
}

func (p *PDFViewer) updateLabels() {
	if p.pageInput != nil {
		p.pageInput.Text = p.pageField()
	}
	p.pageLabel.Text = p.pageLabelText()
	p.zoomLabel.Text = p.zoomLabelText()
}

func (p *PDFViewer) pageField() string {
	if p.pageCount == 0 {
		return "–"
	}
	return strconv.Itoa(p.page + 1)
}

func (p *PDFViewer) pageLabelText() string {
	if p.pageCount == 0 {
		return "No pages"
	}
	return fmt.Sprintf("Page %d of %d", p.page+1, p.pageCount)
}

func (p *PDFViewer) zoomLabelText() string {
	return fmt.Sprintf("%d%%", int(math.Round(p.zoom*100)))
}

func (p *PDFViewer) statusMessage() string {
	if p.err != nil {
		return p.err.Error()
	}
	if p.props.Provider == nil {
		return "No PDF provider configured"
	}
	if p.pageCount == 0 {
		return "The provider reports no pages"
	}
	if p.loading {
		return fmt.Sprintf("Rendering page %d at %d%%…", p.page+1, int(math.Round(p.zoom*100)))
	}
	if p.bitmap != nil {
		width, height := p.bitmap.Size()
		return fmt.Sprintf("%d × %d px · page %d of %d", width, height, p.page+1, p.pageCount)
	}
	if p.statusMsg != "" {
		return p.statusMsg
	}
	return "Page not rendered"
}

func (p *PDFViewer) paintRail(r *Renderer, b Rect) {
	t := r.Theme
	if !p.railShown {
		// Thumbnails are made only for a rail on screen.
		p.railShown = true
		p.dirty = true
	}
	r.Fill(b, 8, t.Muted)
	if p.pageCount == 0 {
		r.Text(Rect{X: b.X + 10, Y: b.Y + 14, W: b.W - 20, H: 20}, "No pages", 11, 500, t.MutedForeground, false)
		return
	}
	// Paint only rows near the viewport of the rail. The scroll offset and
	// viewport height are retained on the scroll-area widget itself.
	first, last := p.railPages()
	for page := first; page <= last; page++ {
		row := Rect{X: b.X + 6, Y: b.Y + 6 + float64(page)*pdfRailRow, W: b.W - 12, H: pdfRailRow - 6}
		current := page == p.page
		if current {
			r.Fill(row, 8, t.Accent)
		}
		bitmap := p.cache[p.renderKey(page)]
		if bitmap == nil {
			bitmap = p.thumbs[page]
		}
		// The page, portrait as it is, centred in its box, on a soft shadow.
		paper := p.thumbPaper(page, bitmap, Rect{X: row.X + (row.W-pdfThumbBoxW)/2, Y: row.Y + 8, W: pdfThumbBoxW, H: pdfThumbBoxH})
		r.Shadow(Rect{X: paper.X, Y: paper.Y + 1, W: paper.W, H: paper.H}, 2, 6, alpha(rgb(0), .18))
		r.Fill(paper, 2, rgb(0xffffff))
		if bitmap != nil {
			_ = r.DrawBitmap(paper, bitmap, ImageFill, 2)
		} else {
			r.Text(paper, strconv.Itoa(page+1), 18, 700, rgb(0x9ca3af), true)
		}
		ink, weight := t.MutedForeground, 500
		if current {
			ink, weight = t.AccentForeground, 700
		}
		r.Text(Rect{X: row.X, Y: paper.Y + paper.H + 6, W: row.W, H: 18}, strconv.Itoa(page+1), 11, weight, ink, true)
	}
}

// thumbPaper is the rectangle a page's thumbnail fills in box: the page's own
// shape, as tall as the box allows, centred.
func (p *PDFViewer) thumbPaper(page int, bitmap *Bitmap, box Rect) Rect {
	w, h := 612., 792.
	if bitmap != nil {
		bw, bh := bitmap.Size()
		w, h = float64(bw), float64(bh)
	} else if size, ok := p.pageSizes[page]; ok && size[0] > 0 && size[1] > 0 {
		w, h = size[0], size[1]
	}
	scale := min(box.W/w, box.H/h)
	w, h = w*scale, h*scale
	return Rect{X: box.X + (box.W-w)/2, Y: box.Y + (box.H-h)/2, W: w, H: h}
}

func (p *PDFViewer) paintPage(r *Renderer, b Rect) {
	t := r.Theme
	if s := r.Scale(); s > 0 && s != p.seenScale {
		// Render for this display's density, at the next step.
		p.seenScale = s
		p.dirty = true
	}
	page := b.Inset(pdfPagePadding)
	r.Fill(page, 4, t.Card)
	r.Border(page, 4, 1, t.Border)
	if p.bitmap != nil {
		_ = r.DrawBitmap(page, p.bitmap, ImageFill, 2)
		return
	}
	title, description := "Rendering page…", "The page provider is working."
	ink := t.MutedForeground
	switch {
	case p.props.Provider == nil:
		title, description = "No PDF provider", "Assign PDFViewerProps.Provider to load pages."
	case p.pageCount == 0:
		title, description = "No pages", "The provider returned an empty document."
	case p.err != nil:
		title, description, ink = "Cannot render page", p.err.Error(), t.Destructive
	case !p.loading:
		title, description = "Page not rendered", "Press Reload to request this page."
	}
	middle := page.Y + page.H/2
	r.Text(Rect{X: page.X + 20, Y: middle - 20, W: max(0, page.W-40), H: 22}, title, 13, 600, ink, true)
	r.Text(Rect{X: page.X + 20, Y: middle + 4, W: max(0, page.W-40), H: 18}, description, 11, 400, t.MutedForeground, true)
}

func clampFloat(value, low, high float64) float64 {
	if math.IsNaN(value) || math.IsInf(value, 0) {
		return low
	}
	return max(low, min(value, high))
}

func label(text string) *string { return &text }

func clampPDFInt(value, low, high int) int {
	if high < low {
		return low
	}
	return min(max(value, low), high)
}

// fitLabel shortens text with an ellipsis so a custom painter never draws past
// its row. Measurement is deterministic when the host supplies UI.MeasureWidget
// and falls back to a conservative estimate in fully headless layouts.
func fitLabel(r *Renderer, text string, width, size float64, weight int) string {
	if width <= 0 {
		return ""
	}
	measured, _ := r.Measure(text, size, weight)
	if measured <= width {
		return text
	}
	const ellipsis = "…"
	ellipsisWidth, _ := r.Measure(ellipsis, size, weight)
	if ellipsisWidth >= width {
		return ""
	}
	limit := width - ellipsisWidth
	runes := []rune(text)
	low, high := 0, len(runes)
	for low < high {
		mid := (low + high + 1) / 2
		width, _ := r.Measure(string(runes[:mid]), size, weight)
		if width <= limit {
			low = mid
		} else {
			high = mid - 1
		}
	}
	return string(runes[:low]) + ellipsis
}

// pdfIconButton is an outline button showing only an icon, with a tooltip and
// an accessible name.
func pdfIconButton(id, name string, icon lucide.Icon, props ButtonProps) Element {
	props.Icons = IconSlots{Leading: icon}
	b := idNewButton(id, "", props).WithFlex(FlexStyle{Width: Px(32), Height: Px(32), NoShrink: true}).WithTooltip(name)
	b.Widget.Accessibility = &AccessibilityOptions{Label: label(name)}
	return b
}

// pdfToolbar lays the viewer's controls out in one row.
func pdfToolbar(id string, children ...Element) Element {
	return idNewFlex(id, FlexStyle{Direction: Row, Gap: 8, AlignItems: AlignCenter, NoShrink: true}, children...)
}
