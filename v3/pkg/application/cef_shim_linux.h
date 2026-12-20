//go:build cef && linux

#ifndef WAILS_CEF_SHIM_LINUX_H
#define WAILS_CEF_SHIM_LINUX_H

// The Linux shim sits between Wails' platform layer and CEF.
//
// Unlike the Windows shim, the window itself lives here rather than in Go: the
// default Linux backend is Go talking to GTK through cgo anyway, and the
// browser has to be parented to an X window that this file creates, so keeping
// the window and the browser together avoids handing raw XIDs back and forth.
//
// The toolkit is GTK4, matching the default Linux build. CEF is X11-only, so
// GDK is pinned to its X11 backend, and the browser is parented to an X child
// window created here with the display's default visual - CEF silently
// declines to create its browser under a parent with any other visual.

// --- process lifecycle ----------------------------------------------------

int wails_cef_execute_process(int argc, char** argv);
int wails_cef_initialize(int argc, char** argv, const char* subprocess_path,
                         const char* cache_path, int devtools,
                         const char* log_file);
void wails_cef_run_message_loop(void);
// wails_cef_quit_message_loop ends the loop when every browser has gone, or at
// once if force is set. The application's windows must be closed first.
void wails_cef_quit_message_loop(int force);
void wails_cef_shutdown(void);

// wails_cef_init_application starts GTK. Wails creates windows during startup,
// before the CEF message loop exists, so GTK has to be up by then.
void wails_cef_init_application(void);

// wails_cef_dispatch runs a stored Go function on the main thread. It posts to
// the default GMainContext, which is the same context CEF's message loop
// services, so there is one loop rather than two.
void wails_cef_dispatch(unsigned int id);

// wails_cef_set_event_ids hands the shim Wails' window event numbering, so the
// C side does not duplicate the constants in pkg/events.
void wails_cef_set_event_ids(unsigned int did_resize, unsigned int focus_in,
                             unsigned int focus_out, unsigned int delete_event);

// --- windows --------------------------------------------------------------
//
// All of these must be called on the main thread.

// wails_cef_window_create makes the GTK4 toplevel and the X child the browser
// will be parented to, and returns the handle the calls below take.
void* wails_cef_window_create(unsigned int window_id, int width, int height,
                              const char* title, int frameless);
// wails_cef_window_destroy closes the window and its browser. The handle must
// not be used after it.
void wails_cef_window_destroy(void* win);

// wails_cef_browser_create attaches a browser to the window's X child.
// Creation is asynchronous; goCefBrowserCreated reports it.
int wails_cef_browser_create(void* win, const char* url);
void wails_cef_browser_set_focus(void* win, int focus);

// --- window properties ----------------------------------------------------

// wails_cef_window_enable_drops accepts dropped files on the window, and
// wails_cef_window_claim_drops takes XDND away from the browser so that they
// arrive. Both are only used when the application asked for file drops.
void wails_cef_window_enable_drops(void* win);
void wails_cef_window_claim_drops(void* win);

void wails_cef_window_set_title(void* win, const char* title);
void wails_cef_window_set_size(void* win, int width, int height);
void wails_cef_window_get_size(void* win, int* width, int* height);
void wails_cef_window_set_position(void* win, int x, int y);
void wails_cef_window_get_position(void* win, int* x, int* y);
void wails_cef_window_set_min_size(void* win, int width, int height);
void wails_cef_window_set_max_size(void* win, int width, int height);
void wails_cef_window_show(void* win);
void wails_cef_window_hide(void* win);
int wails_cef_window_is_visible(void* win);
void wails_cef_window_minimise(void* win);
int wails_cef_window_is_minimised(void* win);
void wails_cef_window_unminimise(void* win);
void wails_cef_window_maximise(void* win);
void wails_cef_window_unmaximise(void* win);
int wails_cef_window_is_maximised(void* win);
void wails_cef_window_fullscreen(void* win);
void wails_cef_window_unfullscreen(void* win);
int wails_cef_window_is_fullscreen(void* win);
void wails_cef_window_set_resizable(void* win, int resizable);
// wails_cef_window_set_frameless takes the window manager's decorations away,
// or gives them back.
void wails_cef_window_set_frameless(void* win, int frameless);
// wails_cef_window_begin_moveresize hands the drag to the window manager.
// direction is the _NET_WM_MOVERESIZE code: 0-7 are the resize edges starting
// at top-left and going clockwise, 8 is a move.
void wails_cef_window_begin_moveresize(void* win, int direction);
void wails_cef_window_set_always_on_top(void* win, int on_top);
void wails_cef_window_center(void* win);
void wails_cef_window_focus(void* win);
int wails_cef_window_is_focused(void* win);
void wails_cef_window_set_background_colour(void* win, int r, int g, int b,
                                            int a);
// wails_cef_window_xid returns the toplevel's X window id, which is what the
// public NativeWindow handle exposes on this platform.
unsigned long wails_cef_window_xid(void* win);

// --- menus ----------------------------------------------------------------
//
// Menus are GMenu models whose items are bound to actions in one application
// wide action group, which is how GTK4 does menus: the widgets are built from
// the model rather than assembled by hand. Clicking an item activates its
// action, and goCefMenuItemClicked reports the item id back to Go.

void* wails_cef_menu_new(void);
void wails_cef_menu_unref(void* menu);

void wails_cef_menu_append_item(void* menu, const char* label,
                                unsigned int item_id, const char* accelerator,
                                int enabled);
void wails_cef_menu_append_check(void* menu, const char* label,
                                 unsigned int item_id, int checked,
                                 const char* accelerator, int enabled);
void wails_cef_menu_append_radio(void* menu, const char* label,
                                 unsigned int item_id, unsigned int group_id,
                                 int checked, const char* accelerator,
                                 int enabled);
void wails_cef_menu_append_submenu(void* menu, const char* label,
                                   void* submenu);
// A separator in a GMenu is the boundary between sections rather than an item.
void wails_cef_menu_append_section(void* menu, void* section);

void wails_cef_menu_set_enabled(unsigned int item_id, int enabled);
void wails_cef_menu_set_checked(unsigned int item_id, int checked);
void wails_cef_menu_set_radio(unsigned int group_id, unsigned int item_id);

// wails_cef_window_set_menubar puts a menu bar above the browser, or removes
// it when menu is NULL. The browser area shrinks to make room.
void wails_cef_window_set_menubar(void* win, void* menu);
void wails_cef_window_set_menubar_visible(void* win, int visible);
int wails_cef_window_menubar_visible(void* win);

// wails_cef_window_context_menu pops a menu up over the browser, at a point
// given in browser coordinates.
void wails_cef_window_context_menu(void* win, void* menu, int x, int y);

// --- browser operations ---------------------------------------------------

void wails_cef_browser_load_url(void* win, const char* url);
void wails_cef_exec_js(void* win, const char* code);
void wails_cef_reload(void* win, int ignore_cache);
void wails_cef_open_devtools(void* win);
double wails_cef_get_zoom(void* win);
void wails_cef_set_zoom(void* win, double level);

// --- screens --------------------------------------------------------------

// wails_cef_screen_count and wails_cef_screen_at fill in the display geometry
// GDK reports. Wails' screen manager caches the result.
int wails_cef_screen_count(void);
int wails_cef_screen_at(int index, int* x, int* y, int* width, int* height,
                        int* wx, int* wy, int* wwidth, int* wheight,
                        double* scale, int* primary, char* name, int name_len);

// --- dialogs --------------------------------------------------------------
//
// Both kinds are asynchronous in GTK4, which suits Wails: a message dialog
// reports the button through goCefDialogButton, and a file dialog reports each
// chosen path through goCefFilePath followed by goCefFileDone.

void wails_cef_dialog_message(void* win, unsigned int request_id,
                              const char* title, const char* message,
                              const char* const* buttons, int button_count,
                              int default_button, int cancel_button);

// wails_cef_dialog_file drives all five shapes GtkFileDialog offers: open one,
// open several, pick a folder, pick several folders, and save.
void wails_cef_dialog_file(void* win, unsigned int request_id,
                           const char* title, const char* accept_label,
                           const char* directory, const char* filename,
                           const char* const* filter_names,
                           const char* const* filter_patterns,
                           int filter_count, int save, int multiple,
                           int folder);

// --- clipboard ------------------------------------------------------------

int wails_cef_clipboard_set_text(const char* text);
// wails_cef_clipboard_text returns a copy the caller must free, or NULL.
char* wails_cef_clipboard_text(void);

// --- appearance -----------------------------------------------------------

int wails_cef_is_dark_mode(void);

#endif
