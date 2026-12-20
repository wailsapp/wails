//go:build cef && !server && windows

#include <windows.h>

#include <stdlib.h>
#include <string.h>

#include "cef_shim_common.h"

#include "cef_shim_windows.h"

#include "include/capi/cef_app_capi.h"
#include "include/capi/cef_frame_capi.h"
#include "include/cef_api_hash.h"

// Implemented in Go.
extern void goCefContextInitialized(void);
extern void goCefKeyDown(unsigned int window_id, unsigned int vkey, int ctrl,
                         int alt, int shift, int super);
extern void goCefDragEnter(unsigned int window_id, char** paths, int count);

typedef struct {
  wails_window_base_t base;
  HWND hwnd;  // the window Go created, which hosts the browser
} wails_window_t;

// --- reference counting ---

// --- keyboard handler ---

typedef struct {
  cef_keyboard_handler_t base;
  int ref_count;
  wails_window_t* win;
} wails_keyboard_handler_t;

static void keyboard_handler_destroy(wails_keyboard_handler_t* h) {
  wails_window_unref(&h->win->base);
  free(h);
}

REFCOUNT_IMPL(keyboard_handler, wails_keyboard_handler_t, keyboard_handler_destroy)

// Key bindings are dispatched from on_key_event rather than on_pre_key_event
// so that the page gets first refusal, which is what the system webview
// backend gives it: there, WM_KEYDOWN only reaches the window once WebView2
// has declined the key. A binding therefore does not fire while the user is
// typing into a field that wants the same key.
//
// The modifiers come from the event rather than from the keyboard state,
// because by the time this runs the renderer has already had the key and the
// user may have let go. Naming is done in Go, by the same code the system
// webview backend uses.
static int CEF_CALLBACK keyboard_handler_on_key_event(
    cef_keyboard_handler_t* self, cef_browser_t* browser,
    const cef_key_event_t* event, cef_event_handle_t os_event) {
  CEF_RELEASE(browser);
  wails_keyboard_handler_t* h = (wails_keyboard_handler_t*)self;
  if (event == NULL) return 0;
  // A single press also arrives as a char event, which would fire the binding
  // twice.
  if (event->type != KEYEVENT_RAWKEYDOWN) return 0;

  goCefKeyDown(h->win->base.window_id, (unsigned int)event->windows_key_code,
               (event->modifiers & EVENTFLAG_CONTROL_DOWN) != 0,
               (event->modifiers & EVENTFLAG_ALT_DOWN) != 0,
               (event->modifiers & EVENTFLAG_SHIFT_DOWN) != 0,
               (event->modifiers & EVENTFLAG_COMMAND_DOWN) != 0);

  // Not handled: whether a binding matched is decided in Go, after this
  // returns, and the system webview backend does not swallow the key either.
  return 0;
}

static cef_keyboard_handler_t* keyboard_handler_create(wails_window_t* win) {
  wails_keyboard_handler_t* h =
      (wails_keyboard_handler_t*)calloc(1, sizeof(wails_keyboard_handler_t));
  REFCOUNT_INIT(keyboard_handler, h, sizeof(cef_keyboard_handler_t))
  h->win = win;
  wails_window_ref(&win->base);
  h->base.on_key_event = keyboard_handler_on_key_event;
  return &h->base;
}

// --- drag handler ---

typedef struct {
  cef_drag_handler_t base;
  int ref_count;
  wails_window_t* win;
} wails_drag_handler_t;

static void drag_handler_destroy(wails_drag_handler_t* h) {
  wails_window_unref(&h->win->base);
  free(h);
}

REFCOUNT_IMPL(drag_handler, wails_drag_handler_t, drag_handler_destroy)

// Called when a drag enters the browser. The file paths are only available
// here - the DOM drop event carries File objects, which have no path - so hand
// them to Go now and let the drop event supply the coordinates.
//
// This runs on the CEF UI thread inside CEF's own drag handling. Nothing here
// may call back into CEF; the Go side defers that, and doing it inline broke
// drag and drop outright on macOS twice.
static int CEF_CALLBACK drag_handler_on_drag_enter(
    cef_drag_handler_t* self, cef_browser_t* browser, cef_drag_data_t* dragData,
    cef_drag_operations_mask_t mask) {
  CEF_RELEASE(browser);
  wails_drag_handler_t* h = (wails_drag_handler_t*)self;

  if (dragData == NULL || !dragData->is_file(dragData)) {
    CEF_RELEASE(dragData);
    return 0;
  }

  // get_file_names returns display names; only get_file_paths gives the
  // absolute paths the drop event has to report.
  cef_string_list_t names = cef_string_list_alloc();
  dragData->get_file_paths(dragData, names);
  size_t count = cef_string_list_size(names);

  char** paths = count ? (char**)calloc(count, sizeof(char*)) : NULL;
  for (size_t i = 0; i < count; i++) {
    cef_string_t value = {0};
    cef_string_list_value(names, i, &value);
    cef_string_utf8_t utf8 = {0};
    cef_string_utf16_to_utf8(value.str, value.length, &utf8);
    paths[i] = _strdup(utf8.str ? utf8.str : "");
    cef_string_utf8_clear(&utf8);
    cef_string_clear(&value);
  }
  cef_string_list_free(names);

  goCefDragEnter(h->win->base.window_id, paths, (int)count);

  for (size_t i = 0; i < count; i++) {
    free(paths[i]);
  }
  free(paths);

  // Not handled: returning non-zero cancels the drag, and the page still has
  // to see the drop for its own listeners to run.
  CEF_RELEASE(dragData);
  return 0;
}

static cef_drag_handler_t* drag_handler_create(wails_window_t* win) {
  wails_drag_handler_t* h =
      (wails_drag_handler_t*)calloc(1, sizeof(wails_drag_handler_t));
  REFCOUNT_INIT(drag_handler, h, sizeof(cef_drag_handler_t))
  h->win = win;
  wails_window_ref(&win->base);
  h->base.on_drag_enter = drag_handler_on_drag_enter;
  return &h->base;
}

static cef_client_t* client_create(wails_window_t* win) {
  return wails_client_create(&win->base, drag_handler_create(win),
                             keyboard_handler_create(win));
}

// --- browser process handler and app ---

typedef struct {
  cef_browser_process_handler_t base;
  int ref_count;
} wails_bph_t;

REFCOUNT_IMPL(bph, wails_bph_t, free)

static void CEF_CALLBACK bph_on_context_initialized(
    cef_browser_process_handler_t* self) {
  wails_cef_register_scheme();
  goCefContextInitialized();
}

// CEF calls this in the first process when a second one was started on the same
// profile directory. Its default is to open a plain Chromium window, which Wails
// knows nothing about and which keeps the application alive after Quit. Returning
// 1 says the launch was dealt with. cef_profile.go gives each process a profile
// of its own, so this is only reached if that could not be done.
static int CEF_CALLBACK bph_on_already_running_app_relaunch(
    cef_browser_process_handler_t* self, cef_command_line_t* command_line,
    const cef_string_t* current_directory) {
  CEF_RELEASE(command_line);
  return 1;
}

static wails_bph_t* bph_create(void) {
  wails_bph_t* h = (wails_bph_t*)calloc(1, sizeof(wails_bph_t));
  REFCOUNT_INIT(bph, h, sizeof(cef_browser_process_handler_t))
  h->base.on_context_initialized = bph_on_context_initialized;
  h->base.on_already_running_app_relaunch =
      bph_on_already_running_app_relaunch;
  return h;
}

typedef struct {
  cef_app_t base;
  int ref_count;
  wails_bph_t* bph;
} wails_app_t;

REFCOUNT_IMPL(app, wails_app_t, free)

// on_register_custom_schemes must run in every process, browser and subprocess
// alike, or the renderer will not treat wails:// as a real origin.
static void CEF_CALLBACK app_on_register_custom_schemes(
    cef_app_t* self, cef_scheme_registrar_t* registrar) {
  cef_string_t scheme = {0};
  set_str(&scheme, WAILS_SCHEME);
  registrar->add_custom_scheme(
      registrar, &scheme,
      CEF_SCHEME_OPTION_STANDARD | CEF_SCHEME_OPTION_SECURE |
          CEF_SCHEME_OPTION_CORS_ENABLED | CEF_SCHEME_OPTION_FETCH_ENABLED);
  cef_string_clear(&scheme);
}

static cef_browser_process_handler_t* CEF_CALLBACK
app_get_browser_process_handler(cef_app_t* self) {
  wails_app_t* a = (wails_app_t*)self;
  a->bph->base.base.add_ref(&a->bph->base.base);
  return &a->bph->base;
}

static cef_app_t* app_create(void) {
  wails_app_t* a = (wails_app_t*)calloc(1, sizeof(wails_app_t));
  REFCOUNT_INIT(app, a, sizeof(cef_app_t))
  a->bph = bph_create();
  a->base.get_browser_process_handler = app_get_browser_process_handler;
  a->base.on_register_custom_schemes = app_on_register_custom_schemes;
  return &a->base;
}

// --- process lifecycle ---

// configure_api pins the CEF API version. It must run before any other CEF
// call, in the browser process and in every subprocess.
static void configure_api(void) { cef_api_hash(CEF_API_VERSION, 0); }

// cef_main_args_t on Windows carries the module handle rather than an argc and
// argv: Chromium reads the command line from the OS itself.
static cef_main_args_t main_args(void) {
  cef_main_args_t args = {0};
  args.instance = GetModuleHandleW(NULL);
  return args;
}

int wails_cef_execute_process(void) {
  configure_api();
  cef_main_args_t args = main_args();
  // The app is passed here too: on_register_custom_schemes has to run in the
  // subprocesses as well as the browser process.
  return cef_execute_process(&args, app_create(), NULL);
}

int wails_cef_initialize(const char* subprocess_path, const char* cache_path,
                         const char* resources_dir, const char* locales_dir,
                         int devtools, const char* log_file) {
  configure_api();

  cef_main_args_t args = main_args();

  cef_settings_t settings = {0};
  settings.size = sizeof(cef_settings_t);
  settings.no_sandbox = 1;
  if (log_file != NULL && *log_file != '\0') {
    settings.log_severity = LOGSEVERITY_VERBOSE;
    set_str(&settings.log_file, log_file);
  } else {
    settings.log_severity = LOGSEVERITY_WARNING;
  }
  settings.external_message_pump = 0;
  settings.multi_threaded_message_loop = 0;
  if (devtools > 0) {
    settings.remote_debugging_port = devtools;
  }
  set_str(&settings.browser_subprocess_path, subprocess_path);
  set_str(&settings.root_cache_path, cache_path);
  set_str(&settings.resources_dir_path, resources_dir);
  set_str(&settings.locales_dir_path, locales_dir);

  // A NULL cef_app_t here reports success and then traps at browser creation.
  return cef_initialize(&args, &settings, app_create(), NULL);
}


// --- windows ---

static void close_native(wails_window_base_t* base) {
  wails_window_t* pw = (wails_window_t*)base;
  HWND hwnd = pw->hwnd;
  pw->hwnd = NULL;
  if (hwnd != NULL) DestroyWindow(hwnd);
}

void* wails_cef_window_register(unsigned int window_id, void* hwnd) {
  wails_window_t* pw = (wails_window_t*)calloc(1, sizeof(wails_window_t));
  pw->base.ref_count = 1;
  pw->base.window_id = window_id;
  pw->base.close_native = close_native;
  pw->hwnd = (HWND)hwnd;
  return pw;
}

void wails_cef_window_gone(void* handle) {
  ((wails_window_t*)handle)->hwnd = NULL;
}

void wails_cef_window_destroy(void* handle) {
  wails_window_t* pw = (wails_window_t*)handle;
  if (pw->base.creating && pw->hwnd != NULL) ShowWindow(pw->hwnd, SW_HIDE);
  wails_window_release(&pw->base);
}

int wails_cef_browser_create(void* handle, int width, int height,
                             const char* url) {
  wails_window_t* pw = (wails_window_t*)handle;
  if (pw == NULL) return 0;

  cef_window_info_t window_info = {0};
  window_info.size = sizeof(cef_window_info_t);
  window_info.parent_window = (cef_window_handle_t)pw->hwnd;
  window_info.style = WS_CHILD | WS_CLIPCHILDREN | WS_CLIPSIBLINGS | WS_VISIBLE;
  window_info.bounds.x = 0;
  window_info.bounds.y = 0;
  window_info.bounds.width = width;
  window_info.bounds.height = height;
  window_info.runtime_style = CEF_RUNTIME_STYLE_ALLOY;

  return wails_window_create_browser(&pw->base, &window_info, client_create(pw),
                                     url);
}

// browser_host returns the browser's host with a reference held; the caller
// releases it.
static cef_browser_host_t* browser_host(wails_window_t* pw) {
  return wails_window_host((wails_window_base_t*)pw);
}

void* wails_cef_browser_window(void* handle) {
  cef_browser_host_t* host = browser_host((wails_window_t*)handle);
  if (host == NULL) return NULL;
  cef_window_handle_t hwnd = host->get_window_handle(host);
  host->base.release(&host->base);
  return (void*)hwnd;
}

void wails_cef_browser_resize(void* handle, int width, int height) {
  HWND browser_hwnd = (HWND)wails_cef_browser_window(handle);
  if (browser_hwnd == NULL) return;
  // was_resized is off-screen rendering only; a windowed browser follows its
  // own HWND, so the child window is what has to be moved.
  SetWindowPos(browser_hwnd, NULL, 0, 0, width, height,
               SWP_NOZORDER | SWP_NOACTIVATE);
}

void wails_cef_browser_set_focus(void* handle, int focus) {
  cef_browser_host_t* host = browser_host((wails_window_t*)handle);
  if (host == NULL) return;
  host->set_focus(host, focus);
  host->base.release(&host->base);
}

// --- browser operations ---

void wails_cef_browser_load_url(void* handle, const char* url) {
  wails_window_t* pw = (wails_window_t*)handle;
  if (pw == NULL || pw->base.browser == NULL) return;
  cef_frame_t* frame = pw->base.browser->get_main_frame(pw->base.browser);
  if (frame == NULL) return;
  cef_string_t cef_url = {0};
  set_str(&cef_url, url);
  frame->load_url(frame, &cef_url);
  cef_string_clear(&cef_url);
  frame->base.release(&frame->base);
}

void wails_cef_exec_js(void* handle, const char* code) {
  wails_window_t* pw = (wails_window_t*)handle;
  if (pw == NULL || pw->base.browser == NULL) return;
  cef_frame_t* frame = pw->base.browser->get_main_frame(pw->base.browser);
  if (frame == NULL) return;
  cef_string_t script = {0};
  cef_string_t url = {0};
  set_str(&script, code);
  frame->execute_java_script(frame, &script, &url, 0);
  cef_string_clear(&script);
  cef_string_clear(&url);
  frame->base.release(&frame->base);
}

void wails_cef_reload(void* handle, int ignore_cache) {
  wails_window_t* pw = (wails_window_t*)handle;
  if (pw == NULL || pw->base.browser == NULL) return;
  if (ignore_cache) {
    pw->base.browser->reload_ignore_cache(pw->base.browser);
  } else {
    pw->base.browser->reload(pw->base.browser);
  }
}

void wails_cef_open_devtools(void* handle) {
  cef_browser_host_t* host = browser_host((wails_window_t*)handle);
  if (host == NULL) return;

  cef_window_info_t window_info = {0};
  window_info.size = sizeof(cef_window_info_t);
  window_info.style = WS_OVERLAPPEDWINDOW | WS_CLIPCHILDREN | WS_VISIBLE;
  window_info.bounds.x = CW_USEDEFAULT;
  window_info.bounds.y = CW_USEDEFAULT;
  window_info.bounds.width = CW_USEDEFAULT;
  window_info.bounds.height = CW_USEDEFAULT;
  window_info.runtime_style = CEF_RUNTIME_STYLE_ALLOY;

  cef_browser_settings_t settings = {0};
  settings.size = sizeof(cef_browser_settings_t);

  host->show_dev_tools(host, &window_info, NULL, &settings, NULL);
  host->base.release(&host->base);
}

double wails_cef_get_zoom(void* handle) {
  cef_browser_host_t* host = browser_host((wails_window_t*)handle);
  if (host == NULL) return 0;
  double level = host->get_zoom_level(host);
  host->base.release(&host->base);
  return level;
}

void wails_cef_set_zoom(void* handle, double level) {
  cef_browser_host_t* host = browser_host((wails_window_t*)handle);
  if (host == NULL) return;
  host->set_zoom_level(host, level);
  host->base.release(&host->base);
}
