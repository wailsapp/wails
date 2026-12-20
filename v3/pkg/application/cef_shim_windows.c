//go:build cef && windows

#include <windows.h>

#include <stdlib.h>
#include <string.h>

// CEF versions its API. The version must be pinned before the CEF headers are
// included, and configured in the library with cef_api_hash() before any other
// CEF call in every process, otherwise struct validation fails with
// "invalid version -1".
//
// This pins the floor (CEF_API_VERSION_MIN) rather than the ceiling, and for
// the same reason the macOS shim does: the struct layouts a given version
// describes are frozen, so building against the oldest supported version lets
// one Wails release work with any CEF distribution new enough to still offer
// it. The two shims must agree on the number.
#define CEF_API_VERSION 13300

#include "cef_shim_windows.h"

#include "include/capi/cef_app_capi.h"
#include "include/capi/cef_browser_capi.h"
#include "include/capi/cef_client_capi.h"
#include "include/capi/cef_drag_handler_capi.h"
#include "include/capi/cef_frame_capi.h"
#include "include/capi/cef_keyboard_handler_capi.h"
#include "include/capi/cef_life_span_handler_capi.h"
#include "include/capi/cef_load_handler_capi.h"
#include "include/capi/cef_resource_handler_capi.h"
#include "include/capi/cef_response_capi.h"
#include "include/capi/cef_scheme_capi.h"
#include "include/cef_api_hash.h"

// Implemented in Go.
extern void goCefContextInitialized(void);
extern void goCefBrowserCreated(unsigned int window_id);
extern void goCefLoadEnd(unsigned int window_id);
extern void goCefKeyDown(unsigned int window_id, unsigned int vkey, int ctrl,
                         int alt, int shift, int super);
extern void goCefDragEnter(unsigned int window_id, char** paths, int count);

// Asset requests are served in Go, in process. goCefServeRequest runs the
// request through the Wails asset server and returns an id the accessors
// below read the buffered response from; goCefReleaseResponse frees it.
extern int goCefServeRequest(const char* url, const char* method,
                             const char* headers, const void* body,
                             int body_len, int body_incomplete);
extern int goCefResponseStatus(int id);
extern const char* goCefResponseHeaders(int id);
extern const void* goCefResponseBody(int id, int* length);
extern void goCefReleaseResponse(int id);

typedef struct {
  HWND hwnd;               // the window Go created, which hosts the browser
  cef_browser_t* browser;  // NULL until on_after_created
  unsigned int window_id;
} wails_window_t;

static void set_str(cef_string_t* dest, const char* src) {
  if (src == NULL || *src == '\0') return;
  cef_string_utf8_to_utf16(src, strlen(src), dest);
}

// --- reference counting ---

// CEF hands a callback one reference to every object argument, and expects the
// callback to give it back. An argument that is not released stays in memory
// until the application exits; for a request, that includes its whole body.
// CEF_RELEASE returns that reference. A callback that keeps an argument keeps
// this reference instead of taking another.
#define CEF_RELEASE(object)                         \
  do {                                              \
    if ((object) != NULL) {                         \
      (object)->base.release(&(object)->base);      \
    }                                               \
  } while (0)

// Every CEF struct begins with cef_base_ref_counted_t. REFCOUNT_IMPL emits the
// four functions CEF requires for a heap allocated wrapper whose first member
// is the CEF struct and which carries an int ref_count.
#define REFCOUNT_IMPL(prefix, type)                                           \
  static void CEF_CALLBACK prefix##_add_ref(cef_base_ref_counted_t* self) {    \
    ((type*)self)->ref_count++;                                               \
  }                                                                           \
  static int CEF_CALLBACK prefix##_release(cef_base_ref_counted_t* self) {     \
    type* o = (type*)self;                                                    \
    if (--o->ref_count == 0) {                                                \
      free(o);                                                                \
      return 1;                                                               \
    }                                                                         \
    return 0;                                                                 \
  }                                                                           \
  static int CEF_CALLBACK prefix##_has_one_ref(cef_base_ref_counted_t* self) { \
    return ((type*)self)->ref_count == 1;                                     \
  }                                                                           \
  static int CEF_CALLBACK prefix##_has_at_least_one_ref(                      \
      cef_base_ref_counted_t* self) {                                         \
    return ((type*)self)->ref_count >= 1;                                     \
  }

#define REFCOUNT_INIT(prefix, obj, structsize)         \
  (obj)->ref_count = 1;                                \
  (obj)->base.base.size = structsize;                  \
  (obj)->base.base.add_ref = prefix##_add_ref;         \
  (obj)->base.base.release = prefix##_release;         \
  (obj)->base.base.has_one_ref = prefix##_has_one_ref; \
  (obj)->base.base.has_at_least_one_ref = prefix##_has_at_least_one_ref;

// --- life span handler ---

typedef struct {
  cef_life_span_handler_t base;
  int ref_count;
  wails_window_t* win;
} wails_life_span_t;

REFCOUNT_IMPL(life_span, wails_life_span_t)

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

REFCOUNT_IMPL(load_handler, wails_load_handler_t)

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

REFCOUNT_IMPL(keyboard_handler, wails_keyboard_handler_t)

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

REFCOUNT_IMPL(drag_handler, wails_drag_handler_t)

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

REFCOUNT_IMPL(client, wails_client_t)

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

// --- scheme handler ---

// WAILS_SCHEME serves the application's assets. Using a custom scheme rather
// than a loopback HTTP listener keeps the asset server, and with it every bound
// Go method behind /wails/runtime, unreachable from outside this process.
#define WAILS_SCHEME "wails"
#define WAILS_HOST "localhost"

static char* wails_str_to_utf8(cef_string_userfree_t src) {
  if (src == NULL) return NULL;
  cef_string_utf8_t out = {0};
  cef_string_utf16_to_utf8(src->str, src->length, &out);
  char* copy = out.str ? _strdup(out.str) : NULL;
  cef_string_utf8_clear(&out);
  cef_string_userfree_free(src);
  return copy;
}

typedef struct {
  cef_resource_handler_t base;
  int ref_count;
  int response_id;  // -1 until the request has been served
  int offset;
} wails_resource_t;

REFCOUNT_IMPL(resource, wails_resource_t)

static int CEF_CALLBACK resource_open(cef_resource_handler_t* self,
                                      cef_request_t* request,
                                      int* handle_request,
                                      cef_callback_t* callback) {
  wails_resource_t* r = (wails_resource_t*)self;

  char* url = wails_str_to_utf8(request->get_url(request));
  char* method = wails_str_to_utf8(request->get_method(request));

  // Collect any request body so POSTs to /wails/runtime carry their payload.
  void* body = NULL;
  int body_len = 0;
  // Chromium does not give the browser process the bytes of a Blob, a File or
  // a stream: such a body arrives as an element with no bytes in it. Go is told,
  // so that the request is refused rather than served with part of its body
  // missing. The page script in cef_bridge.go sends plain bytes instead.
  int body_incomplete = 0;
  cef_post_data_t* post = request->get_post_data(request);
  if (post != NULL) {
    body_incomplete = post->has_excluded_elements(post) != 0;
    size_t count = post->get_element_count(post);
    if (count > 0) {
      // get_elements takes the array as input as well as output: CEF wraps
      // whatever each slot already points at, so it must start zeroed.
      cef_post_data_element_t** elements = (cef_post_data_element_t**)calloc(
          count, sizeof(cef_post_data_element_t*));
      size_t n = count;
      post->get_elements(post, &n, elements);
      for (size_t i = 0; i < n; i++) {
        if (elements[i] == NULL) continue;
        if (elements[i]->get_type(elements[i]) != PDE_TYPE_BYTES) {
          body_incomplete = 1;
        }
        size_t sz = elements[i]->get_bytes_count(elements[i]);
        if (sz > 0) {
          body = realloc(body, body_len + sz);
          elements[i]->get_bytes(elements[i], sz, (char*)body + body_len);
          body_len += (int)sz;
        }
        elements[i]->base.release(&elements[i]->base);
      }
      free(elements);
    }
    post->base.release(&post->base);
  }

  // Flatten the request headers into "name\nvalue\n" pairs. The runtime
  // identifies itself with x-wails-client-id and x-wails-window-name.
  cef_string_multimap_t map = cef_string_multimap_alloc();
  request->get_header_map(request, map);
  size_t header_count = cef_string_multimap_size(map);
  size_t header_cap = 1;
  char* headers = (char*)calloc(header_cap, 1);
  for (size_t i = 0; i < header_count; i++) {
    cef_string_t key = {0};
    cef_string_t value = {0};
    cef_string_multimap_key(map, i, &key);
    cef_string_multimap_value(map, i, &value);

    cef_string_utf8_t key8 = {0};
    cef_string_utf8_t value8 = {0};
    cef_string_utf16_to_utf8(key.str, key.length, &key8);
    cef_string_utf16_to_utf8(value.str, value.length, &value8);

    if (key8.str != NULL && strchr(key8.str, '\n') == NULL &&
        (value8.str == NULL || strchr(value8.str, '\n') == NULL)) {
      size_t add = strlen(key8.str) + (value8.str ? strlen(value8.str) : 0) + 2;
      headers = (char*)realloc(headers, header_cap + add);
      strcat(headers, key8.str);
      strcat(headers, "\n");
      if (value8.str) strcat(headers, value8.str);
      strcat(headers, "\n");
      header_cap += add;
    }

    cef_string_utf8_clear(&key8);
    cef_string_utf8_clear(&value8);
    cef_string_clear(&key);
    cef_string_clear(&value);
  }
  cef_string_multimap_free(map);

  r->response_id = goCefServeRequest(url ? url : "", method ? method : "GET",
                                     headers, body, body_len,
                                     body_incomplete);
  r->offset = 0;

  free(url);
  free(method);
  free(headers);
  free(body);
  CEF_RELEASE(request);
  CEF_RELEASE(callback);

  *handle_request = 1;
  return r->response_id >= 0 ? 1 : 0;
}

static void CEF_CALLBACK resource_get_response_headers(
    cef_resource_handler_t* self, cef_response_t* response,
    int64_t* response_length, cef_string_t* redirectUrl) {
  wails_resource_t* r = (wails_resource_t*)self;
  if (r->response_id < 0) {
    response->set_status(response, 500);
    *response_length = 0;
    CEF_RELEASE(response);
    return;
  }

  response->set_status(response, goCefResponseStatus(r->response_id));

  // Headers arrive as repeated "name\nvalue\n" pairs.
  const char* headers = goCefResponseHeaders(r->response_id);
  if (headers != NULL) {
    char* buf = _strdup(headers);
    char* saveptr = NULL;
    for (;;) {
      char* name = strtok_s(saveptr ? NULL : buf, "\n", &saveptr);
      if (name == NULL) break;
      char* value = strtok_s(NULL, "\n", &saveptr);
      if (value == NULL) break;
      cef_string_t cname = {0};
      cef_string_t cvalue = {0};
      set_str(&cname, name);
      set_str(&cvalue, value);
      if (_stricmp(name, "Content-Type") == 0) {
        // CEF wants the bare mime type; any charset or other parameters are
        // carried by the Content-Type header itself.
        char* bare = _strdup(value);
        char* semi = strchr(bare, ';');
        if (semi != NULL) *semi = '\0';
        cef_string_t cmime = {0};
        set_str(&cmime, bare);
        response->set_mime_type(response, &cmime);
        cef_string_clear(&cmime);
        free(bare);
      }
      response->set_header_by_name(response, &cname, &cvalue, 1);
      cef_string_clear(&cname);
      cef_string_clear(&cvalue);
    }
    free(buf);
  }

  int length = 0;
  goCefResponseBody(r->response_id, &length);
  *response_length = length;
  CEF_RELEASE(response);
}

static int CEF_CALLBACK resource_read(cef_resource_handler_t* self,
                                      void* data_out, int bytes_to_read,
                                      int* bytes_read,
                                      cef_resource_read_callback_t* callback) {
  // The data is always ready, so the callback is never needed.
  CEF_RELEASE(callback);
  wails_resource_t* r = (wails_resource_t*)self;
  *bytes_read = 0;
  if (r->response_id < 0) return 0;

  int length = 0;
  const void* body = goCefResponseBody(r->response_id, &length);
  if (body == NULL || r->offset >= length) return 0;

  int remaining = length - r->offset;
  int n = bytes_to_read < remaining ? bytes_to_read : remaining;
  memcpy(data_out, (const char*)body + r->offset, n);
  r->offset += n;
  *bytes_read = n;
  return 1;
}

static void CEF_CALLBACK resource_cancel(cef_resource_handler_t* self) {
  wails_resource_t* r = (wails_resource_t*)self;
  if (r->response_id >= 0) {
    goCefReleaseResponse(r->response_id);
    r->response_id = -1;
  }
}

static cef_resource_handler_t* resource_create(void) {
  wails_resource_t* r = (wails_resource_t*)calloc(1, sizeof(wails_resource_t));
  REFCOUNT_INIT(resource, r, sizeof(cef_resource_handler_t))
  r->response_id = -1;
  r->base.open = resource_open;
  r->base.get_response_headers = resource_get_response_headers;
  r->base.read = resource_read;
  r->base.cancel = resource_cancel;
  return &r->base;
}

typedef struct {
  cef_scheme_handler_factory_t base;
  int ref_count;
} wails_scheme_factory_t;

REFCOUNT_IMPL(scheme_factory, wails_scheme_factory_t)

static cef_resource_handler_t* CEF_CALLBACK scheme_factory_create(
    cef_scheme_handler_factory_t* self, cef_browser_t* browser,
    cef_frame_t* frame, const cef_string_t* scheme_name,
    cef_request_t* request) {
  CEF_RELEASE(browser);
  CEF_RELEASE(frame);
  CEF_RELEASE(request);
  return resource_create();
}

static void register_scheme_handler_factory(void) {
  wails_scheme_factory_t* f =
      (wails_scheme_factory_t*)calloc(1, sizeof(wails_scheme_factory_t));
  REFCOUNT_INIT(scheme_factory, f, sizeof(cef_scheme_handler_factory_t))
  f->base.create = scheme_factory_create;

  cef_string_t scheme = {0};
  cef_string_t host = {0};
  set_str(&scheme, WAILS_SCHEME);
  set_str(&host, WAILS_HOST);
  cef_register_scheme_handler_factory(&scheme, &host, &f->base);
  cef_string_clear(&scheme);
  cef_string_clear(&host);
}

// --- browser process handler and app ---

typedef struct {
  cef_browser_process_handler_t base;
  int ref_count;
} wails_bph_t;

REFCOUNT_IMPL(bph, wails_bph_t)

static void CEF_CALLBACK bph_on_context_initialized(
    cef_browser_process_handler_t* self) {
  register_scheme_handler_factory();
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

REFCOUNT_IMPL(app, wails_app_t)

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
