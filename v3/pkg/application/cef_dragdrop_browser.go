//go:build cef && !server && (darwin || windows)

package application

/*
#include <stdlib.h>
*/
import "C"

import (
	"encoding/json"
	"fmt"
	"unsafe"
)

// goCefDragEnter is called when a file drag enters a browser. CEF reports the
// paths here and nowhere else - the DOM drop event carries File objects, which
// have no path - so they are parked on the page for the drop listener to pick
// up, along with the hover state the shared runtime draws.
//
//export goCefDragEnter
func goCefDragEnter(windowID C.uint, paths **C.char, count C.int) {
	window, ok := globalApplication.Window.GetByID(uint(windowID))
	if !ok || window == nil {
		return
	}
	webviewWindow, ok := window.(*WebviewWindow)
	if !ok || !webviewWindow.options.EnableFileDrop {
		return
	}

	filenames := make([]string, 0, int(count))
	if count > 0 && paths != nil {
		slice := unsafe.Slice(paths, int(count))
		for _, item := range slice {
			filenames = append(filenames, C.GoString(item))
		}
	}

	encoded, err := json.Marshal(filenames)
	if err != nil {
		webviewWindow.Error("cef: could not encode dropped filenames: %s", err)
		return
	}

	// Off the callback before touching the browser again. This runs on the CEF
	// UI thread inside on_drag_enter, and executing script there re-enters CEF
	// in the middle of its drag handling, which stops the drag reaching the
	// page at all.
	InvokeAsync(func() {
		webviewWindow.ExecJS(fmt.Sprintf(
			"window.__wailsCefDraggedFiles=%s;window._wails.handleDragEnter();", encoded))
	})
}

// cefFileDropListener reports drops back with the paths parked by
// goCefDragEnter. The coordinates come from the DOM event, already in the CSS
// pixels handlePlatformFileDrop expects, so nothing needs converting.
const cefFileDropListener = `
(function () {
  if (window.__wailsCefDropInstalled) { return; }
  window.__wailsCefDropInstalled = true;
  document.addEventListener('drop', function (event) {
    // Only file drags carry paths. Anything else is a drag within the page,
    // which must be left alone - and which is why the paths are not cleared on
    // dragleave: that fires whenever the pointer crosses between elements, long
    // before the drop.
    if (!event.dataTransfer || event.dataTransfer.types.indexOf('Files') === -1) { return; }
    var files = window.__wailsCefDraggedFiles;
    window.__wailsCefDraggedFiles = null;
    if (!files || !files.length) { return; }
    window._wails.handlePlatformFileDrop(files, event.clientX, event.clientY);
  }, true);
})();
`
