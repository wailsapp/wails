//go:build android

// Package egltest gives an Android test what GLSurfaceView gives a window: an
// OpenGL ES 3 context, current on the calling thread, drawing to an offscreen
// surface.
package egltest

/*
#cgo LDFLAGS: -lEGL
#include <EGL/egl.h>

static int makeCurrent(int width, int height) {
	EGLDisplay display = eglGetDisplay(EGL_DEFAULT_DISPLAY);
	if (display == EGL_NO_DISPLAY || !eglInitialize(display, NULL, NULL)) {
		return 1;
	}
	EGLint configAttributes[] = {
		EGL_RENDERABLE_TYPE, EGL_OPENGL_ES3_BIT, EGL_SURFACE_TYPE, EGL_PBUFFER_BIT,
		EGL_RED_SIZE, 8, EGL_GREEN_SIZE, 8, EGL_BLUE_SIZE, 8, EGL_ALPHA_SIZE, 8, EGL_STENCIL_SIZE, 8,
		EGL_NONE,
	};
	EGLConfig config;
	EGLint count = 0;
	if (!eglChooseConfig(display, configAttributes, &config, 1, &count) || count == 0) {
		return 2;
	}
	EGLint surfaceAttributes[] = {EGL_WIDTH, width, EGL_HEIGHT, height, EGL_NONE};
	EGLSurface surface = eglCreatePbufferSurface(display, config, surfaceAttributes);
	EGLint contextAttributes[] = {EGL_CONTEXT_CLIENT_VERSION, 3, EGL_NONE};
	EGLContext context = eglCreateContext(display, config, EGL_NO_CONTEXT, contextAttributes);
	if (surface == EGL_NO_SURFACE || context == EGL_NO_CONTEXT) {
		return 3;
	}
	return eglMakeCurrent(display, surface, surface, context) ? 0 : 4;
}
*/
import "C"

import "fmt"

// MakeCurrent makes a context current on this thread, which the caller keeps
// with runtime.LockOSThread.
func MakeCurrent(width, height int) error {
	if step := C.makeCurrent(C.int(width), C.int(height)); step != 0 {
		return fmt.Errorf("egltest: no OpenGL ES 3 context (step %d)", step)
	}
	return nil
}
