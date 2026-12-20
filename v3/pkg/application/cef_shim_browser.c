//go:build cef && !server && (darwin || windows || linux)

#include "cef_shim_common.h"

#ifndef _WIN32
#include <signal.h>
#endif

#include "include/capi/cef_app_capi.h"
#include "include/capi/cef_frame_capi.h"
#include "include/capi/cef_life_span_handler_capi.h"
#include "include/capi/cef_load_handler_capi.h"
#include "include/capi/cef_task_capi.h"

// Implemented in Go.
extern void goCefBrowserCreated(unsigned int window_id);
extern void goCefLoadEnd(unsigned int window_id);
extern void goCefWindowShouldClose(unsigned int window_id);


// --- starting -------------------------------------------------------------

#ifndef _WIN32
int wails_cef_initialize_keeping_signals(const cef_main_args_t* args,
                                         const cef_settings_t* settings,
                                         cef_app_t* app) {
  static const int signals[] = {SIGINT, SIGTERM, SIGHUP, SIGSEGV, SIGBUS,
                                SIGFPE, SIGILL,  SIGTRAP, SIGABRT};
  enum { count = sizeof(signals) / sizeof(signals[0]) };
  struct sigaction kept[count];
  for (int i = 0; i < count; i++) sigaction(signals[i], NULL, &kept[i]);
  int ok = cef_initialize(args, settings, app, NULL);
  for (int i = 0; i < count; i++) sigaction(signals[i], &kept[i], NULL);

  for (int i = 1; i < NSIG; i++) {
    struct sigaction action;
    if (sigaction(i, NULL, &action) != 0) continue;
    if (action.sa_handler == SIG_DFL || action.sa_handler == SIG_IGN) continue;
    if (action.sa_flags & SA_ONSTACK) continue;
    action.sa_flags |= SA_ONSTACK | SA_RESTART;
    sigaction(i, &action, NULL);
  }
  return ok;
}
#endif

// --- quitting -------------------------------------------------------------

// CEF can only be shut down when every browser has gone, which happens some
// time after its window was closed. So the message loop goes on until then.

typedef struct live_browser {
  struct live_browser* next;
  cef_browser_t* browser;
} live_browser_t;

static live_browser_t* live_browsers;
static int creating_browsers;
static int quitting;
static int loop_running;

void wails_cef_run_message_loop(void) {
  // The application can have been told to quit before it got here.
  if (quitting && live_browsers == NULL && creating_browsers == 0) return;
  loop_running = 1;
  cef_run_message_loop();
  loop_running = 0;
#ifdef _WIN32
  // Take back what stop_message_loop posted, or cef_shutdown can find it.
  MSG msg;
  while (PeekMessageW(&msg, NULL, WM_QUIT, WM_QUIT, PM_REMOVE)) {
  }
#endif
}

void wails_cef_shutdown(void) {
  // CEF must not be shut down while it has a browser. That happens only if one
  // did not close in time, and then the process just ends.
  if (live_browsers != NULL || creating_browsers > 0) return;
  cef_shutdown();
}

static void stop_message_loop(void) {
  cef_quit_message_loop();
#if defined(__APPLE__)
  wails_cef_stop_application();
#elif defined(_WIN32)
  // A message dialog has a loop of its own, inside that of CEF. This ends it.
  PostQuitMessage(0);
#endif
}

static void quit_if_done(void) {
  if (quitting && loop_running && live_browsers == NULL &&
      creating_browsers == 0) {
    stop_message_loop();
  }
}

static void close_browser(cef_browser_t* browser) {
  cef_browser_host_t* host = browser->get_host(browser);
  if (host == NULL) return;
  host->close_browser(host, 1);
  CEF_RELEASE(host);
}

void wails_cef_quit_message_loop(int force) {
  if (force) {
    if (loop_running) stop_message_loop();
    return;
  }
  quitting = 1;
  // The application's own windows are closing already. What is left is windows
  // that a page opened. Closing a browser can change the list, so go through a
  // copy.
  size_t count = 0;
  for (live_browser_t* l = live_browsers; l != NULL; l = l->next) count++;
  cef_browser_t** browsers =
      (cef_browser_t**)calloc(count + 1, sizeof(cef_browser_t*));
  size_t i = 0;
  for (live_browser_t* l = live_browsers; l != NULL; l = l->next) {
    l->browser->base.add_ref(&l->browser->base);
    browsers[i++] = l->browser;
  }
  for (i = 0; i < count; i++) {
    if (browsers[i]->is_popup(browsers[i])) close_browser(browsers[i]);
    CEF_RELEASE(browsers[i]);
  }
  free(browsers);
  quit_if_done();
}

// --- windows --------------------------------------------------------------

void wails_window_ref(wails_window_base_t* win) {
  WAILS_REF_ADD(&win->ref_count);
}

void wails_window_unref(wails_window_base_t* win) {
  if (!WAILS_REF_DROP(&win->ref_count)) return;
  free(win);
}

cef_browser_host_t* wails_window_host(wails_window_base_t* win) {
  if (win == NULL || win->browser == NULL) return NULL;
  return win->browser->get_host(win->browser);
}

int wails_window_create_browser(wails_window_base_t* win,
                                const cef_window_info_t* window_info,
                                cef_client_t* client, const char* url) {
  cef_browser_settings_t browser_settings = {0};
  browser_settings.size = sizeof(cef_browser_settings_t);

  cef_string_t cef_url = {0};
  set_str(&cef_url, url);

  win->creating = 1;
  creating_browsers++;
  // on_after_created delivers the browser, perhaps before this returns.
  int ok = cef_browser_host_create_browser(window_info, client, &cef_url,
                                           &browser_settings, NULL, NULL);
  cef_string_clear(&cef_url);
  if (!ok && win->creating) {
    win->creating = 0;
    creating_browsers--;
  }
  return ok;
}

// close_window closes the browser and the native window, in the order that the
// platform needs.
static void close_window(wails_window_base_t* win) {
  cef_browser_host_t* host =
      win->browser_first ? wails_window_host(win) : NULL;
  if (host != NULL) {
    host->close_browser(host, 1);
    CEF_RELEASE(host);
    return;  // on_before_close does the rest
  }
  if (win->browser != NULL) {
    CEF_RELEASE(win->browser);
    win->browser = NULL;
  }
  win->close_native(win);
}

void wails_window_release(wails_window_base_t* win) {
  if (win->released) return;
  win->released = 1;
  if (!win->creating) close_window(win);
  wails_window_unref(win);
}

// close_task closes a window whose browser was made after Go had closed it. CEF
// is still making the browser while it runs on_after_created, so it is too early
// to do it there. The same task destroys the native window after its browser:
// on_before_close is called from within the browser. Without a window, the task
// closes what a page opened while the application was quitting.
typedef struct {
  cef_task_t base;
  int ref_count;
  wails_window_base_t* win;
} wails_close_task_t;

static void close_task_destroy(wails_close_task_t* t) {
  if (t->win != NULL) wails_window_unref(t->win);
  free(t);
}

REFCOUNT_IMPL(close_task, wails_close_task_t, close_task_destroy)

static void CEF_CALLBACK close_task_execute(cef_task_t* self) {
  wails_window_base_t* win = ((wails_close_task_t*)self)->win;
  if (win != NULL) {
    close_window(win);
  } else {
    wails_cef_quit_message_loop(0);
  }
}

static void post_close(wails_window_base_t* win) {
  wails_close_task_t* t =
      (wails_close_task_t*)calloc(1, sizeof(wails_close_task_t));
  REFCOUNT_INIT(close_task, t, sizeof(cef_task_t))
  t->win = win;
  if (win != NULL) wails_window_ref(win);
  t->base.execute = close_task_execute;
  cef_post_task(TID_UI, &t->base);
}

// --- life span handler ----------------------------------------------------

typedef struct {
  cef_life_span_handler_t base;
  int ref_count;
  wails_window_base_t* win;
} wails_life_span_t;

static void life_span_destroy(wails_life_span_t* h) {
  wails_window_unref(h->win);
  free(h);
}

REFCOUNT_IMPL(life_span, wails_life_span_t, life_span_destroy)

static void CEF_CALLBACK life_span_on_after_created(
    cef_life_span_handler_t* self, cef_browser_t* browser) {
  wails_window_base_t* win = ((wails_life_span_t*)self)->win;

  live_browser_t* live = (live_browser_t*)calloc(1, sizeof(live_browser_t));
  browser->base.add_ref(&browser->base);
  live->browser = browser;
  live->next = live_browsers;
  live_browsers = live;

  // A window that the page opened has this handler too. It is CEF's own.
  if (!win->creating || browser->is_popup(browser)) {
    // It can arrive after the quit that closed the others.
    if (quitting) post_close(NULL);
    CEF_RELEASE(browser);
    return;
  }
  win->creating = 0;
  creating_browsers--;

  // The window keeps the reference this callback was given.
  win->browser = browser;
  if (win->released) {
    post_close(win);
    return;
  }
  if (win->browser_created != NULL) win->browser_created(win);
  goCefBrowserCreated(win->window_id);
}

// CEF asks this when a browser is about to close and its window is still there.
// For one of the application's windows that is the page calling window.close().
// Wails decides about those, and destroys the native window if it agrees.
static int CEF_CALLBACK life_span_do_close(cef_life_span_handler_t* self,
                                           cef_browser_t* browser) {
  wails_window_base_t* win = ((wails_life_span_t*)self)->win;
  int popup = browser->is_popup(browser);
  CEF_RELEASE(browser);
  // 0 lets CEF close the window that the browser is in.
  if (popup) return 0;
  if (win->released) return !win->browser_first;
  goCefWindowShouldClose(win->window_id);
  return 1;
}

static void CEF_CALLBACK life_span_on_before_close(
    cef_life_span_handler_t* self, cef_browser_t* browser) {
  wails_window_base_t* win = ((wails_life_span_t*)self)->win;
  int id = browser->get_identifier(browser);
  if (win->browser != NULL && win->browser->get_identifier(win->browser) == id) {
    CEF_RELEASE(win->browser);
    win->browser = NULL;
    if (win->released && win->browser_first) post_close(win);
  }
  for (live_browser_t** at = &live_browsers; *at != NULL; at = &(*at)->next) {
    live_browser_t* live = *at;
    if (live->browser->get_identifier(live->browser) != id) continue;
    *at = live->next;
    CEF_RELEASE(live->browser);
    free(live);
    break;
  }
  CEF_RELEASE(browser);
  quit_if_done();
}

static cef_life_span_handler_t* life_span_create(wails_window_base_t* win) {
  wails_life_span_t* h =
      (wails_life_span_t*)calloc(1, sizeof(wails_life_span_t));
  REFCOUNT_INIT(life_span, h, sizeof(cef_life_span_handler_t))
  h->win = win;
  wails_window_ref(win);
  h->base.on_after_created = life_span_on_after_created;
  h->base.do_close = life_span_do_close;
  h->base.on_before_close = life_span_on_before_close;
  return &h->base;
}

// --- load handler ---------------------------------------------------------

typedef struct {
  cef_load_handler_t base;
  int ref_count;
  wails_window_base_t* win;
} wails_load_handler_t;

static void load_handler_destroy(wails_load_handler_t* h) {
  wails_window_unref(h->win);
  free(h);
}

REFCOUNT_IMPL(load_handler, wails_load_handler_t, load_handler_destroy)

static void CEF_CALLBACK load_handler_on_load_end(cef_load_handler_t* self,
                                                  cef_browser_t* browser,
                                                  cef_frame_t* frame,
                                                  int httpStatusCode) {
  wails_window_base_t* win = ((wails_load_handler_t*)self)->win;
  // Only the main frame signals that the page, and with it the Wails
  // JavaScript runtime, has finished loading.
  if (!win->released && !browser->is_popup(browser) && frame != NULL &&
      frame->is_main(frame)) {
    goCefLoadEnd(win->window_id);
  }
  CEF_RELEASE(frame);
  CEF_RELEASE(browser);
}

static cef_load_handler_t* load_handler_create(wails_window_base_t* win) {
  wails_load_handler_t* h =
      (wails_load_handler_t*)calloc(1, sizeof(wails_load_handler_t));
  REFCOUNT_INIT(load_handler, h, sizeof(cef_load_handler_t))
  h->win = win;
  wails_window_ref(win);
  h->base.on_load_end = load_handler_on_load_end;
  return &h->base;
}

// --- client ---------------------------------------------------------------

typedef struct {
  cef_client_t base;
  int ref_count;
  cef_life_span_handler_t* life_span;
  cef_load_handler_t* load_handler;
  cef_drag_handler_t* drag_handler;
  cef_keyboard_handler_t* keyboard_handler;
} wails_client_t;

static void client_destroy(wails_client_t* c) {
  CEF_RELEASE(c->life_span);
  CEF_RELEASE(c->load_handler);
  CEF_RELEASE(c->drag_handler);
  CEF_RELEASE(c->keyboard_handler);
  free(c);
}

REFCOUNT_IMPL(client, wails_client_t, client_destroy)

#define CLIENT_GETTER(type, field)                                   \
  static type* CEF_CALLBACK client_get_##field(cef_client_t* self) { \
    type* handler = ((wails_client_t*)self)->field;                  \
    if (handler != NULL) handler->base.add_ref(&handler->base);      \
    return handler;                                                  \
  }

CLIENT_GETTER(cef_life_span_handler_t, life_span)
CLIENT_GETTER(cef_load_handler_t, load_handler)
CLIENT_GETTER(cef_drag_handler_t, drag_handler)
CLIENT_GETTER(cef_keyboard_handler_t, keyboard_handler)

cef_client_t* wails_client_create(wails_window_base_t* win,
                                  cef_drag_handler_t* drag_handler,
                                  cef_keyboard_handler_t* keyboard_handler) {
  wails_client_t* c = (wails_client_t*)calloc(1, sizeof(wails_client_t));
  REFCOUNT_INIT(client, c, sizeof(cef_client_t))
  c->life_span = life_span_create(win);
  c->load_handler = load_handler_create(win);
  c->drag_handler = drag_handler;
  c->keyboard_handler = keyboard_handler;
  c->base.get_life_span_handler = client_get_life_span;
  c->base.get_load_handler = client_get_load_handler;
  c->base.get_drag_handler = client_get_drag_handler;
  c->base.get_keyboard_handler = client_get_keyboard_handler;
  return &c->base;
}
