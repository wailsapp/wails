//go:build cef && windows

#ifndef WAILS_CEF_SHIM_WINDOWS_H
#define WAILS_CEF_SHIM_WINDOWS_H

// The Windows shim is deliberately smaller than the macOS one. Wails' Windows
// platform layer is already Go talking to w32, so the window itself - its
// class, its styles, its WndProc and everything reported from it - stays in
// Go, and this file only does what has to be done through CEF's C API.

// Process lifecycle.

int wails_cef_execute_process(void);
int wails_cef_initialize(const char* subprocess_path, const char* cache_path,
                         const char* resources_dir, const char* locales_dir,
                         int devtools, const char* log_file);
void wails_cef_run_message_loop(void);
// wails_cef_quit_message_loop ends the loop when every browser has gone, or at
// once if force is set. The application's windows must be closed first.
void wails_cef_quit_message_loop(int force);
void wails_cef_shutdown(void);

// Windows. A window here is the Go-created HWND plus the browser attached to
// it; all of these must be called on the main thread.

// wails_cef_window_register records an HWND created in Go and returns the
// handle the calls below take.
void* wails_cef_window_register(unsigned int window_id, void* hwnd);
// wails_cef_window_destroy destroys the HWND and the browser in it. The handle
// must not be used after it.
void wails_cef_window_destroy(void* win);
// wails_cef_window_gone says that Windows is destroying the HWND already.
void wails_cef_window_gone(void* win);

// wails_cef_browser_create attaches a browser to the window's client area.
// Creation is asynchronous; goCefBrowserCreated reports it.
int wails_cef_browser_create(void* win, int width, int height, const char* url);

// wails_cef_browser_resize keeps the browser's child window filling the
// client area. Called from the window's WM_SIZE.
void wails_cef_browser_resize(void* win, int width, int height);
// wails_cef_browser_set_focus tells CEF whether the browser is on screen and
// focused. Chromium only paints a browser it believes is visible.
void wails_cef_browser_set_focus(void* win, int focus);
// wails_cef_browser_window returns the HWND CEF created for the browser, 0 if
// there is none yet.
void* wails_cef_browser_window(void* win);

// Browser operations.
void wails_cef_browser_load_url(void* win, const char* url);
void wails_cef_exec_js(void* win, const char* code);
void wails_cef_reload(void* win, int ignore_cache);
void wails_cef_open_devtools(void* win);
double wails_cef_get_zoom(void* win);
void wails_cef_set_zoom(void* win, double level);

#endif
