//go:build cef && darwin

#ifndef WAILS_CEF_SHIM_DARWIN_H
#define WAILS_CEF_SHIM_DARWIN_H

// Process lifecycle.

// wails_cef_init_application creates the shared NSApplication. It must run
// before anything touches NSApp, and before CEF is initialised.
void wails_cef_init_application(void);

int wails_cef_execute_process(int argc, char** argv);
int wails_cef_initialize(int argc, char** argv, const char* framework_dir,
                         const char* main_bundle, const char* subprocess_path,
                         const char* cache_path, int devtools,
                         const char* log_file);
void wails_cef_run_message_loop(void);
// wails_cef_quit_message_loop ends the loop when every browser has gone, or at
// once if force is set. The application's windows must be closed first.
void wails_cef_quit_message_loop(int force);
void wails_cef_shutdown(void);

// wails_cef_dispatch schedules goCefMainThreadCallback(id) on the main thread.
void wails_cef_dispatch(unsigned int id);

// Windows. All functions must be called on the main thread.
void* wails_cef_window_create(unsigned int window_id, int width, int height,
                              const char* title, int frameless, int resizable);
int wails_cef_browser_create(void* win, const char* url);
void wails_cef_window_destroy(void* win);

void wails_cef_window_set_title(void* win, const char* title);
void wails_cef_window_set_size(void* win, int width, int height);
void wails_cef_window_get_size(void* win, int* width, int* height);
void wails_cef_window_set_min_size(void* win, int width, int height);
void wails_cef_window_set_max_size(void* win, int width, int height);
void wails_cef_window_set_position(void* win, int x, int y);
void wails_cef_window_get_position(void* win, int* x, int* y);
void wails_cef_window_center(void* win);
void wails_cef_window_show(void* win);
void wails_cef_window_hide(void* win);
void wails_cef_window_focus(void* win);
int wails_cef_window_is_visible(void* win);
int wails_cef_window_is_focused(void* win);
void wails_cef_window_minimise(void* win);
void wails_cef_window_unminimise(void* win);
int wails_cef_window_is_minimised(void* win);
void wails_cef_window_maximise(void* win);
void wails_cef_window_unmaximise(void* win);
int wails_cef_window_is_maximised(void* win);
void wails_cef_window_fullscreen(void* win);
void wails_cef_window_unfullscreen(void* win);
int wails_cef_window_is_fullscreen(void* win);
void wails_cef_window_set_always_on_top(void* win, int on_top);
void wails_cef_window_set_background_colour(void* win, int r, int g, int b, int a);
// Makes the window and the page's default background transparent, so that
// whatever is behind the window shows through. Call before
// wails_cef_browser_create.
void wails_cef_window_set_transparent(void* win);
// Puts an NSVisualEffectView behind the browser and creates the browser with
// a transparent background. material is an NSVisualEffectMaterial; 0 leaves
// AppKit's default. Call before wails_cef_browser_create.
void wails_cef_window_set_translucent(void* win, int material);
void* wails_cef_window_native_handle(void* win);
// Tells CEF whether the browser is on screen and focused.
void wails_cef_browser_set_focus(void* win, int focus);

// Menus. Both NSMenus are built by the shared darwin menu code.
void wails_cef_set_application_menu(void* menu);
void wails_cef_window_show_menu(void* win, void* menu, int x, int y);
const char* wails_cef_titlebar_double_click_preference(void);
void wails_cef_window_start_drag(void* win);
void wails_cef_window_set_frameless(void* win, int frameless);

// Passes the arguments of later launches with this id to Go.
void wails_cef_listen_for_second_instance(const char* unique_id);

// Appearance.
int wails_cef_is_dark_mode(void);

// Returns the Wails window ID of the key (or main) window, 0 if none.
unsigned int wails_cef_current_window_id(void);


// Browser operations.
void wails_cef_browser_load_url(void* win, const char* url);
void wails_cef_exec_js(void* win, const char* code);
void wails_cef_reload(void* win, int ignore_cache);
void wails_cef_open_devtools(void* win);
double wails_cef_get_zoom(void* win);
void wails_cef_set_zoom(void* win, double level);

#endif
