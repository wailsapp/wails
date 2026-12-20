//go:build cef && darwin

#import <Cocoa/Cocoa.h>

#include <stdlib.h>
#include <string.h>

// CEF versions its API. The version must be pinned before the CEF headers are
// included, and configured in the library with cef_api_hash() before any other
// CEF call in every process, otherwise struct validation fails with
// "invalid version -1".
//
// This pins the floor (CEF_API_VERSION_MIN) rather than the ceiling
// deliberately. The struct layouts a given version describes are frozen, so
// building against the oldest supported version lets one Wails release work
// with any CEF distribution new enough to still offer it, instead of tying the
// build to the exact CEF version it was compiled against. Raise it only when
// something here needs an API that the floor does not expose.
#define CEF_API_VERSION 13300

#include "cef_shim_darwin.h"

#include "include/capi/cef_app_capi.h"
#include "include/capi/cef_browser_capi.h"
#include "include/capi/cef_client_capi.h"
#include "include/capi/cef_frame_capi.h"
#include "include/capi/cef_life_span_handler_capi.h"
#include "include/capi/cef_keyboard_handler_capi.h"
#include "include/capi/cef_load_handler_capi.h"
#include "include/capi/cef_resource_handler_capi.h"

// The same window event identifiers the system webview backend reports, so an
// application listening for them behaves the same either way.
#import "../events/events_darwin.h"
#include "include/capi/cef_response_capi.h"
#include "include/capi/cef_command_line_capi.h"
#include "include/capi/cef_scheme_capi.h"
#include "include/cef_api_hash.h"
#include "include/cef_application_mac.h"

// Implemented in Go.
extern void goCefMainThreadCallback(unsigned int id);
extern void goCefContextInitialized(void);
extern void goCefBrowserCreated(unsigned int window_id);
extern void goCefWindowShouldClose(unsigned int window_id);
extern void goCefLoadEnd(unsigned int window_id);
extern void goCefScreensChanged(void);
extern void goCefDragEnter(unsigned int window_id, char** paths, int count);
extern void goCefWindowEvent(unsigned int window_id, unsigned int event_id);
extern void goCefKeyDown(unsigned int window_id, unsigned short key_code,
                         unsigned long modifiers, unsigned int character,
                         int has_character);
void wails_cef_browser_set_focus(void* handle, int focus);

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

#pragma mark - NSApplication

// CEF requires the NSApplication to implement CefAppProtocol so that it can
// track whether an event is currently being dispatched.
@interface WailsCefApplication : NSApplication <CefAppProtocol> {
@private
  BOOL handlingSendEvent_;
}
@end

@implementation WailsCefApplication
- (BOOL)isHandlingSendEvent { return handlingSendEvent_; }
- (void)setHandlingSendEvent:(BOOL)handlingSendEvent {
  handlingSendEvent_ = handlingSendEvent;
}
- (void)sendEvent:(NSEvent*)event {
  BOOL previous = handlingSendEvent_;
  handlingSendEvent_ = YES;
  [super sendEvent:event];
  handlingSendEvent_ = previous;
}
@end

typedef struct {
  NSWindow* window;
  cef_browser_t* browser;
  unsigned int window_id;
  // transparent asks for a browser with no background of its own, so that a
  // backdrop behind it shows through.
  int transparent;
} wails_window_t;

// A borderless NSWindow answers NO to canBecomeKeyWindow, so a frameless
// window could never take keyboard focus. The system webview backend
// subclasses NSWindow for the same reason.
//
// The subclass also keeps hold of the most recent left mouse down.
// -performWindowDragWithEvent: has to be handed the event that began the
// drag, and by the time the page has decided the pointer was over a
// draggable region that event is long gone. The system webview backend
// captures it in its WKWebView subclass; CEF's view belongs to the
// framework and cannot be subclassed, but every event routed to the window
// passes through -sendEvent: first.
@interface WailsCefWindow : NSWindow
@property(retain) NSEvent* lastLeftMouseDown;
@end

@implementation WailsCefWindow
- (BOOL)canBecomeKeyWindow {
  return YES;
}
- (BOOL)canBecomeMainWindow {
  return YES;
}
- (void)sendEvent:(NSEvent*)event {
  switch ([event type]) {
    case NSEventTypeLeftMouseDown:
      self.lastLeftMouseDown = event;
      break;
    case NSEventTypeLeftMouseUp:
      self.lastLeftMouseDown = nil;
      break;
    default:
      break;
  }
  [super sendEvent:event];
}
- (void)dealloc {
  self.lastLeftMouseDown = nil;
  [super dealloc];
}
@end

// Watches for display reconfiguration so the screen cache can be refreshed,
// mirroring the ApplicationDidChangeScreenParameters handling in the native
// macOS backend.
@interface WailsCefScreenObserver : NSObject
@end

@implementation WailsCefScreenObserver
- (void)screensChanged:(NSNotification*)note {
  goCefScreensChanged();
}
@end

// A second instance posts its arguments under the application's UniqueID.
extern void handleSecondInstanceData(char* message);

@interface WailsCefSecondInstanceObserver : NSObject
@end

@implementation WailsCefSecondInstanceObserver
- (void)secondInstanceLaunched:(NSNotification*)note {
  if (note.object != nil) {
    handleSecondInstanceData((char*)[(NSString*)note.object UTF8String]);
  }
}
@end

void wails_cef_listen_for_second_instance(const char* unique_id) {
  // The notification centre does not retain its observers. This one has to live
  // as long as the application.
  static WailsCefSecondInstanceObserver* observer;
  observer = [[WailsCefSecondInstanceObserver alloc] init];
  [[NSDistributedNotificationCenter defaultCenter]
      addObserver:observer
         selector:@selector(secondInstanceLaunched:)
             name:[NSString stringWithUTF8String:unique_id]
           object:nil];
}

@interface WailsCefWindowDelegate : NSObject <NSWindowDelegate> {
@public
  wails_window_t* win;
}
@end

@implementation WailsCefWindowDelegate
- (BOOL)windowShouldClose:(NSWindow*)sender {
  goCefWindowShouldClose(win->window_id);
  return NO;  // Wails decides whether the window actually closes.
}
// AppKit reports the window's life through its delegate; the system webview
// backend turns the same notifications into the same events, and an application
// gets nothing from a CEF build without them.
- (void)windowDidBecomeKey:(NSNotification*)note {
  wails_cef_browser_set_focus(win, 1);
  goCefWindowEvent(win->window_id, EventWindowDidBecomeKey);
}
- (void)windowDidResignKey:(NSNotification*)note {
  goCefWindowEvent(win->window_id, EventWindowDidResignKey);
}
- (void)windowDidBecomeMain:(NSNotification*)note {
  goCefWindowEvent(win->window_id, EventWindowDidBecomeMain);
}
- (void)windowDidResignMain:(NSNotification*)note {
  goCefWindowEvent(win->window_id, EventWindowDidResignMain);
}
- (void)windowDidResize:(NSNotification*)note {
  goCefWindowEvent(win->window_id, EventWindowDidResize);
}
- (void)windowDidMove:(NSNotification*)note {
  goCefWindowEvent(win->window_id, EventWindowDidMove);
}
- (void)windowDidMiniaturize:(NSNotification*)note {
  goCefWindowEvent(win->window_id, EventWindowDidMiniaturize);
}
- (void)windowDidDeminiaturize:(NSNotification*)note {
  goCefWindowEvent(win->window_id, EventWindowDidDeminiaturize);
}
- (void)windowDidEnterFullScreen:(NSNotification*)note {
  goCefWindowEvent(win->window_id, EventWindowDidEnterFullScreen);
}
- (void)windowDidExitFullScreen:(NSNotification*)note {
  goCefWindowEvent(win->window_id, EventWindowDidExitFullScreen);
}
- (void)windowDidChangeScreen:(NSNotification*)note {
  goCefWindowEvent(win->window_id, EventWindowDidChangeScreen);
}
- (void)windowDidChangeOcclusionState:(NSNotification*)note {
  BOOL visible = ([win->window occlusionState] & NSWindowOcclusionStateVisible) != 0;
  goCefWindowEvent(win->window_id, EventWindowDidChangeOcclusionState);
  goCefWindowEvent(win->window_id, visible ? EventWindowShow : EventWindowHide);
}
@end

static void set_str(cef_string_t* dest, const char* src) {
  if (src == NULL || *src == '\0') return;
  cef_string_utf8_to_utf16(src, strlen(src), dest);
}

#pragma mark - reference counting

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
#define REFCOUNT_IMPL(prefix, type)                                            \
  static void CEF_CALLBACK prefix##_add_ref(cef_base_ref_counted_t* self) {     \
    ((type*)self)->ref_count++;                                                \
  }                                                                            \
  static int CEF_CALLBACK prefix##_release(cef_base_ref_counted_t* self) {      \
    type* o = (type*)self;                                                     \
    if (--o->ref_count == 0) {                                                 \
      free(o);                                                                 \
      return 1;                                                                \
    }                                                                          \
    return 0;                                                                  \
  }                                                                            \
  static int CEF_CALLBACK prefix##_has_one_ref(cef_base_ref_counted_t* self) {  \
    return ((type*)self)->ref_count == 1;                                      \
  }                                                                            \
  static int CEF_CALLBACK prefix##_has_at_least_one_ref(                       \
      cef_base_ref_counted_t* self) {                                          \
    return ((type*)self)->ref_count >= 1;                                      \
  }

#define REFCOUNT_INIT(prefix, obj, structsize)             \
  (obj)->ref_count = 1;                                    \
  (obj)->base.base.size = structsize;                      \
  (obj)->base.base.add_ref = prefix##_add_ref;             \
  (obj)->base.base.release = prefix##_release;             \
  (obj)->base.base.has_one_ref = prefix##_has_one_ref;     \
  (obj)->base.base.has_at_least_one_ref = prefix##_has_at_least_one_ref;

// wails_cef_clear_page_background makes the page's own default background
// transparent, which CEF's settings cannot do for a windowed browser: they
// fall back to opaque white. The DevTools method is sent in process; no
// debugging port is opened.
static void wails_cef_clear_page_background(wails_window_t* win) {
  if (win->browser == NULL) return;
  cef_browser_host_t* host = win->browser->get_host(win->browser);
  if (host == NULL) return;
  static const char msg[] =
      "{\"id\":1,\"method\":\"Emulation.setDefaultBackgroundColorOverride\","
      "\"params\":{\"color\":{\"r\":0,\"g\":0,\"b\":0,\"a\":0}}}";
  host->send_dev_tools_message(host, msg, sizeof(msg) - 1);
  host->base.release(&host->base);
}

#pragma mark - life span handler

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
  if (h->win->transparent) {
    wails_cef_clear_page_background(h->win);
  }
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


#pragma mark - load handler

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

#pragma mark - drag handler

typedef struct {
  cef_drag_handler_t base;
  int ref_count;
  wails_window_t* win;
} wails_drag_handler_t;

REFCOUNT_IMPL(drag_handler, wails_drag_handler_t)

// Called when a drag enters the browser. The file paths are only available
// here - the DOM drop event carries File objects without a path - so hand them
// to Go now and let the drop event supply the coordinates.
static int CEF_CALLBACK drag_handler_on_drag_enter(cef_drag_handler_t* self,
                                                   cef_browser_t* browser,
                                                   cef_drag_data_t* dragData,
                                                   cef_drag_operations_mask_t mask) {
  CEF_RELEASE(browser);
  wails_drag_handler_t* h = (wails_drag_handler_t*)self;

  if (!dragData->is_file(dragData)) {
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
    paths[i] = strdup(utf8.str ? utf8.str : "");
    cef_string_utf8_clear(&utf8);
    cef_string_clear(&value);
  }
  cef_string_list_free(names);

  goCefDragEnter(h->win->window_id, paths, (int)count);

  for (size_t i = 0; i < count; i++) {
    free(paths[i]);
  }
  free(paths);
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

#pragma mark - keyboard handler

typedef struct {
  cef_keyboard_handler_t base;
  int ref_count;
  wails_window_t* win;
} wails_keyboard_handler_t;

REFCOUNT_IMPL(keyboard_handler, wails_keyboard_handler_t)

// Key bindings are dispatched from on_key_event rather than on_pre_key_event
// so that the page gets first refusal, which is what the system webview
// backend gives it: there, -[NSWindow keyDown:] is only reached once the web
// view has declined the key. A binding therefore does not fire while the user
// is typing into a field that wants the same key.
//
// os_event is the NSEvent the key arrived as, so the press is described the
// way the system webview backend describes it and named by the same Go code,
// rather than being rebuilt from CEF's own portable key codes.
static int CEF_CALLBACK keyboard_handler_on_key_event(
    cef_keyboard_handler_t* self, cef_browser_t* browser,
    const cef_key_event_t* event, cef_event_handle_t os_event) {
  CEF_RELEASE(browser);
  wails_keyboard_handler_t* h = (wails_keyboard_handler_t*)self;
  if (event == NULL || os_event == NULL) return 0;
  // A single press also arrives as a char event, which would fire the binding
  // twice.
  if (event->type != KEYEVENT_RAWKEYDOWN) return 0;

  NSEvent* ns_event = (__bridge NSEvent*)os_event;
  if ([ns_event type] != NSEventTypeKeyDown) return 0;

  // Only the first character is of interest, and it is passed rather than the
  // string because Control-Space produces a NUL, which as a C string is
  // indistinguishable from no character at all.
  NSString* characters = [ns_event characters];
  int has_character = characters.length > 0;
  unichar character = has_character ? [characters characterAtIndex:0] : 0;

  goCefKeyDown(h->win->window_id, (unsigned short)[ns_event keyCode],
               (unsigned long)[ns_event modifierFlags], (unsigned int)character,
               has_character);

  // Not handled: whether a binding matched is decided in Go, after this
  // returns, and the system webview backend does not swallow the key either.
  return 0;
}

static wails_keyboard_handler_t* keyboard_handler_create(wails_window_t* win) {
  wails_keyboard_handler_t* h = (wails_keyboard_handler_t*)calloc(
      1, sizeof(wails_keyboard_handler_t));
  REFCOUNT_INIT(keyboard_handler, h, sizeof(cef_keyboard_handler_t))
  h->win = win;
  h->base.on_key_event = keyboard_handler_on_key_event;
  return h;
}

#pragma mark - client

typedef struct {
  cef_client_t base;
  int ref_count;
  wails_life_span_t* life_span;
  wails_load_handler_t* load_handler;
  wails_drag_handler_t* drag_handler;
  wails_keyboard_handler_t* keyboard_handler;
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

static cef_drag_handler_t* CEF_CALLBACK client_get_drag_handler(
    cef_client_t* self) {
  wails_client_t* c = (wails_client_t*)self;
  c->drag_handler->base.base.add_ref(&c->drag_handler->base.base);
  return &c->drag_handler->base;
}

static cef_keyboard_handler_t* CEF_CALLBACK client_get_keyboard_handler(
    cef_client_t* self) {
  wails_client_t* c = (wails_client_t*)self;
  c->keyboard_handler->base.base.add_ref(&c->keyboard_handler->base.base);
  return &c->keyboard_handler->base;
}

static cef_client_t* client_create(wails_window_t* win) {
  wails_client_t* c = (wails_client_t*)calloc(1, sizeof(wails_client_t));
  REFCOUNT_INIT(client, c, sizeof(cef_client_t))
  c->life_span = life_span_create(win);
  c->load_handler = load_handler_create(win);
  c->drag_handler = drag_handler_create(win);
  c->keyboard_handler = keyboard_handler_create(win);
  c->base.get_life_span_handler = client_get_life_span_handler;
  c->base.get_load_handler = client_get_load_handler;
  c->base.get_drag_handler = client_get_drag_handler;
  c->base.get_keyboard_handler = client_get_keyboard_handler;
  return &c->base;
}


#pragma mark - scheme handler

// WAILS_SCHEME serves the application's assets. Using a custom scheme rather
// than a loopback HTTP listener keeps the asset server, and with it every bound
// Go method behind /wails/runtime, unreachable from outside this process.
#define WAILS_SCHEME "wails"
#define WAILS_HOST "localhost"

static char* wails_str_to_utf8(cef_string_userfree_t src) {
  if (src == NULL) return NULL;
  cef_string_utf8_t out = {0};
  cef_string_utf16_to_utf8(src->str, src->length, &out);
  char* copy = out.str ? strdup(out.str) : NULL;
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
    char* buf = strdup(headers);
    char* saveptr = NULL;
    for (;;) {
      char* name = strtok_r(saveptr ? NULL : buf, "\n", &saveptr);
      if (name == NULL) break;
      char* value = strtok_r(NULL, "\n", &saveptr);
      if (value == NULL) break;
      cef_string_t cname = {0};
      cef_string_t cvalue = {0};
      set_str(&cname, name);
      set_str(&cvalue, value);
      if (strcasecmp(name, "Content-Type") == 0) {
        // CEF wants the bare mime type; any charset or other parameters are
        // carried by the Content-Type header itself.
        char* bare = strdup(value);
        char* semi = strchr(bare, ';');
        if (semi != NULL) *semi = '\0';
        cef_string_t cmime = {0};
        set_str(&cmime, bare);
        response->set_mime_type(response, &cmime);
        cef_string_clear(&cmime);
        free(bare);
        response->set_header_by_name(response, &cname, &cvalue, 1);
      } else {
        response->set_header_by_name(response, &cname, &cvalue, 1);
      }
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

#pragma mark - browser process handler and app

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

// Chromium's OSCrypt stores its "Safe Storage" key in the macOS Keychain,
// which makes the OS prompt the user for Keychain access on first run.
// --use-mock-keychain keeps that key in the application's own data directory
// instead, so an embedded app starts without prompting.
//
// The trade-off is that Chromium's at-rest encryption of cookies and similar
// storage then uses a well-known key rather than a Keychain-protected one.
// That data lives under the user's own cache directory either way.
static void CEF_CALLBACK app_on_before_command_line_processing(
    cef_app_t* self, const cef_string_t* process_type,
    cef_command_line_t* command_line) {
  cef_string_t sw = {0};
  set_str(&sw, "use-mock-keychain");
  command_line->append_switch(command_line, &sw);
  cef_string_clear(&sw);
  CEF_RELEASE(command_line);
}

// on_register_custom_schemes must run in every process, browser and helper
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
  a->base.on_before_command_line_processing =
      app_on_before_command_line_processing;
  return &a->base;
}

#pragma mark - process lifecycle

// configure_api pins the CEF API version. It must run before any other CEF
// call, in the browser process and in every helper process.
static void configure_api(void) { cef_api_hash(CEF_API_VERSION, 0); }

// The shared application has to exist before the menu is installed, which
// happens during Wails' startup phase, well before cef_initialize runs. CEF
// only requires that it is the CefAppProtocol subclass and that nothing else
// created a shared application first, so it is built here instead.
void wails_cef_init_application(void) {
  static dispatch_once_t once;
  dispatch_once(&once, ^{
    [WailsCefApplication sharedApplication];
    [NSApp setActivationPolicy:NSApplicationActivationPolicyRegular];

    WailsCefScreenObserver* observer = [[WailsCefScreenObserver alloc] init];
    [[NSNotificationCenter defaultCenter]
        addObserver:observer
           selector:@selector(screensChanged:)
               name:NSApplicationDidChangeScreenParametersNotification
             object:nil];
  });
}

int wails_cef_execute_process(int argc, char** argv) {
  configure_api();
  cef_main_args_t main_args = {0};
  main_args.argc = argc;
  main_args.argv = argv;
  // The app is passed here too: on_register_custom_schemes has to run in the
  // helper processes as well as the browser process.
  return cef_execute_process(&main_args, app_create(), NULL);
}

int wails_cef_initialize(int argc, char** argv, const char* framework_dir,
                         const char* main_bundle, const char* subprocess_path,
                         const char* cache_path, int devtools,
                         const char* log_file) {
  configure_api();
  wails_cef_init_application();

  cef_main_args_t main_args = {0};
  main_args.argc = argc;
  main_args.argv = argv;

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
  if (devtools > 0) {
    settings.remote_debugging_port = devtools;
  }
  set_str(&settings.framework_dir_path, framework_dir);
  set_str(&settings.main_bundle_path, main_bundle);
  set_str(&settings.browser_subprocess_path, subprocess_path);
  set_str(&settings.root_cache_path, cache_path);

  return cef_initialize(&main_args, &settings, app_create(), NULL);
}

void wails_cef_run_message_loop(void) { cef_run_message_loop(); }
void wails_cef_quit_message_loop(void) { cef_quit_message_loop(); }
void wails_cef_shutdown(void) { cef_shutdown(); }

void wails_cef_dispatch(unsigned int id) {
  // Blocks posted to the main dispatch queue are not delivered while AppKit
  // runs a nested modal loop - an open menu, or an alert with no parent window
  // - so every runtime call would stall for as long as one is on screen. The
  // run loop itself keeps spinning in those modes, so schedule the callback on
  // it directly and it is delivered either way.
  CFRunLoopRef mainLoop = CFRunLoopGetMain();
  CFRunLoopPerformBlock(mainLoop, kCFRunLoopCommonModes, ^{ goCefMainThreadCallback(id); });
  CFRunLoopWakeUp(mainLoop);
}

#pragma mark - windows

void* wails_cef_window_create(unsigned int window_id, int width, int height,
                              const char* title, int frameless, int resizable) {
  wails_window_t* pw = (wails_window_t*)calloc(1, sizeof(wails_window_t));
  pw->window_id = window_id;

  NSUInteger style = NSWindowStyleMaskTitled | NSWindowStyleMaskClosable |
                     NSWindowStyleMaskMiniaturizable;
  if (frameless) {
    // Miniaturizable is kept: a frameless window has no minimise button, but
    // it can still be minimised from code and from the Window menu, and
    // AppKit refuses both without it.
    style = NSWindowStyleMaskBorderless | NSWindowStyleMaskMiniaturizable;
  }
  if (resizable) {
    style |= NSWindowStyleMaskResizable;
  }

  NSRect frame = NSMakeRect(0, 0, width, height);
  NSWindow* window =
      [[WailsCefWindow alloc] initWithContentRect:frame
                                        styleMask:style
                                          backing:NSBackingStoreBuffered
                                            defer:NO];
  if (frameless) {
    // The same rounding the system webview backend applies. Left as it is
    // there: without clipping the browser's own layer, and with the window
    // still opaque behind it, this shapes the view rather than what is drawn
    // in it - but matching that backend is the point.
    NSView* contentView = [window contentView];
    [contentView setWantsLayer:YES];
    [contentView layer].cornerRadius = 8.0;
  }
  [window setTitle:[NSString stringWithUTF8String:title ? title : ""]];
  [window center];
  [window setReleasedWhenClosed:NO];

  WailsCefWindowDelegate* delegate = [[WailsCefWindowDelegate alloc] init];
  delegate->win = pw;
  [window setDelegate:delegate];

  pw->window = window;
  return pw;
}

int wails_cef_browser_create(void* handle, const char* url) {
  wails_window_t* pw = (wails_window_t*)handle;
  NSView* contentView = [pw->window contentView];
  NSRect bounds = [contentView bounds];

  cef_window_info_t window_info = {0};
  window_info.size = sizeof(cef_window_info_t);
  window_info.parent_view = (cef_window_handle_t)contentView;
  window_info.bounds.x = 0;
  window_info.bounds.y = 0;
  window_info.bounds.width = (int)bounds.size.width;
  window_info.bounds.height = (int)bounds.size.height;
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

void wails_cef_window_destroy(void* handle) {
  wails_window_t* pw = (wails_window_t*)handle;
  if (pw == NULL) return;
  if (pw->browser != NULL) {
    cef_browser_host_t* host = pw->browser->get_host(pw->browser);
    if (host != NULL) {
      host->close_browser(host, 1);
      host->base.release(&host->base);
    }
    pw->browser->base.release(&pw->browser->base);
    pw->browser = NULL;
  }
  [pw->window setDelegate:nil];
  [pw->window close];
  pw->window = nil;
  free(pw);
}

void wails_cef_window_set_title(void* handle, const char* title) {
  wails_window_t* pw = (wails_window_t*)handle;
  [pw->window setTitle:[NSString stringWithUTF8String:title ? title : ""]];
}

void wails_cef_window_set_size(void* handle, int width, int height) {
  wails_window_t* pw = (wails_window_t*)handle;
  NSRect frame = [pw->window frame];
  NSRect content = [pw->window contentRectForFrameRect:frame];
  // Keep the top-left corner fixed while resizing.
  CGFloat top = NSMaxY(content);
  content.size = NSMakeSize(width, height);
  content.origin.y = top - height;
  [pw->window setFrame:[pw->window frameRectForContentRect:content]
               display:YES];
}

void wails_cef_window_get_size(void* handle, int* width, int* height) {
  wails_window_t* pw = (wails_window_t*)handle;
  NSRect content = [pw->window contentRectForFrameRect:[pw->window frame]];
  *width = (int)content.size.width;
  *height = (int)content.size.height;
}

void wails_cef_window_set_min_size(void* handle, int width, int height) {
  wails_window_t* pw = (wails_window_t*)handle;
  [pw->window setContentMinSize:NSMakeSize(width, height)];
}

void wails_cef_window_set_max_size(void* handle, int width, int height) {
  wails_window_t* pw = (wails_window_t*)handle;
  if (width <= 0) width = 100000;
  if (height <= 0) height = 100000;
  [pw->window setContentMaxSize:NSMakeSize(width, height)];
}

void wails_cef_window_set_position(void* handle, int x, int y) {
  wails_window_t* pw = (wails_window_t*)handle;
  NSRect frame = [pw->window frame];
  NSScreen* screen = [pw->window screen] ?: [NSScreen mainScreen];
  CGFloat screenTop = NSMaxY([screen frame]);
  // Wails positions windows from the top-left; Cocoa from the bottom-left.
  [pw->window setFrameOrigin:NSMakePoint(x, screenTop - y - frame.size.height)];
}

void wails_cef_window_get_position(void* handle, int* x, int* y) {
  wails_window_t* pw = (wails_window_t*)handle;
  NSRect frame = [pw->window frame];
  NSScreen* screen = [pw->window screen] ?: [NSScreen mainScreen];
  CGFloat screenTop = NSMaxY([screen frame]);
  *x = (int)frame.origin.x;
  *y = (int)(screenTop - NSMaxY(frame));
}

void wails_cef_window_center(void* handle) {
  [((wails_window_t*)handle)->window center];
}

// Tells CEF the browser is on screen and focused. Without it the page stays at
// visibilityState "hidden" for its whole life, and Chromium stops painting
// whenever the application is not frontmost - which is exactly the state a
// window is in while a file is dragged onto it from Finder.
static void wails_cef_notify_visible(wails_window_t* pw, int visible) {
  if (pw == NULL || pw->browser == NULL) {
    return;
  }
  cef_browser_host_t* host = pw->browser->get_host(pw->browser);
  if (host == NULL) {
    return;
  }
  host->set_focus(host, visible);
}

void wails_cef_window_show(void* handle) {
  wails_window_t* pw = (wails_window_t*)handle;
  [pw->window makeKeyAndOrderFront:nil];
  [NSApp activateIgnoringOtherApps:YES];
  wails_cef_notify_visible(pw, 1);
}

void wails_cef_browser_set_focus(void* handle, int focus) {
  wails_cef_notify_visible((wails_window_t*)handle, focus);
}

void wails_cef_window_hide(void* handle) {
  [((wails_window_t*)handle)->window orderOut:nil];
}

void wails_cef_window_focus(void* handle) {
  [((wails_window_t*)handle)->window makeKeyAndOrderFront:nil];
}

int wails_cef_window_is_visible(void* handle) {
  return [((wails_window_t*)handle)->window isVisible] ? 1 : 0;
}

int wails_cef_window_is_focused(void* handle) {
  return [((wails_window_t*)handle)->window isKeyWindow] ? 1 : 0;
}

void wails_cef_window_minimise(void* handle) {
  [((wails_window_t*)handle)->window miniaturize:nil];
}

void wails_cef_window_unminimise(void* handle) {
  [((wails_window_t*)handle)->window deminiaturize:nil];
}

int wails_cef_window_is_minimised(void* handle) {
  return [((wails_window_t*)handle)->window isMiniaturized] ? 1 : 0;
}

void wails_cef_window_maximise(void* handle) {
  wails_window_t* pw = (wails_window_t*)handle;
  if (![pw->window isZoomed]) {
    [pw->window zoom:nil];
  }
}

void wails_cef_window_unmaximise(void* handle) {
  wails_window_t* pw = (wails_window_t*)handle;
  if ([pw->window isZoomed]) {
    [pw->window zoom:nil];
  }
}

int wails_cef_window_is_maximised(void* handle) {
  return [((wails_window_t*)handle)->window isZoomed] ? 1 : 0;
}

void wails_cef_window_fullscreen(void* handle) {
  wails_window_t* pw = (wails_window_t*)handle;
  if (!([pw->window styleMask] & NSWindowStyleMaskFullScreen)) {
    [pw->window toggleFullScreen:nil];
  }
}

void wails_cef_window_unfullscreen(void* handle) {
  wails_window_t* pw = (wails_window_t*)handle;
  if ([pw->window styleMask] & NSWindowStyleMaskFullScreen) {
    [pw->window toggleFullScreen:nil];
  }
}

int wails_cef_window_is_fullscreen(void* handle) {
  wails_window_t* pw = (wails_window_t*)handle;
  return ([pw->window styleMask] & NSWindowStyleMaskFullScreen) ? 1 : 0;
}

void wails_cef_window_set_always_on_top(void* handle, int on_top) {
  wails_window_t* pw = (wails_window_t*)handle;
  [pw->window setLevel:on_top ? NSFloatingWindowLevel : NSNormalWindowLevel];
}

void wails_cef_window_set_background_colour(void* handle, int r, int g, int b,
                                            int a) {
  wails_window_t* pw = (wails_window_t*)handle;
  [pw->window setBackgroundColor:[NSColor colorWithSRGBRed:r / 255.0
                                                     green:g / 255.0
                                                      blue:b / 255.0
                                                     alpha:a / 255.0]];
}

void wails_cef_window_set_transparent(void* handle) {
  wails_window_t* pw = (wails_window_t*)handle;
  pw->transparent = 1;
  [pw->window setOpaque:NO];
  [pw->window setBackgroundColor:[NSColor clearColor]];
}

void wails_cef_window_set_translucent(void* handle, int material) {
  wails_window_t* pw = (wails_window_t*)handle;
  pw->transparent = 1;

  // The same effect view the system webview backend puts behind WKWebView,
  // here behind the browser's view, which CEF adds to the content view later.
  NSView* contentView = [pw->window contentView];
  NSVisualEffectView* effectView =
      [[NSVisualEffectView alloc] initWithFrame:[contentView bounds]];
  [effectView setAutoresizingMask:NSViewWidthSizable | NSViewHeightSizable];
  [effectView setBlendingMode:NSVisualEffectBlendingModeBehindWindow];
  [effectView setState:NSVisualEffectStateActive];
  if (material > 0) {
    [effectView setMaterial:(NSVisualEffectMaterial)material];
  }
  [contentView addSubview:effectView positioned:NSWindowBelow relativeTo:nil];
  [effectView release]; // the content view keeps it
}

void* wails_cef_window_native_handle(void* handle) {
  return (void*)((wails_window_t*)handle)->window;
}

void wails_cef_window_show_menu(void* handle, void* menu, int x, int y) {
  wails_window_t* pw = (wails_window_t*)handle;
  NSMenu* nsMenu = (__bridge NSMenu*)menu;
  NSView* view = [pw->window contentView];
  // The runtime reports the click in CSS pixels measured from the top left of
  // the viewport. WKWebView is a flipped view, so the native backend can use
  // those coordinates as they are; the view hosting the CEF browser is not, so
  // the y axis has to be turned over here.
  NSRect bounds = [view bounds];
  NSPoint point = NSMakePoint(x, [view isFlipped] ? y : NSHeight(bounds) - y);
  [nsMenu popUpMenuPositioningItem:nil atLocation:point inView:view];
}

// Hand the window to AppKit to drag. The page decides when: the runtime
// watches for the pointer moving with the primary button held over an
// element whose --wails-draggable is "drag", and sends "wails:drag".
// The user's setting for what a double click on a title bar does. Read the
// same way the system webview backend reads it.
const char* wails_cef_titlebar_double_click_preference(void) {
  NSString* action = [[NSUserDefaults standardUserDefaults]
      stringForKey:@"AppleActionOnDoubleClick"];
  return action == nil ? "" : [action UTF8String];
}

void wails_cef_window_start_drag(void* handle) {
  wails_window_t* pw = (wails_window_t*)handle;
  if (![pw->window isKindOfClass:[WailsCefWindow class]]) return;
  WailsCefWindow* window = (WailsCefWindow*)pw->window;
  NSEvent* event = window.lastLeftMouseDown;
  if (event == nil) return;
  [window performWindowDragWithEvent:event];
}

// Turn the frame on and off after the window has been created, matching what
// the system webview backend does: the title bar stops taking space at the top
// of the window, so the page runs the window's full height.
void wails_cef_window_set_frameless(void* handle, int frameless) {
  wails_window_t* pw = (wails_window_t*)handle;
  NSWindow* window = pw->window;
  if (frameless) {
    [window setStyleMask:[window styleMask] | NSWindowStyleMaskFullSizeContentView];
    [window setTitlebarAppearsTransparent:YES];
    [window setTitleVisibility:NSWindowTitleHidden];
  } else {
    [window setStyleMask:[window styleMask] & ~NSWindowStyleMaskFullSizeContentView];
    [window setTitlebarAppearsTransparent:NO];
    [window setTitleVisibility:NSWindowTitleVisible];
  }
  // Nothing is resized here on purpose. AppKit keeps the content rect when the
  // style mask changes and shrinks the window frame around it instead, so the
  // page keeps the size it had and simply stops being pushed down by a title
  // bar. CEF's own view follows the content view whatever its size.
}

void wails_cef_set_application_menu(void* menu) {
  [NSApp setMainMenu:(__bridge NSMenu*)menu];
}

unsigned int wails_cef_current_window_id(void) {
  // AppKit must be accessed on the main thread; runtime calls arrive on
  // arbitrary goroutine threads.
  __block unsigned int result = 0;
  if (NSApp == nil) {
    return result;
  }
  void (^resolve)(void) = ^{
    NSWindow* window = [NSApp keyWindow];
    if (window == nil) {
      window = [NSApp mainWindow];
    }
    if (window == nil) {
      return;
    }
    // System panels can become the key window; only windows created by
    // wails_cef_window_create carry our delegate and therefore an ID.
    id delegateObj = [window delegate];
    if ([delegateObj isKindOfClass:[WailsCefWindowDelegate class]]) {
      result = ((WailsCefWindowDelegate*)delegateObj)->win->window_id;
    }
  };
  if ([NSThread isMainThread]) {
    resolve();
  } else {
    dispatch_sync(dispatch_get_main_queue(), resolve);
  }
  return result;
}

int wails_cef_is_dark_mode(void) {
  if (@available(macOS 10.14, *)) {
    NSAppearanceName name = [[NSApp effectiveAppearance]
        bestMatchFromAppearancesWithNames:@[
          NSAppearanceNameAqua, NSAppearanceNameDarkAqua
        ]];
    return [name isEqualToString:NSAppearanceNameDarkAqua] ? 1 : 0;
  }
  return 0;
}

#pragma mark - browser operations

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

  cef_string_t cef_code = {0};
  cef_string_t cef_url = {0};
  set_str(&cef_code, code);
  frame->execute_java_script(frame, &cef_code, &cef_url, 0);
  cef_string_clear(&cef_code);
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
  wails_window_t* pw = (wails_window_t*)handle;
  if (pw == NULL || pw->browser == NULL) return;

  cef_browser_host_t* host = pw->browser->get_host(pw->browser);
  if (host == NULL) return;

  cef_window_info_t window_info = {0};
  window_info.size = sizeof(cef_window_info_t);
  window_info.runtime_style = CEF_RUNTIME_STYLE_ALLOY;

  cef_browser_settings_t browser_settings = {0};
  browser_settings.size = sizeof(cef_browser_settings_t);

  cef_point_t point = {0};
  host->show_dev_tools(host, &window_info, NULL, &browser_settings, &point);
  host->base.release(&host->base);
}

double wails_cef_get_zoom(void* handle) {
  wails_window_t* pw = (wails_window_t*)handle;
  if (pw == NULL || pw->browser == NULL) return 1.0;

  cef_browser_host_t* host = pw->browser->get_host(pw->browser);
  if (host == NULL) return 1.0;
  double level = host->get_zoom_level(host);
  host->base.release(&host->base);
  return level;
}

void wails_cef_set_zoom(void* handle, double level) {
  wails_window_t* pw = (wails_window_t*)handle;
  if (pw == NULL || pw->browser == NULL) return;

  cef_browser_host_t* host = pw->browser->get_host(pw->browser);
  if (host == NULL) return;
  host->set_zoom_level(host, level);
  host->base.release(&host->base);
}
