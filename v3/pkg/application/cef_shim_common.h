//go:build cef

#ifndef WAILS_CEF_SHIM_COMMON_H
#define WAILS_CEF_SHIM_COMMON_H

// What the macOS, Windows and Linux shims share. Include this before any CEF
// header.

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

#include <stdlib.h>
#include <string.h>

#include "include/capi/cef_app_capi.h"
#include "include/capi/cef_base_capi.h"
#include "include/capi/cef_browser_capi.h"
#include "include/capi/cef_client_capi.h"
#include "include/capi/cef_drag_handler_capi.h"
#include "include/capi/cef_keyboard_handler_capi.h"
#include "include/internal/cef_string.h"

// --- strings --------------------------------------------------------------

static inline void set_str(cef_string_t* dest, const char* src) {
  if (src == NULL || *src == '\0') return;
  cef_string_utf8_to_utf16(src, strlen(src), dest);
}

// --- reference counting ---------------------------------------------------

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

// CEF takes and gives back references on several threads, so the counts are
// atomic.
#define WAILS_REF_ADD(count) ((void)__atomic_add_fetch((count), 1, __ATOMIC_RELAXED))
#define WAILS_REF_DROP(count) (__atomic_sub_fetch((count), 1, __ATOMIC_ACQ_REL) == 0)
#define WAILS_REF_GET(count) (__atomic_load_n((count), __ATOMIC_ACQUIRE))

// Every CEF struct begins with cef_base_ref_counted_t. REFCOUNT_IMPL emits the
// four functions CEF requires for a heap allocated wrapper whose first member
// is the CEF struct and which carries an int ref_count. destroy is called with
// the object when the last reference goes, and has to free it.
#define REFCOUNT_IMPL(prefix, type, destroy)                                  \
  static void CEF_CALLBACK prefix##_add_ref(cef_base_ref_counted_t* self) {    \
    WAILS_REF_ADD(&((type*)self)->ref_count);                                 \
  }                                                                           \
  static int CEF_CALLBACK prefix##_release(cef_base_ref_counted_t* self) {     \
    type* o = (type*)self;                                                    \
    if (!WAILS_REF_DROP(&o->ref_count)) return 0;                             \
    destroy(o);                                                               \
    return 1;                                                                 \
  }                                                                           \
  static int CEF_CALLBACK prefix##_has_one_ref(cef_base_ref_counted_t* self) { \
    return WAILS_REF_GET(&((type*)self)->ref_count) == 1;                     \
  }                                                                           \
  static int CEF_CALLBACK prefix##_has_at_least_one_ref(                      \
      cef_base_ref_counted_t* self) {                                         \
    return WAILS_REF_GET(&((type*)self)->ref_count) >= 1;                     \
  }

#define REFCOUNT_INIT(prefix, obj, structsize)         \
  (obj)->ref_count = 1;                                \
  (obj)->base.base.size = structsize;                  \
  (obj)->base.base.add_ref = prefix##_add_ref;         \
  (obj)->base.base.release = prefix##_release;         \
  (obj)->base.base.has_one_ref = prefix##_has_one_ref; \
  (obj)->base.base.has_at_least_one_ref = prefix##_has_at_least_one_ref;

// --- starting CEF (cef_shim_browser.c) --------------------------------------

#ifndef _WIN32
// cef_initialize, without its effect on the signal handlers of Go. Chromium
// changes them, also if disable_signal_handlers is set:
//
// - It handles SIGINT, SIGTERM and SIGHUP itself. The handler that Wails had
//   installed then never runs, nor do the shutdown hooks of the application.
// - It puts back the default for SIGSEGV and the other signals of a fault. Go
//   needs those to turn a nil pointer into a panic. Without them it ends the
//   process, with no message, also where the application would recover.
// - It handles SIGCHLD on the stack of the thread that gets it. In a thread of
//   Go that is the small stack of a goroutine, and the handler writes over the
//   memory next to it. An application that ran another program crashed in the
//   garbage collector. Such a handler stays, but with SA_ONSTACK.
int wails_cef_initialize_keeping_signals(const cef_main_args_t* args,
                                         const cef_settings_t* settings,
                                         cef_app_t* app);

#ifdef __APPLE__
// Stops the NSApplication that CEF runs its message loop in, if CEF did not.
// After cef_quit_message_loop it normally has stopped. But CEF leaves it running
// while a message dialog is open, and sometimes when another copy of the
// application has crashed. Then the process would never end.
void wails_cef_stop_application(void);
#endif
#endif

// --- windows and their browsers (cef_shim_browser.c) -----------------------

// The part of a window that is the same on every platform. Each shim's
// wails_window_t starts with one, so a pointer to either is a pointer to both.
//
// Go and every handler given to CEF hold a reference. CEF keeps the handlers
// for as long as the browser lives, which is longer than the window is open, so
// a callback can arrive for a window that Go has closed. released says so.
//
// Except for the reference count, all of it belongs to the main thread.
typedef struct wails_window_base {
  int ref_count;
  unsigned int window_id;
  cef_browser_t* browser;  // NULL until on_after_created, and after the close
  int creating;            // CEF was asked for a browser, and has not made it
  int released;            // Go closed the window
  // close_native destroys the native window, and the browser's window in it.
  // On macOS and Windows that makes CEF destroy the browser. CEF on Linux does
  // not notice. There browser_first is set: the browser is closed first, and
  // the native window when it has gone.
  void (*close_native)(struct wails_window_base* win);
  int browser_first;
  // browser_created runs before Go hears of the browser. It can be NULL.
  void (*browser_created)(struct wails_window_base* win);
} wails_window_base_t;

void wails_window_ref(wails_window_base_t* win);
void wails_window_unref(wails_window_base_t* win);

// wails_window_create_browser asks CEF for the window's browser. It takes over
// the caller's reference to client. It returns 0 if CEF refused.
int wails_window_create_browser(wails_window_base_t* win,
                                const cef_window_info_t* window_info,
                                cef_client_t* client, const char* url);

// wails_window_release closes the window and gives back Go's reference. The
// native window can stay for a moment, so the caller hides it. For example, CEF
// must not be left with a parent that is gone while it makes the browser.
void wails_window_release(wails_window_base_t* win);

// wails_window_host returns the host of the window's browser with a reference
// that the caller gives back, or NULL.
cef_browser_host_t* wails_window_host(wails_window_base_t* win);

// wails_client_create makes the client of a window's browser, with the handlers
// that every platform needs. The other two can be NULL, and the client takes
// over the caller's reference to them.
cef_client_t* wails_client_create(wails_window_base_t* win,
                                  cef_drag_handler_t* drag_handler,
                                  cef_keyboard_handler_t* keyboard_handler);

// --- scheme handler (cef_shim_scheme.c) -----------------------------------

// WAILS_SCHEME serves the application's assets. Using a custom scheme rather
// than a loopback HTTP listener keeps the asset server, and with it every bound
// Go method behind /wails/runtime, unreachable from outside this process.
#define WAILS_SCHEME "wails"
#define WAILS_HOST "localhost"

// wails_cef_register_scheme makes CEF ask this process for wails:// requests.
void wails_cef_register_scheme(void);

#endif
