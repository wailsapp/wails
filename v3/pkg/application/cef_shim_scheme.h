//go:build cef

#ifndef WAILS_CEF_SHIM_SCHEME_H
#define WAILS_CEF_SHIM_SCHEME_H

// What cef_scheme.go calls to answer CEF. This header does not need the CEF
// headers. Each call gives back the reference Go holds to the callback, so a
// callback is passed to exactly one of them, once. They can be called from any
// thread.

// The response status and headers are ready to be asked for.
void wails_cef_open_continue(void* callback);
// The request was cancelled before that.
void wails_cef_open_drop(void* callback);
// The buffer of a pending read holds bytes of data. 0 is the end of the body.
void wails_cef_read_continue(void* callback, int bytes);
// The request was cancelled while the read was pending.
void wails_cef_read_drop(void* callback);

#endif
