//go:build linux && cgo && !gtk3 && resizecheck

package main

/*
#cgo pkg-config: x11 xtst
#include <X11/Xlib.h>
#include <X11/Xutil.h>
#include <X11/extensions/XTest.h>
#include <stdlib.h>
#include <string.h>

static Window find_named(Display *d, Window w, const char *name) {
	char *got = NULL;
	if (XFetchName(d, w, &got) && got) {
		int same = strcmp(got, name) == 0;
		XFree(got);
		XWindowAttributes a;
		if (same && XGetWindowAttributes(d, w, &a) && a.map_state == IsViewable) return w;
	}
	Window root, parent, *children = NULL;
	unsigned int count = 0;
	Window found = 0;
	if (XQueryTree(d, w, &root, &parent, &children, &count)) {
		for (unsigned int i = count; i > 0 && !found; i--) found = find_named(d, children[i-1], name);
		if (children) XFree(children);
	}
	return found;
}

static int window_x(Display *d, Window w, int *x, int *y, unsigned int *width, unsigned int *height) {
	XWindowAttributes a;
	Window child;
	if (!XGetWindowAttributes(d, w, &a)) return 0;
	*width = a.width;
	*height = a.height;
	return XTranslateCoordinates(d, w, DefaultRootWindow(d), 0, 0, x, y, &child);
}

static int read_row(Display *d, int y, int width, char *out) {
	XImage *image = XGetImage(d, DefaultRootWindow(d), 0, y, width, 1, AllPlanes, ZPixmap);
	if (!image) return 0;
	for (int x = 0; x < width; x++) {
		unsigned long p = XGetPixel(image, x, 0);
		out[x*4] = p & 255;
		out[x*4+1] = (p >> 8) & 255;
		out[x*4+2] = (p >> 16) & 255;
		out[x*4+3] = 255;
	}
	XDestroyImage(image);
	return 1;
}
*/
import "C"

import (
	"fmt"
	"os"
	"strconv"
	"sync"
	"unsafe"
)

type x11Screen struct {
	mu      sync.Mutex
	display *C.Display
	window  C.Window
	width   int
	pixels  []byte
	border  int
	last    [4]int
}

func openScreen() (screen, error) {
	C.XInitThreads()
	display := C.XOpenDisplay(nil)
	if display == nil {
		return nil, fmt.Errorf("no X display")
	}
	name := C.CString(title)
	defer C.free(unsafe.Pointer(name))
	window := C.find_named(display, C.XDefaultRootWindow(display), name)
	if window == 0 {
		return nil, fmt.Errorf("no %s window", title)
	}
	C.XRaiseWindow(display, window)
	width := int(C.XDisplayWidth(display, C.XDefaultScreen(display)))
	// The frame's grip, past the content, is the window manager's or the toolkit's.
	border := 2
	if text := os.Getenv("RESIZECHECK_OUTSIDE"); text != "" {
		border, _ = strconv.Atoi(text)
	}
	return &x11Screen{display: display, window: window, width: width, pixels: make([]byte, width*4), border: border}, nil
}

func (s *x11Screen) client() (x, y, width, height int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var cx, cy C.int
	var cw, ch C.uint
	if C.window_x(s.display, s.window, &cx, &cy, &cw, &ch) == 0 {
		return s.last[0], s.last[1], s.last[2], s.last[3]
	}
	s.last = [4]int{int(cx), int(cy), int(cw), int(ch)}
	return s.last[0], s.last[1], s.last[2], s.last[3]
}

func (s *x11Screen) outside() int { return s.border }

func (s *x11Screen) row(y int) []byte {
	s.mu.Lock()
	defer s.mu.Unlock()
	C.read_row(s.display, C.int(y), C.int(s.width), (*C.char)(unsafe.Pointer(&s.pixels[0])))
	return s.pixels
}

func (s *x11Screen) move(x, y int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	C.XTestFakeMotionEvent(s.display, -1, C.int(x), C.int(y), 0)
	C.XFlush(s.display)
}

func (s *x11Screen) button(down bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	state := C.int(0)
	if down {
		state = 1
	}
	C.XTestFakeButtonEvent(s.display, 1, state, 0)
	C.XFlush(s.display)
}

func (s *x11Screen) close() { C.XCloseDisplay(s.display) }
