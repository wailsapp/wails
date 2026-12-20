//go:build cef && !server && (darwin || windows || linux)

package application

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"

	"github.com/wailsapp/wails/v3/internal/assetserver"
)

// cefPage is what a window has been asked to show.
type cefPage struct {
	// html is the document given to SetHTML or Options.HTML. The registry lock
	// guards it, because requests are served away from the main thread.
	html string
	// nextURL was asked for before there was a browser to load it.
	nextURL string
	// host is that of the first page, without the port.
	host string
}

// cefHTMLQuery marks the address at which a window finds the HTML it was given.
//
// CEF cannot load a string. A data: URL could hold one, but such a page has no
// access to the wails:// origin, and so not to the Wails runtime either. The
// HTML is served like any other page instead, from the root, so that relative
// URLs in it go to the application's assets.
const cefHTMLQuery = "wails-window-html"

func cefHTMLAddress(windowID uint) string {
	address := url.URL{
		Path:     "/",
		RawQuery: url.Values{cefHTMLQuery: {strconv.FormatUint(uint64(windowID), 10)}}.Encode(),
	}
	return address.String()
}

// serveCefHTML answers a request for the HTML of a window, and reports whether
// the request was one.
func serveCefHTML(rw http.ResponseWriter, req *http.Request) bool {
	if req.URL.Path != "/" || !req.URL.Query().Has(cefHTMLQuery) {
		return false
	}
	id, err := strconv.ParseUint(req.URL.Query().Get(cefHTMLQuery), 10, 0)
	cefWindowRegistryLock.Lock()
	window := cefWindowRegistry[uint(id)]
	var html string
	if window != nil {
		html = window.html
	}
	cefWindowRegistryLock.Unlock()
	if err != nil || window == nil {
		http.NotFound(rw, req)
		return true
	}
	rw.Header().Set("Content-Type", "text/html; charset=utf-8")
	rw.Header().Set("Cache-Control", "no-store")
	_, _ = io.WriteString(rw, html)
	return true
}

// holdHTML keeps html for the window and returns the address it is served at.
func (w *cefWebviewWindow) holdHTML(html string) (string, error) {
	cefWindowRegistryLock.Lock()
	w.html = html
	cefWindowRegistryLock.Unlock()
	return assetserver.GetStartURL(cefHTMLAddress(w.parent.id))
}

func (w *cefWebviewWindow) setHTML(html string) {
	address, err := w.holdHTML(html)
	if err != nil {
		w.parent.Error("cef: cannot show HTML: %s", err)
		return
	}
	w.setURL(address)
}

// startURL is the first page of the window.
func (w *cefWebviewWindow) startURL() (string, error) {
	address, err := w.nextURL, error(nil)
	w.nextURL = ""
	if address == "" {
		if html := w.parent.options.HTML; html != "" {
			address, err = w.holdHTML(html)
		} else {
			address, err = assetserver.GetStartURL(w.parent.options.URL)
		}
	}
	if err != nil {
		return "", err
	}
	if parsed, err := url.Parse(address); err == nil {
		w.host = parsed.Hostname()
	}
	return address, nil
}

// applyPageOptions applies the options that need a page. It runs after every
// load; first is true for the first one.
func (w *cefWebviewWindow) applyPageOptions(first bool) {
	if css := w.parent.options.CSS; css != "" {
		w.execJS(cefStyleJS(css))
	}
	if !first {
		return
	}
	zoom := w.parent.options.Zoom
	if zoom <= 0 && !cefZoomKnown[w.host] {
		zoom = 1
	}
	if zoom > 0 {
		w.setZoom(zoom)
		cefZoomKnown[w.host] = true
	}
}

// cefZoomKnown holds the hosts for which this run has set a zoom level.
// Chromium keeps one level for each host, not for each window, and stores it in
// the profile. So the first window on a host puts back the default, or it would
// open with the zoom that the application had when it last ran. Main thread
// only.
var cefZoomKnown = map[string]bool{}

// cefStyleJS is a script that adds css to the page.
func cefStyleJS(css string) string {
	text, _ := json.Marshal(css) // a string cannot fail
	return fmt.Sprintf(`(function(){var s=document.createElement("style");s.textContent=%s;document.head.appendChild(s);})();`, text)
}
