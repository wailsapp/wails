//go:build cef && windows

#include <windows.h>

#include <stdlib.h>
#include <string.h>

#include "cef_shim_common.h"

#include "cef_shim_windows.h"

#include "include/capi/cef_app_capi.h"
#include "include/capi/cef_browser_capi.h"
#include "include/capi/cef_client_capi.h"
#include "include/capi/cef_drag_handler_capi.h"
#include "include/capi/cef_frame_capi.h"
#include "include/capi/cef_keyboard_handler_capi.h"
#include "include/capi/cef_life_span_handler_capi.h"
#include "include/capi/cef_load_handler_capi.h"
#include "include/cef_api_hash.h"

// Implemented in Go.
extern void goCefContextInitialized(void);
extern void goCefBrowserCreated(unsigned int window_id);
extern void goCefLoadEnd(unsigned int window_id);
extern void goCefKeyDown(unsigned int window_id, unsigned int vkey, int ctrl,
                         int alt, int shift, int super);
extern void goCefDragEnter(unsigned int window_id, char** paths, int count);

typedef struct {
  HWND hwnd;               // the window Go created, which hosts the browser
  cef_browser_t* browser;  // NULL until on_after_created
  unsigned int window_id;
} wails_window_t;

// --- reference counting ---

// --- life span handler ---

typedef struct {
  cef_life_span_handler_t base;
  int ref_count;
  wails_window_t* win;
} wails_life_span_t;

REFCOUNT_IMPL(life_span, wails_life_span_t, free)

static void CEF_CALLBACK life_span_on_after_created(
    cef_life_span_handler_t* self, cef_browser_t* browser) {
  wails_life_span_t* h = (wails_life_span_t*)self;
  // The window keeps the reference this callback was given, and gives it back
  // when it is destroyed.
  h->win->browser = browser;
  goCefBrowserCreated(h->win->window_id);
}

static wails_life_span_t* life_span_create(wails_window_t* win) {
  wails_life_span_t* h =
      (wails_life_span_t*)calloc(1, sizeof(wails_life_span_t));
  REFCOUNT_INIT(life_span, h, sizeof(cef_life_span_handler_t))
  h->win = win;
  h->base.on_after_created = life_span_on_after_created;
  return h;
}

// --- load handler ---

typedef struct {
  cef_load_handler_t base;
  int ref_count;
  wails_window_t* win;
} wails_load_handler_t;

REFCOUNT_IMPL(load_handler, wails_load_handler_t, free)

static void CEF_CALLBACK load_handler_on_load_end(cef_load_handler_t* self,
                                                  cef_browser_t* browser,
                                                  cef_frame_t* frame,
                                                  int httpStatusCode) {
  wails_load_handler_t* h = (wails_load_handler_t*)self;
  // Only the main frame signals that the page, and with it the Wails
  // JavaScript runtime, has finished loading.
  if (frame != NULL && frame->is_main(frame)) {
    goCefLoadEnd(h->win->window_id);
  }
  CEF_RELEASE(frame);
  CEF_RELEASE(browser);
}

static wails_load_handler_t* load_handler_create(wails_window_t* win) {
  wails_load_handler_t* h =
      (wails_load_handler_t*)calloc(1, sizeof(wails_load_handler_t));
  REFCOUNT_INIT(load_handler, h, sizeof(cef_load_handler_t))
  h->win = win;
  h->base.on_load_end = load_handler_on_load_end;
  return h;
}

// --- keyboard handler ---

typedef struct {
  cef_keyboard_handler_t base;
  int ref_count;
  wails_window_t* win;
} wails_keyboard_handler_t;

REFCOUNT_IMPL(keyboard_handler, wails_keyboard_handler_t, free)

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

  goCefKeyDown(h->win->window_id, (unsigned int)event->windows_key_code,
               (event->modifiers & EVENTFLAG_CONTROL_DOWN) != 0,
               (event->modifiers & EVENTFLAG_ALT_DOWN) != 0,
               (event->modifiers & EVENTFLAG_SHIFT_DOWN) != 0,
               (event->modifiers & EVENTFLAG_COMMAND_DOWN) != 0);

  // Not handled: whether a binding matched is decided in Go, after this
  // returns, and the system webview backend does not swallow the key either.
  return 0;
}

static wails_keyboard_handler_t* keyboard_handler_create(wails_window_t* win) {
  wails_keyboard_handler_t* h =
      (wails_keyboard_handler_t*)calloc(1, sizeof(wails_keyboard_handler_t));
  REFCOUNT_INIT(keyboard_handler, h, sizeof(cef_keyboard_handler_t))
  h->win = win;
  h->base.on_key_event = keyboard_handler_on_key_event;
  return h;
}

// --- drag handler ---

typedef struct {
  cef_drag_handler_t base;
  int ref_count;
  wails_window_t* win;
} wails_drag_handler_t;

REFCOUNT_IMPL(drag_handler, wails_drag_handler_t, free)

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

  goCefDragEnter(h->win->window_id, paths, (int)count);

  for (size_t i = 0; i < count; i++) {
    free(paths[i]);
  }
  free(paths);

  // Not handled: returning non-zero cancels the drag, and the page still has
  // to see the drop for its own listeners to run.
  CEF_RELEASE(dragData);
  return 0;
}

static wails_drag_handler_t* drag_handler_create(wails_window_t* win) {
  wails_drag_handler_t* h =
      (wails_drag_handler_t*)calloc(1, sizeof(wails_drag_handler_t));
  REFCOUNT_INIT(drag_handler, h, sizeof(cef_drag_handler_t))
  h->win = win;
  h->base.on_drag_enter = drag_handler_on_drag_enter;
  return h;
}

// --- client ---

typedef struct {
  cef_client_t base;
  int ref_count;
  wails_life_span_t* life_span;
  wails_load_handler_t* load_handler;
  wails_keyboard_handler_t* keyboard_handler;
  wails_drag_handler_t* drag_handler;
} wails_client_t;

REFCOUNT_IMPL(client, wails_client_t, free)

static cef_life_span_handler_t* CEF_CALLBACK client_get_life_span_handler(
    cef_client_t* self) {
  wails_client_t* c = (wails_client_t*)self;
  c->life_span->base.base.add_ref(&c->life_span->base.base);
  return &c->life_span->base;
}

static cef_load_handler_t* CEF_CALLBACK client_get_load_handler(
    cef_client_t* self) {
  wails_client_t* c = (wails_client_t*)self;
  c->load_handler->base.base.add_ref(&c->load_handler->base.base);
  return &c->load_handler->base;
}

static cef_keyboard_handler_t* CEF_CALLBACK client_get_keyboard_handler(
    cef_client_t* self) {
  wails_client_t* c = (wails_client_t*)self;
  c->keyboard_handler->base.base.add_ref(&c->keyboard_handler->base.base);
  return &c->keyboard_handler->base;
}

static cef_drag_handler_t* CEF_CALLBACK client_get_drag_handler(
    cef_client_t* self) {
  wails_client_t* c = (wails_client_t*)self;
  c->drag_handler->base.base.add_ref(&c->drag_handler->base.base);
  return &c->drag_handler->base;
}

static cef_client_t* client_create(wails_window_t* win) {
  wails_client_t* c = (wails_client_t*)calloc(1, sizeof(wails_client_t));
  REFCOUNT_INIT(client, c, sizeof(cef_client_t))
  c->life_span = life_span_create(win);
  c->load_handler = load_handler_create(win);
  c->keyboard_handler = keyboard_handler_create(win);
  c->drag_handler = drag_handler_create(win);
  c->base.get_life_span_handler = client_get_life_span_handler;
  c->base.get_load_handler = client_get_load_handler;
  c->base.get_keyboard_handler = client_get_keyboard_handler;
  c->base.get_drag_handler = client_get_drag_handler;
  return &c->base;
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

void wails_cef_run_message_loop(void) { cef_run_message_loop(); }
void wails_cef_quit_message_loop(void) { cef_quit_message_loop(); }
void wails_cef_shutdown(void) { cef_shutdown(); }

// --- windows ---

void* wails_cef_window_register(unsigned int window_id, void* hwnd) {
  wails_window_t* pw = (wails_window_t*)calloc(1, sizeof(wails_window_t));
  pw->window_id = window_id;
  pw->hwnd = (HWND)hwnd;
  return pw;
}

void wails_cef_window_release(void* handle) {
  wails_window_t* pw = (wails_window_t*)handle;
  if (pw == NULL) return;
  free(pw);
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

  cef_browser_settings_t browser_settings = {0};
  browser_settings.size = sizeof(cef_browser_settings_t);

  cef_string_t cef_url = {0};
  set_str(&cef_url, url);

  // Asynchronous creation; on_after_created delivers the browser.
  int ok = cef_browser_host_create_browser(&window_info, client_create(pw),
                                           &cef_url, &browser_settings, NULL,
                                           NULL);
  cef_string_clear(&cef_url);
  return ok;
}

// browser_host returns the browser's host with a reference held; the caller
// releases it.
static cef_browser_host_t* browser_host(wails_window_t* pw) {
  if (pw == NULL || pw->browser == NULL) return NULL;
  return pw->browser->get_host(pw->browser);
}

void wails_cef_browser_destroy(void* handle) {
  wails_window_t* pw = (wails_window_t*)handle;
  if (pw == NULL || pw->browser == NULL) return;
  cef_browser_host_t* host = browser_host(pw);
  if (host != NULL) {
    host->close_browser(host, 1);
    host->base.release(&host->base);
  }
  pw->browser->base.release(&pw->browser->base);
  pw->browser = NULL;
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
  if (pw == NULL || pw->browser == NULL) return;
  cef_frame_t* frame = pw->browser->get_main_frame(pw->browser);
  if (frame == NULL) return;
  cef_string_t cef_url = {0};
  set_str(&cef_url, url);
  frame->load_url(frame, &cef_url);
  cef_string_clear(&cef_url);
  frame->base.release(&frame->base);
}

void wails_cef_exec_js(void* handle, const char* code) {
  wails_window_t* pw = (wails_window_t*)handle;
  if (pw == NULL || pw->browser == NULL) return;
  cef_frame_t* frame = pw->browser->get_main_frame(pw->browser);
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
  if (pw == NULL || pw->browser == NULL) return;
  if (ignore_cache) {
    pw->browser->reload_ignore_cache(pw->browser);
  } else {
    pw->browser->reload(pw->browser);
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
