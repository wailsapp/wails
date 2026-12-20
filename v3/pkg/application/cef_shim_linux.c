//go:build cef && !server && linux

#include <stdlib.h>
#include <string.h>
#include <strings.h>

#include "cef_shim_common.h"

#include <gtk/gtk.h>
#include <gdk/gdkkeysyms.h>
#include <gdk/x11/gdkx.h>
#include <X11/Xatom.h>
#include <X11/Xlib.h>

#include "cef_shim_linux.h"

#include "include/capi/cef_app_capi.h"
#include "include/capi/cef_command_line_capi.h"
#include "include/capi/cef_frame_capi.h"
#include "include/cef_api_hash.h"

// Implemented in Go.
extern void goCefContextInitialized(void);
extern void goCefWindowShouldClose(unsigned int window_id);
extern void goCefWindowEvent(unsigned int window_id, unsigned int event_id);
extern void goCefKeyDown(unsigned int window_id, unsigned int keyval,
                         unsigned int modifiers);
extern void goCefDialogButton(unsigned int request_id, int button_index);
extern void goCefFilePath(unsigned int request_id, const char* path);
extern void goCefFileDone(unsigned int request_id);
extern void goCefMenuItemClicked(unsigned int item_id);
extern void goCefDropEnter(unsigned int window_id);
extern void goCefDropLeave(unsigned int window_id);
extern void goCefDropFiles(unsigned int window_id, char** paths, int count,
                           int x, int y);
extern void goCefMainThreadCallback(unsigned int id);

// --- reference counting ---------------------------------------------------

// --- windows --------------------------------------------------------------

// A window is a GTK4 toplevel, an X child window inside it, and the browser
// CEF parents to that child.
//
// The X child exists because CEF will not create its browser under a parent
// whose X visual is not the display default, and GTK picks its own visual. The
// child is created here with DefaultVisual and a matching colormap, which is
// the only arrangement observed to work.
// Wails' Linux window event ids, set once from Go so the numbering lives in
// one place (pkg/events) rather than being duplicated here.
static unsigned int kEventDidResize;
static unsigned int kEventFocusIn;
static unsigned int kEventFocusOut;
static unsigned int kEventDeleteEvent;

void wails_cef_set_event_ids(unsigned int did_resize, unsigned int focus_in,
                             unsigned int focus_out, unsigned int delete_event) {
  kEventDidResize = did_resize;
  kEventFocusIn = focus_in;
  kEventFocusOut = focus_out;
  kEventDeleteEvent = delete_event;
}

// Drag state markers: an edge of 0 or more is a GdkSurfaceEdge resize.
#define WAILS_DRAG_IDLE (-2)
#define WAILS_DRAG_MOVE (-1)

typedef struct {
  wails_window_base_t base;
  GtkWidget* window;   // the GTK4 toplevel
  GtkWidget* box;      // vertical: menu bar above, browser area below
  GtkWidget* menubar;  // NULL when the window has no menu
  GtkWidget* area;     // the browser's share of the window
  GtkEventController* keys;
  Window child;        // X child window the browser is parented to
  int positioned;      // x and y are still to be applied, when it is shown
  int x, y;
  int on_top;
  int max_width, max_height;  // logical pixels, 0 for no limit
  Colormap colormap;   // of that window
  int width, height;

  // Drag state, while the window is being moved or resized by its own content.
  int drag_edge;      // GdkSurfaceEdge for a resize, -1 for a move, -2 idle
  int drag_origin_x;  // pointer position when the drag began, in root coords
  int drag_origin_y;
  int drag_start_x;  // window position and size when the drag began
  int drag_start_y;
  int drag_start_w;
  int drag_start_h;
  guint drag_source;  // the timer that follows the pointer, 0 if there is none

  int focused;         // what the browser and the application were last told
  guint focus_source;  // the timer that confirms a loss of focus, 0 if none
} wails_window_t;

// The X display GTK is using. CEF opens its own connection; window ids are
// server-global, so either can be used to talk about the same window.
static Display* wails_display(void) {
  GdkDisplay* d = gdk_display_get_default();
  if (d == NULL) return NULL;
  return GDK_DISPLAY_XDISPLAY(d);
}

// GTK and Wails measure in logical pixels, the X server in physical ones. On a
// screen with scaling there are window_scale physical pixels to a logical one.
// Every size or position that goes to or comes from the X server needs this.
static int window_scale(wails_window_t* w) {
  int scale = w->window != NULL ? gtk_widget_get_scale_factor(w->window) : 1;
  return scale > 0 ? scale : 1;
}

// --- browser process handler and app --------------------------------------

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

static void append_switch(cef_command_line_t* cmd, const char* name,
                          const char* value) {
  cef_string_t n = {0};
  set_str(&n, name);
  if (value == NULL) {
    cmd->append_switch(cmd, &n);
  } else {
    cef_string_t v = {0};
    set_str(&v, value);
    cmd->append_switch_with_value(cmd, &n, &v);
    cef_string_clear(&v);
  }
  cef_string_clear(&n);
}

// Chromium's first-run flow blocks browser process startup on Linux: without
// --no-first-run, cef_initialize never returns, on_context_initialized never
// fires, and no browser is ever created - with nothing logged anywhere. It is
// not a stale-profile problem; startup never completes, so the first-run
// sentinel is never written and every launch behaves the same way.
//
// --gtk-version pins the GTK that Chromium loads for its native dialogs to the
// one this process is already using. Chromium loads it lazily, so a mismatch
// would not surface until the first file or print dialog, and GTK aborts the
// process outright when two major versions are loaded at once.
//
// --no-zygote is required because the subprocesses are this same executable,
// and this executable is a Go program. Chromium's zygote spawns children by
// forking rather than exec'ing, and a forked Go runtime cannot continue: the
// GPU process fails to launch six times over and Chromium gives up with
// "GPU process isn't usable. Goodbye.". With --no-zygote every child is
// fork+exec'd instead and starts a fresh Go runtime, which is what the
// --type= dispatch in cef_backend_linux.go expects.
static void CEF_CALLBACK app_on_before_command_line_processing(
    cef_app_t* self, const cef_string_t* process_type,
    cef_command_line_t* command_line) {
  if (command_line == NULL) return;
  append_switch(command_line, "no-first-run", NULL);
  append_switch(command_line, "gtk-version", "4");
  append_switch(command_line, "no-zygote", NULL);
  CEF_RELEASE(command_line);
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

// --- process lifecycle ----------------------------------------------------

// configure_api pins the CEF API version. It must run before any other CEF
// call, in the browser process and in every subprocess.
static void configure_api(void) { cef_api_hash(CEF_API_VERSION, 0); }

int wails_cef_execute_process(int argc, char** argv) {
  configure_api();
  cef_main_args_t args = {0};
  args.argc = argc;
  args.argv = argv;
  // The app is passed here too: on_register_custom_schemes has to run in the
  // subprocesses as well as the browser process.
  return cef_execute_process(&args, app_create(), NULL);
}

int wails_cef_initialize(int argc, char** argv, const char* subprocess_path,
                         const char* cache_path, int devtools,
                         const char* log_file) {
  configure_api();

  cef_main_args_t args = {0};
  args.argc = argc;
  args.argv = argv;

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

  // resources_dir_path and locales_dir_path are deliberately left unset. On
  // Linux the .pak files, icudtl.dat and locales/ live beside the executable,
  // which is where CEF looks by default; pointing these elsewhere fails during
  // initialisation with "Invalid file descriptor to ICU data received".

  // A NULL cef_app_t here reports success and then traps at browser creation.
  return wails_cef_initialize_keeping_signals(&args, &settings, app_create());
}


// --- application ----------------------------------------------------------

void wails_cef_init_application(void) {
  // CEF is X11-only in the binary distribution, so a Wayland GdkSurface would
  // have no XID to parent the browser to. Pin GDK to X11 before it starts.
  gdk_set_allowed_backends("x11");

  // Chromium manages the process locale itself and calls gtk_disable_setlocale
  // during its own startup - which is too late, because Wails needs GTK up
  // before the CEF message loop exists, so gtk_init has already run and GTK
  // has already called setlocale. Doing it here keeps the locale Chromium's.
  //
  // Chromium still makes its own late call and GTK still warns about that one;
  // the warning is unavoidable from this side, but the locale is now right.
  gtk_disable_setlocale();

  gtk_init();
}

static gboolean dispatch_trampoline(gpointer data) {
  goCefMainThreadCallback((unsigned int)GPOINTER_TO_UINT(data));
  return G_SOURCE_REMOVE;
}

void wails_cef_dispatch(unsigned int id) {
  // The default GMainContext is the one CEF's message loop services, so this
  // runs on the main thread without a second loop of our own.
  g_idle_add(dispatch_trampoline, GUINT_TO_POINTER(id));
}

// --- window ---------------------------------------------------------------

// browser_host returns the browser's host with a reference held; the caller
// releases it.
static cef_browser_host_t* browser_host(wails_window_t* w) {
  return wails_window_host((wails_window_base_t*)w);
}

// browser_xid is the X window CEF created for the browser, 0 if there is none.
static Window browser_xid(wails_window_t* w) {
  cef_browser_host_t* host = browser_host(w);
  if (host == NULL) return 0;
  Window xid = (Window)host->get_window_handle(host);
  host->base.release(&host->base);
  return xid;
}

// area_rect is where the browser goes inside the toplevel, in physical pixels.
// With a menu bar above it that is not the origin.
static XRectangle area_rect(wails_window_t* w) {
  int scale = window_scale(w);
  int x = 0, y = 0;
  graphene_rect_t bounds;
  if (gtk_widget_compute_bounds(w->area, w->window, &bounds)) {
    x = (int)bounds.origin.x;
    y = (int)bounds.origin.y;
  }
  XRectangle r = {(short)(x * scale), (short)(y * scale),
                  (unsigned short)(w->width * scale),
                  (unsigned short)(w->height * scale)};
  return r;
}

// layout_browser keeps the X child, and the browser inside it, filling the
// window. The browser is a plain X child, so it does not follow GTK's layout on
// its own - was_resized is off-screen rendering only and does nothing here.
static void layout_browser(wails_window_t* w) {
  Display* dpy = wails_display();
  if (dpy == NULL || w->child == 0) return;
  XRectangle r = area_rect(w);
  XMoveResizeWindow(dpy, w->child, r.x, r.y, r.width, r.height);
  Window bx = browser_xid(w);
  if (bx != 0) XMoveResizeWindow(dpy, bx, 0, 0, r.width, r.height);
  XFlush(dpy);
}

// apply_max_size gives the window manager the maximum size. GTK4 has no maximum
// size, and writes size hints without one when it lays out the window, so this
// runs after each of its frames. The page is drawn by the browser, so GTK has few
// of them. always is for a limit that has just been changed or removed.
static void apply_max_size(wails_window_t* w, int always) {
  if (!always && w->max_width == 0 && w->max_height == 0) return;
  // GTK itself sets both limits of a window that cannot be resized.
  if (!gtk_window_get_resizable(GTK_WINDOW(w->window))) return;
  Display* dpy = wails_display();
  unsigned long xid = wails_cef_window_xid(w);
  if (dpy == NULL || xid == 0) return;
  XSizeHints hints = {0};
  long supplied = 0;
  XGetWMNormalHints(dpy, (Window)xid, &hints, &supplied);
  int scale = window_scale(w);
  int width = w->max_width > 0 ? w->max_width * scale : G_MAXSHORT;
  int height = w->max_height > 0 ? w->max_height * scale : G_MAXSHORT;
  if ((hints.flags & PMaxSize) && hints.max_width == width &&
      hints.max_height == height) {
    return;
  }
  hints.flags |= PMaxSize;
  hints.max_width = width;
  hints.max_height = height;
  XSetWMNormalHints(dpy, (Window)xid, &hints);
  XFlush(dpy);
}

static void on_frame_done(GdkFrameClock* clock, gpointer user_data) {
  apply_max_size((wails_window_t*)user_data, 0);
}

// frame_clock is there while the window is realized.
static GdkFrameClock* frame_clock(wails_window_t* w) {
  GdkSurface* surface = gtk_native_get_surface(GTK_NATIVE(w->window));
  return surface != NULL ? gdk_surface_get_frame_clock(surface) : NULL;
}

static void on_area_resize(GtkDrawingArea* area, int width, int height,
                           gpointer user_data) {
  wails_window_t* w = (wails_window_t*)user_data;
  if (w == NULL || width <= 0 || height <= 0) return;
  w->width = width;
  w->height = height;
  layout_browser(w);
  goCefWindowEvent(w->base.window_id, kEventDidResize);
}

// The window can have changed size while its browser was being made.
static void on_browser_created(wails_window_base_t* base) {
  layout_browser((wails_window_t*)base);
}

// The window has moved to a screen with another scale.
static void on_scale_changed(GObject* object, GParamSpec* pspec,
                             gpointer user_data) {
  layout_browser((wails_window_t*)user_data);
}

// --- keyboard -------------------------------------------------------------
//
// The browser is a plain X child of the GTK toplevel, and X input focus stays
// on the toplevel: GTK receives every key press and CEF's window is never sent
// one. Rather than fight the focus chain - XSetInputFocus on the browser window
// does not hold - the keys are taken from GTK and handed to CEF directly with
// send_key_event, which is what CEF's own GTK sample does.

// vk_for_keyval maps a GDK keyval onto the Windows virtual key code CEF's key
// events are defined in terms of. Chromium's DOM layer works in these, so
// anything not mapped here reaches JavaScript with the wrong event.key.
static int vk_for_keyval(guint keyval) {
  // Letters and digits are the common case and are contiguous in both spaces.
  if (keyval >= GDK_KEY_a && keyval <= GDK_KEY_z) {
    return (int)(keyval - GDK_KEY_a) + 0x41;  // VK_A
  }
  if (keyval >= GDK_KEY_A && keyval <= GDK_KEY_Z) {
    return (int)(keyval - GDK_KEY_A) + 0x41;
  }
  if (keyval >= GDK_KEY_0 && keyval <= GDK_KEY_9) {
    return (int)(keyval - GDK_KEY_0) + 0x30;  // VK_0
  }
  if (keyval >= GDK_KEY_KP_0 && keyval <= GDK_KEY_KP_9) {
    return (int)(keyval - GDK_KEY_KP_0) + 0x60;  // VK_NUMPAD0
  }
  if (keyval >= GDK_KEY_F1 && keyval <= GDK_KEY_F24) {
    return (int)(keyval - GDK_KEY_F1) + 0x70;  // VK_F1
  }

  switch (keyval) {
    case GDK_KEY_BackSpace: return 0x08;
    case GDK_KEY_Tab:
    case GDK_KEY_KP_Tab:
    case GDK_KEY_ISO_Left_Tab: return 0x09;
    case GDK_KEY_Clear:
    case GDK_KEY_KP_Begin: return 0x0C;
    case GDK_KEY_Return:
    case GDK_KEY_KP_Enter: return 0x0D;
    case GDK_KEY_Shift_L:
    case GDK_KEY_Shift_R: return 0x10;
    case GDK_KEY_Control_L:
    case GDK_KEY_Control_R: return 0x11;
    case GDK_KEY_Alt_L:
    case GDK_KEY_Alt_R: return 0x12;
    case GDK_KEY_Pause: return 0x13;
    case GDK_KEY_Caps_Lock: return 0x14;
    case GDK_KEY_Escape: return 0x1B;
    case GDK_KEY_space:
    case GDK_KEY_KP_Space: return 0x20;
    case GDK_KEY_Page_Up:
    case GDK_KEY_KP_Page_Up: return 0x21;
    case GDK_KEY_Page_Down:
    case GDK_KEY_KP_Page_Down: return 0x22;
    case GDK_KEY_End:
    case GDK_KEY_KP_End: return 0x23;
    case GDK_KEY_Home:
    case GDK_KEY_KP_Home: return 0x24;
    case GDK_KEY_Left:
    case GDK_KEY_KP_Left: return 0x25;
    case GDK_KEY_Up:
    case GDK_KEY_KP_Up: return 0x26;
    case GDK_KEY_Right:
    case GDK_KEY_KP_Right: return 0x27;
    case GDK_KEY_Down:
    case GDK_KEY_KP_Down: return 0x28;
    case GDK_KEY_Print: return 0x2C;
    case GDK_KEY_Insert:
    case GDK_KEY_KP_Insert: return 0x2D;
    case GDK_KEY_Delete:
    case GDK_KEY_KP_Delete: return 0x2E;
    case GDK_KEY_Super_L:
    case GDK_KEY_Meta_L: return 0x5B;  // VK_LWIN
    case GDK_KEY_Super_R:
    case GDK_KEY_Meta_R: return 0x5C;  // VK_RWIN
    case GDK_KEY_Menu: return 0x5D;
    case GDK_KEY_KP_Multiply: return 0x6A;
    case GDK_KEY_KP_Add: return 0x6B;
    case GDK_KEY_KP_Separator: return 0x6C;
    case GDK_KEY_KP_Subtract: return 0x6D;
    case GDK_KEY_KP_Decimal: return 0x6E;
    case GDK_KEY_KP_Divide: return 0x6F;
    case GDK_KEY_Num_Lock: return 0x90;
    case GDK_KEY_Scroll_Lock: return 0x91;

    // The OEM keys, whose Windows codes do not follow their characters.
    case GDK_KEY_semicolon:
    case GDK_KEY_colon: return 0xBA;
    case GDK_KEY_equal:
    case GDK_KEY_plus: return 0xBB;
    case GDK_KEY_comma:
    case GDK_KEY_less: return 0xBC;
    case GDK_KEY_minus:
    case GDK_KEY_underscore: return 0xBD;
    case GDK_KEY_period:
    case GDK_KEY_greater: return 0xBE;
    case GDK_KEY_slash:
    case GDK_KEY_question: return 0xBF;
    case GDK_KEY_grave:
    case GDK_KEY_asciitilde: return 0xC0;
    case GDK_KEY_bracketleft:
    case GDK_KEY_braceleft: return 0xDB;
    case GDK_KEY_backslash:
    case GDK_KEY_bar: return 0xDC;
    case GDK_KEY_bracketright:
    case GDK_KEY_braceright: return 0xDD;
    case GDK_KEY_apostrophe:
    case GDK_KEY_quotedbl: return 0xDE;
    default: return 0;
  }
}

static uint32_t cef_modifiers_for_state(GdkModifierType state) {
  uint32_t modifiers = 0;
  if (state & GDK_SHIFT_MASK) modifiers |= EVENTFLAG_SHIFT_DOWN;
  if (state & GDK_CONTROL_MASK) modifiers |= EVENTFLAG_CONTROL_DOWN;
  if (state & GDK_ALT_MASK) modifiers |= EVENTFLAG_ALT_DOWN;
  if (state & GDK_SUPER_MASK) modifiers |= EVENTFLAG_COMMAND_DOWN;
  if (state & GDK_LOCK_MASK) modifiers |= EVENTFLAG_CAPS_LOCK_ON;
  return modifiers;
}

// control_character is what a Ctrl-modified key types. Chromium expects the
// control character itself rather than the letter, so that Ctrl+A reaches the
// page as 0x01 and text fields treat it as select-all.
static char16_t control_character(int windows_key_code, int shift) {
  if (windows_key_code >= 0x41 && windows_key_code <= 0x5A) {  // A-Z
    return (char16_t)(windows_key_code - 0x41 + 1);
  }
  if (shift) {
    switch (windows_key_code) {
      case 0xBD: return 31;  // Ctrl+Shift+- is unit separator
      case 0x36: return 30;  // Ctrl+Shift+6 is record separator
      default: return 0;
    }
  }
  switch (windows_key_code) {
    case 0xDB: return 27;  // Ctrl+[
    case 0xDC: return 28;  // Ctrl+backslash
    case 0xDD: return 29;  // Ctrl+]
    case 0x32: return 0;   // Ctrl+2 is NUL
    default: return 0;
  }
}

// fill_key_event builds the parts of a key event that do not depend on whether
// the key went down or up.
static void fill_key_event(cef_key_event_t* event, guint keyval, guint keycode,
                           GdkModifierType state) {
  memset(event, 0, sizeof(*event));
  event->size = sizeof(cef_key_event_t);
  event->windows_key_code = vk_for_keyval(keyval);
  event->native_key_code = (int)keycode;
  event->modifiers = cef_modifiers_for_state(state);

  if (keyval >= GDK_KEY_KP_Space && keyval <= GDK_KEY_KP_9) {
    event->modifiers |= EVENTFLAG_IS_KEY_PAD;
  }
  // A key pressed with Alt held is a system key, which is how Chromium tells
  // menu accelerators from text.
  if (event->modifiers & EVENTFLAG_ALT_DOWN) {
    event->is_system_key = 1;
  }

  if (event->windows_key_code == 0x0D) {  // VK_RETURN
    event->unmodified_character = '\r';
  } else {
    event->unmodified_character = (char16_t)gdk_keyval_to_unicode(keyval);
  }

  if (event->modifiers & EVENTFLAG_CONTROL_DOWN) {
    event->character =
        control_character(event->windows_key_code, state & GDK_SHIFT_MASK);
  } else {
    event->character = event->unmodified_character;
  }
}

static gboolean on_key_pressed(GtkEventControllerKey* controller, guint keyval,
                               guint keycode, GdkModifierType state,
                               gpointer user_data) {
  wails_window_t* w = (wails_window_t*)user_data;
  cef_browser_host_t* host = browser_host(w);
  if (host == NULL) return FALSE;

  cef_key_event_t event;
  fill_key_event(&event, keyval, keycode, state);

  // A press is two events: the raw key down, which is what key bindings and
  // JavaScript keydown listeners see, and the character, which is what actually
  // types. Sending only the first gives a page that responds to shortcuts but
  // cannot be typed into.
  event.type = KEYEVENT_RAWKEYDOWN;
  host->send_key_event(host, &event);

  if (event.character != 0) {
    event.type = KEYEVENT_CHAR;
    host->send_key_event(host, &event);
  }

  host->base.release(&host->base);

  // Offer the same press to Wails' key bindings. The keyval is passed rather
  // than the Windows code CEF works in, because the default Linux build names
  // accelerators from X11 keysyms and the two builds must agree.
  goCefKeyDown(w->base.window_id, (unsigned int)keyval, (unsigned int)state);

  // Handled: the browser has the key, and letting GTK also act on it would
  // double up on anything the toolkit binds.
  return TRUE;
}

static void on_key_released(GtkEventControllerKey* controller, guint keyval,
                            guint keycode, GdkModifierType state,
                            gpointer user_data) {
  wails_window_t* w = (wails_window_t*)user_data;
  cef_browser_host_t* host = browser_host(w);
  if (host == NULL) return;

  cef_key_event_t event;
  fill_key_event(&event, keyval, keycode, state);
  event.type = KEYEVENT_KEYUP;
  host->send_key_event(host, &event);

  host->base.release(&host->base);
}

static void set_focused(wails_window_t* w, int focused) {
  if (w->focused == focused) return;
  w->focused = focused;
  wails_cef_browser_set_focus(w, focused);
  goCefWindowEvent(w->base.window_id, focused ? kEventFocusIn : kEventFocusOut);
}

static gboolean on_focus_lost(gpointer data) {
  wails_window_t* w = (wails_window_t*)data;
  w->focus_source = 0;
  if (!gtk_window_is_active(GTK_WINDOW(w->window))) set_focused(w, 0);
  return G_SOURCE_REMOVE;
}

// on_window_active hands focus to the browser when the window gains it, so that
// Chromium knows it is focused and paints a caret rather than a dead field.
//
// It does not deliver the keys themselves: CEF's browser window never selects
// for KeyPress, so GTK gets them, and on_key_pressed above forwards them.
//
// When CEF is given focus it moves the X input focus to its own window, inside
// this one. GTK then reports that this window is not active, and that it is
// again, perhaps after the window manager has moved the focus back. To pass that
// on would make CEF take the focus once more, and so on without end. So focus
// counts as lost only if it does not come back, and it is given to the browser
// only when the window did not have it.
#define WAILS_FOCUS_SETTLE_MS 100

static void on_window_active(GObject* object, GParamSpec* pspec,
                             gpointer user_data) {
  wails_window_t* w = (wails_window_t*)user_data;
  if (gtk_window_is_active(GTK_WINDOW(w->window))) {
    if (w->focus_source != 0) {
      g_source_remove(w->focus_source);
      w->focus_source = 0;
    }
    set_focused(w, 1);
  } else if (w->focused && w->focus_source == 0) {
    w->focus_source = g_timeout_add(WAILS_FOCUS_SETTLE_MS, on_focus_lost, w);
  }
}

static gboolean on_close_request(GtkWindow* window, gpointer user_data) {
  wails_window_t* w = (wails_window_t*)user_data;
  if (w != NULL) {
    goCefWindowEvent(w->base.window_id, kEventDeleteEvent);
    // Route through Wails so cancellable close events are honoured; it calls
    // back into close() if the window really should go.
    goCefWindowShouldClose(w->base.window_id);
  }
  return TRUE;  // handled: do not destroy the window here
}

// close_native destroys the toplevel. The X server destroys the windows inside
// it, and CEF notices that its own has gone.
static void close_native(wails_window_base_t* base) {
  wails_window_t* w = (wails_window_t*)base;
  if (w->window == NULL) return;
  GtkWidget* window = w->window;
  w->window = NULL;
  // GTK can keep the widgets alive a little longer than this.
  g_signal_handlers_disconnect_by_data(w->area, w);
  g_signal_handlers_disconnect_by_data(w->keys, w);
  gtk_window_destroy(GTK_WINDOW(window));

  Display* dpy = wails_display();
  if (dpy != NULL && w->colormap != 0) {
    XFreeColormap(dpy, w->colormap);
    XFlush(dpy);
  }
}

void wails_cef_window_destroy(void* handle) {
  wails_window_t* w = (wails_window_t*)handle;
  if (w == NULL) return;
  if (w->drag_source != 0) {
    g_source_remove(w->drag_source);
    w->drag_source = 0;
  }
  if (w->focus_source != 0) {
    g_source_remove(w->focus_source);
    w->focus_source = 0;
  }
  g_signal_handlers_disconnect_by_data(w->window, w);
  GdkFrameClock* clock = frame_clock(w);
  if (clock != NULL) g_signal_handlers_disconnect_by_data(clock, w);
  gtk_widget_set_visible(w->window, FALSE);
  wails_window_release(&w->base);
}

// ensure_child creates the X window the browser is parented to. The toplevel has
// to be realized.
static void ensure_child(wails_window_t* w) {
  if (w == NULL || w->child != 0) return;

  GtkNative* native = gtk_widget_get_native(w->window);
  if (native == NULL) return;
  GdkSurface* surface = gtk_native_get_surface(native);
  if (surface == NULL) return;

  Display* dpy = wails_display();
  if (dpy == NULL) return;

  Window top = (Window)gdk_x11_surface_get_xid(surface);
  if (top == 0) return;

  int screen = DefaultScreen(dpy);

  // The default visual, not GTK's. CEF declines - silently, with the page
  // still loading and no window ever appearing - to create its browser under a
  // parent whose visual is not the display default.
  XSetWindowAttributes attrs;
  w->colormap = XCreateColormap(dpy, RootWindow(dpy, screen),
                                DefaultVisual(dpy, screen), AllocNone);
  attrs.colormap = w->colormap;
  attrs.border_pixel = 0;
  attrs.background_pixel = 0;

  XRectangle r = area_rect(w);
  w->child = XCreateWindow(dpy, top, r.x, r.y, r.width, r.height, 0,
                           DefaultDepth(dpy, screen), InputOutput,
                           DefaultVisual(dpy, screen),
                           CWColormap | CWBorderPixel | CWBackPixel, &attrs);
  XMapWindow(dpy, w->child);
  // CEF asks about this window on its own X connection, so it has to exist on
  // the server before the browser is created.
  XSync(dpy, False);
}

void* wails_cef_window_create(unsigned int window_id, int width, int height,
                              const char* title, int frameless) {
  wails_window_t* w = (wails_window_t*)calloc(1, sizeof(wails_window_t));
  w->base.ref_count = 1;
  w->base.window_id = window_id;
  w->base.close_native = close_native;
  w->base.browser_first = 1;
  w->base.browser_created = on_browser_created;
  w->width = width > 0 ? width : 800;
  w->height = height > 0 ? height : 600;
  w->drag_edge = WAILS_DRAG_IDLE;

  w->window = gtk_window_new();
  if (title != NULL) gtk_window_set_title(GTK_WINDOW(w->window), title);
  gtk_window_set_default_size(GTK_WINDOW(w->window), w->width, w->height);
  if (frameless) gtk_window_set_decorated(GTK_WINDOW(w->window), FALSE);

  // A vertical box so that a menu bar can be put above the browser later. The
  // drawing area is a layout placeholder: it takes the rest of the window and
  // its resize signal reports the size and position the browser has to match.
  w->box = gtk_box_new(GTK_ORIENTATION_VERTICAL, 0);
  gtk_window_set_child(GTK_WINDOW(w->window), w->box);

  w->area = gtk_drawing_area_new();
  gtk_widget_set_hexpand(w->area, TRUE);
  gtk_widget_set_vexpand(w->area, TRUE);
  gtk_box_append(GTK_BOX(w->box), w->area);
  g_signal_connect(w->area, "resize", G_CALLBACK(on_area_resize), w);
  g_signal_connect(w->window, "close-request", G_CALLBACK(on_close_request), w);
  g_signal_connect(w->window, "notify::is-active", G_CALLBACK(on_window_active),
                   w);
  g_signal_connect(w->window, "notify::scale-factor",
                   G_CALLBACK(on_scale_changed), w);

  // Keys are taken at the capture phase, before any GTK widget can claim them,
  // and forwarded to the browser.
  GtkEventController* keys = gtk_event_controller_key_new();
  gtk_event_controller_set_propagation_phase(keys, GTK_PHASE_CAPTURE);
  g_signal_connect(keys, "key-pressed", G_CALLBACK(on_key_pressed), w);
  g_signal_connect(keys, "key-released", G_CALLBACK(on_key_released), w);
  gtk_widget_add_controller(w->window, keys);
  w->keys = keys;

  // The browser needs an X window to live in, also when the window starts
  // hidden. Realizing makes one without showing it.
  gtk_widget_realize(w->window);
  ensure_child(w);
  GdkFrameClock* clock = frame_clock(w);
  if (clock != NULL) {
    g_signal_connect(clock, "after-paint", G_CALLBACK(on_frame_done), w);
  }

  return w;
}

int wails_cef_browser_create(void* handle, const char* url) {
  wails_window_t* w = (wails_window_t*)handle;
  if (w == NULL) return 0;

  if (w->child == 0) return 0;

  cef_window_info_t window_info = {0};
  window_info.size = sizeof(cef_window_info_t);
  window_info.parent_window = (cef_window_handle_t)w->child;
  window_info.bounds.x = 0;
  window_info.bounds.y = 0;
  // CEF scales these itself, so they are logical pixels.
  window_info.bounds.width = w->width;
  window_info.bounds.height = w->height;
  window_info.runtime_style = CEF_RUNTIME_STYLE_ALLOY;

  return wails_window_create_browser(
      &w->base, &window_info, wails_client_create(&w->base, NULL, NULL), url);
}

void wails_cef_browser_set_focus(void* handle, int focus) {
  cef_browser_host_t* host = browser_host((wails_window_t*)handle);
  if (host == NULL) return;
  host->set_focus(host, focus);
  host->base.release(&host->base);
}


// --- file drops -----------------------------------------------------------
//
// The drag has to be accepted by GTK, because the browser cannot take it: a
// drop on the browser's X window reaches neither CEF's drag handler nor the
// page. GTK4 already sets XdndAware on the toplevel it owns, so the pieces are
// there - except that Chromium also sets XdndAware on a window deeper in the
// same chain, and an XDND source picks the deepest aware window it finds. The
// browser therefore wins the drag and drops it on the floor.
//
// Clearing XdndAware from the browser's windows leaves GTK's toplevel the only
// candidate, and the drop arrives where something is listening for it.

static Atom xdnd_aware_atom(Display* dpy) {
  return XInternAtom(dpy, "XdndAware", False);
}

// clear_xdnd_below removes XdndAware from a window and everything under it.
static void clear_xdnd_below(Display* dpy, Window win, int depth) {
  if (depth > 6) return;  // the browser's tree is shallow; do not walk forever
  XDeleteProperty(dpy, win, xdnd_aware_atom(dpy));

  Window root = 0, parent = 0, *kids = NULL;
  unsigned int n = 0;
  if (!XQueryTree(dpy, win, &root, &parent, &kids, &n)) return;
  for (unsigned int i = 0; i < n; i++) {
    clear_xdnd_below(dpy, kids[i], depth + 1);
  }
  if (kids) XFree(kids);
}

// wails_cef_window_claim_drops takes the drag away from the browser so that the
// toolkit can have it. Called once the browser exists, since its windows are
// what have to be cleared.
void wails_cef_window_claim_drops(void* handle) {
  wails_window_t* w = (wails_window_t*)handle;
  Display* dpy = wails_display();
  if (w == NULL || dpy == NULL || w->child == 0) return;
  clear_xdnd_below(dpy, w->child, 0);
  XSync(dpy, False);
}

static gboolean on_drop_accept(GtkDropTarget* target, GdkDrop* drop,
                               gpointer data) {
  GdkContentFormats* formats = gdk_drop_get_formats(drop);
  return gdk_content_formats_contain_gtype(formats, GDK_TYPE_FILE_LIST);
}

static GdkDragAction on_drop_enter(GtkDropTarget* target, gdouble x, gdouble y,
                                   gpointer data) {
  goCefDropEnter((unsigned int)GPOINTER_TO_UINT(data));
  return GDK_ACTION_COPY;
}

static void on_drop_leave(GtkDropTarget* target, gpointer data) {
  goCefDropLeave((unsigned int)GPOINTER_TO_UINT(data));
}

static GdkDragAction on_drop_motion(GtkDropTarget* target, gdouble x, gdouble y,
                                    gpointer data) {
  return GDK_ACTION_COPY;
}

static gboolean on_drop(GtkDropTarget* target, const GValue* value, gdouble x,
                        gdouble y, gpointer data) {
  if (!G_VALUE_HOLDS(value, GDK_TYPE_FILE_LIST)) return FALSE;
  GSList* files = g_value_get_boxed(value);
  if (files == NULL) return FALSE;

  guint count = g_slist_length(files);
  if (count == 0) return FALSE;

  char** paths = g_new0(char*, count + 1);
  guint i = 0;
  for (GSList* l = files; l != NULL; l = l->next) {
    paths[i++] = g_file_get_path(G_FILE(l->data));
  }

  goCefDropFiles((unsigned int)GPOINTER_TO_UINT(data), paths, (int)count,
                 (int)x, (int)y);

  for (i = 0; i < count; i++) g_free(paths[i]);
  g_free(paths);
  return TRUE;
}

// The controller goes on the toplevel: the drawing area is covered by a foreign
// X window, and GTK will not route a drop to a widget it cannot hit-test the
// pointer onto.
void wails_cef_window_enable_drops(void* handle) {
  wails_window_t* w = (wails_window_t*)handle;
  if (w == NULL || w->window == NULL) return;

  GtkDropTarget* target =
      gtk_drop_target_new(GDK_TYPE_FILE_LIST, GDK_ACTION_COPY);
  gtk_event_controller_set_propagation_phase(GTK_EVENT_CONTROLLER(target),
                                             GTK_PHASE_CAPTURE);
  g_signal_connect(target, "accept", G_CALLBACK(on_drop_accept),
                   GUINT_TO_POINTER(w->base.window_id));
  g_signal_connect(target, "enter", G_CALLBACK(on_drop_enter),
                   GUINT_TO_POINTER(w->base.window_id));
  g_signal_connect(target, "leave", G_CALLBACK(on_drop_leave),
                   GUINT_TO_POINTER(w->base.window_id));
  g_signal_connect(target, "motion", G_CALLBACK(on_drop_motion),
                   GUINT_TO_POINTER(w->base.window_id));
  g_signal_connect(target, "drop", G_CALLBACK(on_drop),
                   GUINT_TO_POINTER(w->base.window_id));
  gtk_widget_add_controller(w->window, GTK_EVENT_CONTROLLER(target));
}

// --- window properties ----------------------------------------------------

void wails_cef_window_set_title(void* handle, const char* title) {
  wails_window_t* w = (wails_window_t*)handle;
  if (w == NULL || title == NULL) return;
  gtk_window_set_title(GTK_WINDOW(w->window), title);
}

void wails_cef_window_set_size(void* handle, int width, int height) {
  wails_window_t* w = (wails_window_t*)handle;
  if (w == NULL || width <= 0 || height <= 0) return;
  gtk_window_set_default_size(GTK_WINDOW(w->window), width, height);
}

void wails_cef_window_get_size(void* handle, int* width, int* height) {
  wails_window_t* w = (wails_window_t*)handle;
  if (w == NULL) return;
  int ww = gtk_widget_get_width(w->window);
  int hh = gtk_widget_get_height(w->window);
  // Before the window is mapped GTK reports zero; fall back to what was asked
  // for so a size query during startup is not a lie.
  if (width != NULL) *width = ww > 0 ? ww : w->width;
  if (height != NULL) *height = hh > 0 ? hh : w->height;
}

// GTK4 removed window positioning: gtk_window_move and gtk_window_get_position
// are gone, because Wayland has no concept of them. This backend is X11-only
// anyway, so position goes through the X server directly.
void wails_cef_window_set_position(void* handle, int x, int y) {
  wails_window_t* w = (wails_window_t*)handle;
  Display* dpy = wails_display();
  if (w == NULL || dpy == NULL) return;
  if (!gtk_widget_get_mapped(w->window)) {
    // The window manager places a window when it appears.
    w->positioned = 1;
    w->x = x;
    w->y = y;
    return;
  }
  unsigned long xid = wails_cef_window_xid(handle);
  if (xid == 0) return;
  int scale = window_scale(w);
  XMoveWindow(dpy, (Window)xid, x * scale, y * scale);
  XFlush(dpy);
}

void wails_cef_window_get_position(void* handle, int* x, int* y) {
  wails_window_t* w = (wails_window_t*)handle;
  if (x != NULL) *x = w != NULL && w->positioned ? w->x : 0;
  if (y != NULL) *y = w != NULL && w->positioned ? w->y : 0;
  if (w == NULL || w->positioned) return;
  Display* dpy = wails_display();
  unsigned long xid = wails_cef_window_xid(handle);
  if (dpy == NULL || xid == 0) return;

  // The window manager reparents the toplevel into a frame, so the toplevel's
  // own x and y are relative to that frame rather than to the root. Translating
  // to the root is what the caller means by position.
  Window child = 0;
  int rx = 0, ry = 0;
  if (XTranslateCoordinates(dpy, (Window)xid, DefaultRootWindow(dpy), 0, 0, &rx,
                            &ry, &child)) {
    int scale = window_scale(w);
    if (x != NULL) *x = rx / scale;
    if (y != NULL) *y = ry / scale;
  }
}

void wails_cef_window_set_min_size(void* handle, int width, int height) {
  wails_window_t* w = (wails_window_t*)handle;
  if (w == NULL) return;
  // GTK writes the window's size hints itself, from this.
  gtk_widget_set_size_request(w->window, width > 0 ? width : -1,
                              height > 0 ? height : -1);
}

void wails_cef_window_set_max_size(void* handle, int width, int height) {
  wails_window_t* w = (wails_window_t*)handle;
  if (w == NULL) return;
  w->max_width = width > 0 ? width : 0;
  w->max_height = height > 0 ? height : 0;
  apply_max_size(w, 1);
}

void wails_cef_window_show(void* handle) {
  wails_window_t* w = (wails_window_t*)handle;
  if (w == NULL) return;
  gtk_window_present(GTK_WINDOW(w->window));
  if (w->positioned) {
    w->positioned = 0;
    wails_cef_window_set_position(w, w->x, w->y);
  }
  if (w->on_top) wails_cef_window_set_always_on_top(w, 1);
}

void wails_cef_window_hide(void* handle) {
  wails_window_t* w = (wails_window_t*)handle;
  if (w == NULL) return;
  gtk_widget_set_visible(w->window, FALSE);
}

int wails_cef_window_is_visible(void* handle) {
  wails_window_t* w = (wails_window_t*)handle;
  if (w == NULL) return 0;
  return gtk_widget_get_visible(w->window) ? 1 : 0;
}

void wails_cef_window_minimise(void* handle) {
  wails_window_t* w = (wails_window_t*)handle;
  if (w == NULL) return;
  gtk_window_minimize(GTK_WINDOW(w->window));
}

void wails_cef_window_unminimise(void* handle) {
  wails_window_t* w = (wails_window_t*)handle;
  if (w == NULL) return;
  gtk_window_unminimize(GTK_WINDOW(w->window));
}

int wails_cef_window_is_minimised(void* handle) {
  wails_window_t* w = (wails_window_t*)handle;
  if (w == NULL) return 0;
  GdkSurface* surface = gtk_native_get_surface(GTK_NATIVE(w->window));
  if (surface == NULL || !GDK_IS_TOPLEVEL(surface)) return 0;
  GdkToplevelState state = gdk_toplevel_get_state(GDK_TOPLEVEL(surface));
  return (state & GDK_TOPLEVEL_STATE_MINIMIZED) != 0;
}

void wails_cef_window_maximise(void* handle) {
  wails_window_t* w = (wails_window_t*)handle;
  if (w == NULL) return;
  gtk_window_maximize(GTK_WINDOW(w->window));
}

void wails_cef_window_unmaximise(void* handle) {
  wails_window_t* w = (wails_window_t*)handle;
  if (w == NULL) return;
  gtk_window_unmaximize(GTK_WINDOW(w->window));
}

int wails_cef_window_is_maximised(void* handle) {
  wails_window_t* w = (wails_window_t*)handle;
  if (w == NULL) return 0;
  return gtk_window_is_maximized(GTK_WINDOW(w->window)) ? 1 : 0;
}

void wails_cef_window_fullscreen(void* handle) {
  wails_window_t* w = (wails_window_t*)handle;
  if (w == NULL) return;
  gtk_window_fullscreen(GTK_WINDOW(w->window));
}

void wails_cef_window_unfullscreen(void* handle) {
  wails_window_t* w = (wails_window_t*)handle;
  if (w == NULL) return;
  gtk_window_unfullscreen(GTK_WINDOW(w->window));
}

int wails_cef_window_is_fullscreen(void* handle) {
  wails_window_t* w = (wails_window_t*)handle;
  if (w == NULL) return 0;
  return gtk_window_is_fullscreen(GTK_WINDOW(w->window)) ? 1 : 0;
}

void wails_cef_window_set_frameless(void* handle, int frameless) {
  wails_window_t* w = (wails_window_t*)handle;
  if (w == NULL) return;
  gtk_window_set_decorated(GTK_WINDOW(w->window), frameless ? FALSE : TRUE);
}

// Moving and resizing a frameless window by dragging its content.
//
// Neither of the obvious routes works here, and both were tried. Sending
// _NET_WM_MOVERESIZE does nothing even though Openbox advertises support for
// it, and gdk_toplevel_begin_move does nothing either. The reason is the same
// in both cases: the button press left an *implicit* pointer grab, owned by
// Chromium's X connection because the pointer is over the browser's window,
// and an implicit grab cannot be handed over or released - XUngrabPointer only
// affects an active grab, and this one ends when the button does. So the
// window manager can never take the drag over.
//
// The window is therefore moved directly, following the pointer on a timer
// until the button comes back up. The default Linux build has no need for any
// of this because its webview is a GTK widget, so GTK owns the grab and
// gdk_toplevel_begin_move simply works.

static gboolean drag_end(wails_window_t* w) {
  w->drag_edge = WAILS_DRAG_IDLE;
  w->drag_source = 0;
  return G_SOURCE_REMOVE;
}

static gboolean drag_tick(gpointer data) {
  wails_window_t* w = (wails_window_t*)data;
  Display* dpy = wails_display();
  if (dpy == NULL || w->drag_edge == WAILS_DRAG_IDLE) return drag_end(w);

  Window root = DefaultRootWindow(dpy), child = 0;
  int root_x = 0, root_y = 0, win_x = 0, win_y = 0;
  unsigned int mask = 0;
  if (!XQueryPointer(dpy, root, &root, &child, &root_x, &root_y, &win_x, &win_y,
                     &mask)) {
    return drag_end(w);
  }

  // The drag lasts as long as the button is held.
  if (!(mask & Button1Mask)) {
    return drag_end(w);
  }

  int scale = window_scale(w);
  int dx = (root_x - w->drag_origin_x) / scale;
  int dy = (root_y - w->drag_origin_y) / scale;

  if (w->drag_edge == WAILS_DRAG_MOVE) {
    wails_cef_window_set_position(w, w->drag_start_x + dx,
                                  w->drag_start_y + dy);
    return G_SOURCE_CONTINUE;
  }

  // A resize moves the opposite edge, so dragging a left or top edge changes
  // the position as well as the size.
  int x = w->drag_start_x, y = w->drag_start_y;
  int width = w->drag_start_w, height = w->drag_start_h;
  switch (w->drag_edge) {
    case GDK_SURFACE_EDGE_NORTH_WEST: x += dx; y += dy; width -= dx; height -= dy; break;
    case GDK_SURFACE_EDGE_NORTH:      y += dy; height -= dy; break;
    case GDK_SURFACE_EDGE_NORTH_EAST: y += dy; width += dx; height -= dy; break;
    case GDK_SURFACE_EDGE_WEST:       x += dx; width -= dx; break;
    case GDK_SURFACE_EDGE_EAST:       width += dx; break;
    case GDK_SURFACE_EDGE_SOUTH_WEST: x += dx; width -= dx; height += dy; break;
    case GDK_SURFACE_EDGE_SOUTH:      height += dy; break;
    case GDK_SURFACE_EDGE_SOUTH_EAST: width += dx; height += dy; break;
    default: return G_SOURCE_CONTINUE;
  }
  if (width < 1) width = 1;
  if (height < 1) height = 1;

  gtk_window_set_default_size(GTK_WINDOW(w->window), width, height);
  if (x != w->drag_start_x || y != w->drag_start_y) {
    wails_cef_window_set_position(w, x, y);
  }
  return G_SOURCE_CONTINUE;
}

// edge is a GdkSurfaceEdge for a resize, or -1 for a move.
void wails_cef_window_begin_moveresize(void* handle, int edge) {
  wails_window_t* w = (wails_window_t*)handle;
  Display* dpy = wails_display();
  if (w == NULL || dpy == NULL) return;
  if (w->drag_edge != WAILS_DRAG_IDLE) return;  // already dragging

  Window root = DefaultRootWindow(dpy), child = 0;
  int root_x = 0, root_y = 0, win_x = 0, win_y = 0;
  unsigned int mask = 0;
  if (!XQueryPointer(dpy, root, &root, &child, &root_x, &root_y, &win_x, &win_y,
                     &mask)) {
    return;
  }

  wails_cef_window_get_position(w, &w->drag_start_x, &w->drag_start_y);
  wails_cef_window_get_size(w, &w->drag_start_w, &w->drag_start_h);
  w->drag_origin_x = root_x;
  w->drag_origin_y = root_y;
  w->drag_edge = edge;

  w->drag_source = g_timeout_add(16, drag_tick, w);
}

void wails_cef_window_set_resizable(void* handle, int resizable) {
  wails_window_t* w = (wails_window_t*)handle;
  if (w == NULL) return;
  gtk_window_set_resizable(GTK_WINDOW(w->window), resizable ? TRUE : FALSE);
}

// GTK4 dropped gtk_window_set_keep_above, so always-on-top is asked of the
// window manager directly through the EWMH state protocol.
void wails_cef_window_set_always_on_top(void* handle, int on_top) {
  wails_window_t* w = (wails_window_t*)handle;
  if (w == NULL) return;
  // The window manager only listens for a window that is there, and forgets when
  // the window is hidden, so this is asked for again when it is shown.
  w->on_top = on_top;
  if (!gtk_widget_get_mapped(w->window)) return;
  Display* dpy = wails_display();
  unsigned long xid = wails_cef_window_xid(handle);
  if (dpy == NULL || xid == 0) return;

  XEvent ev = {0};
  ev.xclient.type = ClientMessage;
  ev.xclient.window = (Window)xid;
  ev.xclient.message_type = XInternAtom(dpy, "_NET_WM_STATE", False);
  ev.xclient.format = 32;
  ev.xclient.data.l[0] = on_top ? 1 : 0;  // _NET_WM_STATE_ADD / _REMOVE
  ev.xclient.data.l[1] =
      (long)XInternAtom(dpy, "_NET_WM_STATE_ABOVE", False);
  ev.xclient.data.l[2] = 0;
  ev.xclient.data.l[3] = 1;  // normal application

  XSendEvent(dpy, DefaultRootWindow(dpy), False,
             SubstructureRedirectMask | SubstructureNotifyMask, &ev);
  XFlush(dpy);
}

void wails_cef_window_center(void* handle) {
  wails_window_t* w = (wails_window_t*)handle;
  if (w == NULL) return;

  GdkDisplay* display = gdk_display_get_default();
  if (display == NULL) return;

  GdkSurface* surface = NULL;
  GtkNative* native = gtk_widget_get_native(w->window);
  if (native != NULL) surface = gtk_native_get_surface(native);

  GdkMonitor* monitor = NULL;
  if (surface != NULL) monitor = gdk_display_get_monitor_at_surface(display, surface);
  if (monitor == NULL) {
    GListModel* monitors = gdk_display_get_monitors(display);
    if (monitors != NULL && g_list_model_get_n_items(monitors) > 0) {
      monitor = (GdkMonitor*)g_list_model_get_item(monitors, 0);
    }
  }
  if (monitor == NULL) return;

  GdkRectangle geo;
  gdk_monitor_get_geometry(monitor, &geo);

  int ww = 0, hh = 0;
  wails_cef_window_get_size(handle, &ww, &hh);
  wails_cef_window_set_position(handle, geo.x + (geo.width - ww) / 2,
                                geo.y + (geo.height - hh) / 2);
}

void wails_cef_window_focus(void* handle) {
  wails_window_t* w = (wails_window_t*)handle;
  if (w == NULL) return;
  gtk_window_present(GTK_WINDOW(w->window));
}

int wails_cef_window_is_focused(void* handle) {
  wails_window_t* w = (wails_window_t*)handle;
  if (w == NULL) return 0;
  return w->focused;
}

void wails_cef_window_set_background_colour(void* handle, int r, int g, int b,
                                            int a) {
  wails_window_t* w = (wails_window_t*)handle;
  Display* dpy = wails_display();
  if (w == NULL || dpy == NULL || w->child == 0) return;
  // The browser covers the child window, so this only shows before the first
  // paint - but that is exactly the flash the setting exists to control.
  unsigned long pixel = ((unsigned long)(r & 0xff) << 16) |
                        ((unsigned long)(g & 0xff) << 8) |
                        (unsigned long)(b & 0xff);
  XSetWindowBackground(dpy, w->child, pixel);
  XClearWindow(dpy, w->child);
  XFlush(dpy);
}

unsigned long wails_cef_window_xid(void* handle) {
  wails_window_t* w = (wails_window_t*)handle;
  if (w == NULL || w->window == NULL) return 0;
  GtkNative* native = gtk_widget_get_native(w->window);
  if (native == NULL) return 0;
  GdkSurface* surface = gtk_native_get_surface(native);
  if (surface == NULL) return 0;
  return (unsigned long)gdk_x11_surface_get_xid(surface);
}


// --- menus ----------------------------------------------------------------
//
// GTK4 builds menus from a GMenu model rather than from widgets, and an item
// does something by activating an action. All the actions live in one group
// inserted into every window under the "app" prefix, which is what lets a menu
// model be shared between windows without rebuilding it per window.

static GSimpleActionGroup* menu_actions = NULL;

static GActionGroup* menu_action_group(void) {
  if (menu_actions == NULL) {
    menu_actions = g_simple_action_group_new();
  }
  return G_ACTION_GROUP(menu_actions);
}

static void on_menu_action(GSimpleAction* action, GVariant* parameter,
                           gpointer user_data) {
  goCefMenuItemClicked((unsigned int)GPOINTER_TO_UINT(user_data));
}

// A radio group is one stateful action whose value is the chosen item's id, so
// activating a member both reports the click and moves the mark.
static void on_menu_radio_action(GSimpleAction* action, GVariant* parameter,
                                 gpointer user_data) {
  if (parameter == NULL) return;
  const char* value = g_variant_get_string(parameter, NULL);
  g_simple_action_set_state(action, parameter);
  goCefMenuItemClicked((unsigned int)strtoul(value, NULL, 10));
}

static void action_name_for_item(char* out, size_t len, unsigned int item_id) {
  snprintf(out, len, "item%u", item_id);
}

static void action_name_for_group(char* out, size_t len,
                                  unsigned int group_id) {
  snprintf(out, len, "radio%u", group_id);
}

void* wails_cef_menu_new(void) { return g_menu_new(); }

void wails_cef_menu_unref(void* menu) {
  if (menu != NULL) g_object_unref(G_OBJECT(menu));
}

// apply_common finishes an item off: the accelerator is display only here,
// because the key that actually fires it is matched by Wails' own key binding
// path, and a disabled item is expressed by disabling its action.
static void apply_common(GMenuItem* item, GSimpleAction* action,
                         const char* accelerator, int enabled) {
  if (accelerator != NULL && *accelerator != '\0') {
    g_menu_item_set_attribute(item, "accel", "s", accelerator);
  }
  if (action != NULL) {
    g_simple_action_set_enabled(action, enabled ? TRUE : FALSE);
  }
}

void wails_cef_menu_append_item(void* menu, const char* label,
                                unsigned int item_id, const char* accelerator,
                                int enabled) {
  char name[64];
  action_name_for_item(name, sizeof(name), item_id);

  char full[80];
  snprintf(full, sizeof(full), "app.%s", name);

  GSimpleAction* action = g_simple_action_new(name, NULL);
  g_signal_connect(action, "activate", G_CALLBACK(on_menu_action),
                   GUINT_TO_POINTER(item_id));
  g_action_map_add_action(G_ACTION_MAP(menu_action_group()), G_ACTION(action));

  GMenuItem* item = g_menu_item_new(label, full);
  apply_common(item, action, accelerator, enabled);
  g_menu_append_item(G_MENU(menu), item);

  g_object_unref(item);
  g_object_unref(action);
}

void wails_cef_menu_append_check(void* menu, const char* label,
                                 unsigned int item_id, int checked,
                                 const char* accelerator, int enabled) {
  char name[64];
  action_name_for_item(name, sizeof(name), item_id);

  char full[80];
  snprintf(full, sizeof(full), "app.%s", name);

  // A stateful boolean action is what makes GTK draw the tick. The state is
  // not toggled here: Wails owns the checked state and calls back through
  // wails_cef_menu_set_checked once it has updated it.
  GSimpleAction* action = g_simple_action_new_stateful(
      name, NULL, g_variant_new_boolean(checked ? TRUE : FALSE));
  g_signal_connect(action, "activate", G_CALLBACK(on_menu_action),
                   GUINT_TO_POINTER(item_id));
  g_action_map_add_action(G_ACTION_MAP(menu_action_group()), G_ACTION(action));

  GMenuItem* item = g_menu_item_new(label, full);
  apply_common(item, action, accelerator, enabled);
  g_menu_append_item(G_MENU(menu), item);

  g_object_unref(item);
  g_object_unref(action);
}

void wails_cef_menu_append_radio(void* menu, const char* label,
                                 unsigned int item_id, unsigned int group_id,
                                 int checked, const char* accelerator,
                                 int enabled) {
  char group[64];
  action_name_for_group(group, sizeof(group), group_id);

  char value[32];
  snprintf(value, sizeof(value), "%u", item_id);

  // One action per group, created by whichever member is appended first.
  GAction* existing = g_action_map_lookup_action(
      G_ACTION_MAP(menu_action_group()), group);
  GSimpleAction* action = NULL;
  if (existing == NULL) {
    action = g_simple_action_new_stateful(group, G_VARIANT_TYPE_STRING,
                                          g_variant_new_string(value));
    g_signal_connect(action, "activate", G_CALLBACK(on_menu_radio_action),
                     NULL);
    g_action_map_add_action(G_ACTION_MAP(menu_action_group()),
                            G_ACTION(action));
    g_object_unref(action);
  } else {
    action = G_SIMPLE_ACTION(existing);
    if (checked) {
      g_simple_action_set_state(action, g_variant_new_string(value));
    }
  }

  char full[80];
  snprintf(full, sizeof(full), "app.%s", group);

  GMenuItem* item = g_menu_item_new(label, NULL);
  g_menu_item_set_action_and_target_value(item, full,
                                          g_variant_new_string(value));
  apply_common(item, NULL, accelerator, enabled);
  g_menu_append_item(G_MENU(menu), item);
  g_object_unref(item);
}

void wails_cef_menu_append_submenu(void* menu, const char* label,
                                   void* submenu) {
  g_menu_append_submenu(G_MENU(menu), label, G_MENU_MODEL(submenu));
}

void wails_cef_menu_append_section(void* menu, void* section) {
  g_menu_append_section(G_MENU(menu), NULL, G_MENU_MODEL(section));
}

void wails_cef_menu_set_enabled(unsigned int item_id, int enabled) {
  char name[64];
  action_name_for_item(name, sizeof(name), item_id);
  GAction* action =
      g_action_map_lookup_action(G_ACTION_MAP(menu_action_group()), name);
  if (action != NULL) {
    g_simple_action_set_enabled(G_SIMPLE_ACTION(action),
                                enabled ? TRUE : FALSE);
  }
}

void wails_cef_menu_set_checked(unsigned int item_id, int checked) {
  char name[64];
  action_name_for_item(name, sizeof(name), item_id);
  GAction* action =
      g_action_map_lookup_action(G_ACTION_MAP(menu_action_group()), name);
  if (action != NULL) {
    g_simple_action_set_state(G_SIMPLE_ACTION(action),
                              g_variant_new_boolean(checked ? TRUE : FALSE));
  }
}

void wails_cef_menu_set_radio(unsigned int group_id, unsigned int item_id) {
  char group[64];
  action_name_for_group(group, sizeof(group), group_id);
  GAction* action =
      g_action_map_lookup_action(G_ACTION_MAP(menu_action_group()), group);
  if (action == NULL) return;
  char value[32];
  snprintf(value, sizeof(value), "%u", item_id);
  g_simple_action_set_state(G_SIMPLE_ACTION(action),
                            g_variant_new_string(value));
}

void wails_cef_window_set_menubar(void* handle, void* menu) {
  wails_window_t* w = (wails_window_t*)handle;
  if (w == NULL) return;

  if (w->menubar != NULL) {
    gtk_box_remove(GTK_BOX(w->box), w->menubar);
    w->menubar = NULL;
  }
  if (menu == NULL) return;

  w->menubar = gtk_popover_menu_bar_new_from_model(G_MENU_MODEL(menu));
  gtk_box_prepend(GTK_BOX(w->box), w->menubar);

  // The actions the items refer to have to be reachable from the window, or
  // every item is drawn insensitive and nothing fires.
  gtk_widget_insert_action_group(w->window, "app", menu_action_group());
}

void wails_cef_window_set_menubar_visible(void* handle, int visible) {
  wails_window_t* w = (wails_window_t*)handle;
  if (w == NULL || w->menubar == NULL) return;
  gtk_widget_set_visible(w->menubar, visible ? TRUE : FALSE);
}

int wails_cef_window_menubar_visible(void* handle) {
  wails_window_t* w = (wails_window_t*)handle;
  if (w == NULL || w->menubar == NULL) return 0;
  return gtk_widget_get_visible(w->menubar) ? 1 : 0;
}

void wails_cef_window_context_menu(void* handle, void* menu, int x, int y) {
  wails_window_t* w = (wails_window_t*)handle;
  if (w == NULL || menu == NULL) return;

  GtkWidget* popover = gtk_popover_menu_new_from_model(G_MENU_MODEL(menu));
  gtk_widget_set_parent(popover, w->area);
  gtk_popover_set_has_arrow(GTK_POPOVER(popover), FALSE);

  // The point is in browser coordinates, which are the drawing area's.
  GdkRectangle at = {x, y, 1, 1};
  gtk_popover_set_pointing_to(GTK_POPOVER(popover), &at);

  gtk_widget_insert_action_group(w->window, "app", menu_action_group());
  gtk_popover_popup(GTK_POPOVER(popover));
}

// --- browser operations ---------------------------------------------------

void wails_cef_browser_load_url(void* handle, const char* url) {
  wails_window_t* w = (wails_window_t*)handle;
  if (w == NULL || w->base.browser == NULL) return;
  cef_frame_t* frame = w->base.browser->get_main_frame(w->base.browser);
  if (frame == NULL) return;
  cef_string_t cef_url = {0};
  set_str(&cef_url, url);
  frame->load_url(frame, &cef_url);
  cef_string_clear(&cef_url);
  frame->base.release(&frame->base);
}

void wails_cef_exec_js(void* handle, const char* code) {
  wails_window_t* w = (wails_window_t*)handle;
  if (w == NULL || w->base.browser == NULL) return;
  cef_frame_t* frame = w->base.browser->get_main_frame(w->base.browser);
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
  wails_window_t* w = (wails_window_t*)handle;
  if (w == NULL || w->base.browser == NULL) return;
  if (ignore_cache) {
    w->base.browser->reload_ignore_cache(w->base.browser);
  } else {
    w->base.browser->reload(w->base.browser);
  }
}

void wails_cef_open_devtools(void* handle) {
  cef_browser_host_t* host = browser_host((wails_window_t*)handle);
  if (host == NULL) return;

  cef_window_info_t window_info = {0};
  window_info.size = sizeof(cef_window_info_t);
  window_info.bounds.x = 0;
  window_info.bounds.y = 0;
  window_info.bounds.width = 900;
  window_info.bounds.height = 700;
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


// --- dialogs --------------------------------------------------------------
//
// GTK4 replaced the modal, run-to-completion dialogs with asynchronous ones, so
// every call here returns immediately and reports through Go later. That suits
// Wails, whose file dialogs already hand back a channel.
//
// The parent is the window's GTK toplevel rather than anything of CEF's: the
// dialog belongs to the application, not to the browser inside it.

static GtkWindow* dialog_parent(void* handle) {
  wails_window_t* w = (wails_window_t*)handle;
  if (w == NULL || w->window == NULL) return NULL;
  return GTK_WINDOW(w->window);
}

typedef struct {
  unsigned int request_id;
} dialog_request_t;

static void on_alert_dialog_finish(GObject* source, GAsyncResult* result,
                                   gpointer user_data) {
  dialog_request_t* req = (dialog_request_t*)user_data;
  GError* error = NULL;
  int button = gtk_alert_dialog_choose_finish(GTK_ALERT_DIALOG(source), result,
                                              &error);
  if (error != NULL) {
    // Dismissed rather than answered - Escape, or the window closed. Wails
    // treats that as no button, which is what -1 means to the Go side.
    button = -1;
    g_error_free(error);
  }
  goCefDialogButton(req->request_id, button);
  g_free(req);
}

void wails_cef_dialog_message(void* win, unsigned int request_id,
                              const char* title, const char* message,
                              const char* const* buttons, int button_count,
                              int default_button, int cancel_button) {
  GtkAlertDialog* dialog = gtk_alert_dialog_new("%s", title ? title : "");
  if (message != NULL && *message != '\0') {
    gtk_alert_dialog_set_detail(dialog, message);
  }
  if (buttons != NULL && button_count > 0) {
    gtk_alert_dialog_set_buttons(dialog, buttons);
    if (default_button >= 0 && default_button < button_count) {
      gtk_alert_dialog_set_default_button(dialog, default_button);
    }
    if (cancel_button >= 0 && cancel_button < button_count) {
      gtk_alert_dialog_set_cancel_button(dialog, cancel_button);
    }
  }

  dialog_request_t* req = g_new0(dialog_request_t, 1);
  req->request_id = request_id;

  gtk_alert_dialog_choose(dialog, dialog_parent(win), NULL,
                          on_alert_dialog_finish, req);
  g_object_unref(dialog);
}

// report_file hands one chosen path to Go.
static void report_file(unsigned int request_id, GFile* file) {
  if (file == NULL) return;
  char* path = g_file_get_path(file);
  if (path != NULL) {
    goCefFilePath(request_id, path);
    g_free(path);
  }
}

// report_files hands over a list of them, which is what the "multiple" shapes
// of GtkFileDialog return.
static void report_files(unsigned int request_id, GListModel* files) {
  if (files == NULL) return;
  guint n = g_list_model_get_n_items(files);
  for (guint i = 0; i < n; i++) {
    GFile* file = G_FILE(g_list_model_get_item(files, i));
    report_file(request_id, file);
    if (file != NULL) g_object_unref(file);
  }
}

// The five finish callbacks differ only in which _finish function they call;
// each reports whatever was chosen and then closes the request off, so the Go
// side always sees exactly one goCefFileDone per dialog, cancelled or not.
#define FILE_FINISH(name, finish_call, reporter)                              \
  static void name(GObject* source, GAsyncResult* result,                     \
                   gpointer user_data) {                                      \
    dialog_request_t* req = (dialog_request_t*)user_data;                     \
    GError* error = NULL;                                                     \
    GtkFileDialog* dialog = GTK_FILE_DIALOG(source);                          \
    typeof(finish_call) chosen = finish_call;                                 \
    if (error != NULL) {                                                      \
      g_error_free(error);                                                    \
    } else if (chosen != NULL) {                                              \
      reporter(req->request_id, chosen);                                      \
      g_object_unref(chosen);                                                 \
    }                                                                         \
    goCefFileDone(req->request_id);                                           \
    g_free(req);                                                              \
  }

FILE_FINISH(on_open_finish, gtk_file_dialog_open_finish(dialog, result, &error),
            report_file)
FILE_FINISH(on_open_multiple_finish,
            gtk_file_dialog_open_multiple_finish(dialog, result, &error),
            report_files)
FILE_FINISH(on_select_folder_finish,
            gtk_file_dialog_select_folder_finish(dialog, result, &error),
            report_file)
FILE_FINISH(on_select_multiple_folders_finish,
            gtk_file_dialog_select_multiple_folders_finish(dialog, result,
                                                           &error),
            report_files)
FILE_FINISH(on_save_finish, gtk_file_dialog_save_finish(dialog, result, &error),
            report_file)

void wails_cef_dialog_file(void* win, unsigned int request_id,
                           const char* title, const char* accept_label,
                           const char* directory, const char* filename,
                           const char* const* filter_names,
                           const char* const* filter_patterns,
                           int filter_count, int save, int multiple,
                           int folder) {
  GtkFileDialog* dialog = gtk_file_dialog_new();
  if (title != NULL && *title != '\0') {
    gtk_file_dialog_set_title(dialog, title);
  }
  if (accept_label != NULL && *accept_label != '\0') {
    gtk_file_dialog_set_accept_label(dialog, accept_label);
  }
  if (directory != NULL && *directory != '\0') {
    GFile* folder_file = g_file_new_for_path(directory);
    gtk_file_dialog_set_initial_folder(dialog, folder_file);
    g_object_unref(folder_file);
  }
  if (filename != NULL && *filename != '\0') {
    gtk_file_dialog_set_initial_name(dialog, filename);
  }

  if (filter_count > 0 && filter_names != NULL && filter_patterns != NULL) {
    GListStore* store = g_list_store_new(gtk_file_filter_get_type());
    for (int i = 0; i < filter_count; i++) {
      GtkFileFilter* filter = gtk_file_filter_new();
      gtk_file_filter_set_name(filter, filter_names[i]);
      // A Wails filter carries its patterns semicolon separated in one string.
      gchar** patterns = g_strsplit(filter_patterns[i], ";", -1);
      for (int p = 0; patterns[p] != NULL; p++) {
        gchar* trimmed = g_strstrip(patterns[p]);
        if (strlen(trimmed) > 0) {
          gtk_file_filter_add_pattern(filter, trimmed);
        }
      }
      g_strfreev(patterns);
      g_list_store_append(store, filter);
      g_object_unref(filter);
    }
    gtk_file_dialog_set_filters(dialog, G_LIST_MODEL(store));
    g_object_unref(store);
  }

  dialog_request_t* req = g_new0(dialog_request_t, 1);
  req->request_id = request_id;

  GtkWindow* parent = dialog_parent(win);

  if (save) {
    gtk_file_dialog_save(dialog, parent, NULL, on_save_finish, req);
  } else if (folder && multiple) {
    gtk_file_dialog_select_multiple_folders(dialog, parent, NULL,
                                            on_select_multiple_folders_finish,
                                            req);
  } else if (folder) {
    gtk_file_dialog_select_folder(dialog, parent, NULL,
                                  on_select_folder_finish, req);
  } else if (multiple) {
    gtk_file_dialog_open_multiple(dialog, parent, NULL,
                                  on_open_multiple_finish, req);
  } else {
    gtk_file_dialog_open(dialog, parent, NULL, on_open_finish, req);
  }

  g_object_unref(dialog);
}

// --- screens --------------------------------------------------------------

int wails_cef_screen_count(void) {
  GdkDisplay* display = gdk_display_get_default();
  if (display == NULL) return 0;
  GListModel* monitors = gdk_display_get_monitors(display);
  if (monitors == NULL) return 0;
  return (int)g_list_model_get_n_items(monitors);
}

int wails_cef_screen_at(int index, int* x, int* y, int* width, int* height,
                        int* wx, int* wy, int* wwidth, int* wheight,
                        double* scale, int* primary, char* name,
                        int name_len) {
  GdkDisplay* display = gdk_display_get_default();
  if (display == NULL) return 0;
  GListModel* monitors = gdk_display_get_monitors(display);
  if (monitors == NULL) return 0;
  if (index < 0 || index >= (int)g_list_model_get_n_items(monitors)) return 0;

  GdkMonitor* monitor = (GdkMonitor*)g_list_model_get_item(monitors, index);
  if (monitor == NULL) return 0;

  GdkRectangle geo;
  gdk_monitor_get_geometry(monitor, &geo);
  if (x) *x = geo.x;
  if (y) *y = geo.y;
  if (width) *width = geo.width;
  if (height) *height = geo.height;

  // GTK4 does not report a work area, so the full geometry stands in for it.
  // That differs from the default Linux build, which has the same limitation
  // under GTK4.
  if (wx) *wx = geo.x;
  if (wy) *wy = geo.y;
  if (wwidth) *wwidth = geo.width;
  if (wheight) *wheight = geo.height;

  if (scale) *scale = gdk_monitor_get_scale(monitor);

  // GDK has no notion of a primary monitor under GTK4; the first one reported
  // stands in for it.
  if (primary) *primary = (index == 0) ? 1 : 0;

  if (name != NULL && name_len > 0) {
    const char* connector = gdk_monitor_get_connector(monitor);
    if (connector == NULL) connector = "";
    snprintf(name, name_len, "%s", connector);
  }

  g_object_unref(monitor);
  return 1;
}

// --- clipboard ------------------------------------------------------------

int wails_cef_clipboard_set_text(const char* text) {
  GdkDisplay* display = gdk_display_get_default();
  if (display == NULL) return 0;
  GdkClipboard* clipboard = gdk_display_get_clipboard(display);
  if (clipboard == NULL) return 0;
  gdk_clipboard_set_text(clipboard, text ? text : "");
  return 1;
}

// Reading the clipboard is asynchronous in GTK4. The main loop is spun until
// the read completes so that the Wails API stays synchronous, as it is on the
// other backends.
typedef struct {
  char* text;
  gboolean done;
} clipboard_read_t;

static void clipboard_read_done(GObject* source, GAsyncResult* result,
                                gpointer user_data) {
  clipboard_read_t* state = (clipboard_read_t*)user_data;
  state->text = gdk_clipboard_read_text_finish(GDK_CLIPBOARD(source), result,
                                               NULL);
  state->done = TRUE;
}

char* wails_cef_clipboard_text(void) {
  GdkDisplay* display = gdk_display_get_default();
  if (display == NULL) return NULL;
  GdkClipboard* clipboard = gdk_display_get_clipboard(display);
  if (clipboard == NULL) return NULL;

  clipboard_read_t state = {NULL, FALSE};
  gdk_clipboard_read_text_async(clipboard, NULL, clipboard_read_done, &state);

  // Bounded, so a clipboard owner that never answers cannot hang the
  // application.
  for (int i = 0; i < 2000 && !state.done; i++) {
    g_main_context_iteration(NULL, FALSE);
    g_usleep(1000);
  }
  if (!state.done) return NULL;

  if (state.text == NULL) return NULL;
  char* copy = strdup(state.text);
  g_free(state.text);
  return copy;
}

// --- appearance -----------------------------------------------------------

int wails_cef_is_dark_mode(void) {
  GtkSettings* settings = gtk_settings_get_default();
  if (settings == NULL) return 0;
  gboolean dark = FALSE;
  g_object_get(settings, "gtk-application-prefer-dark-theme", &dark, NULL);
  return dark ? 1 : 0;
}
