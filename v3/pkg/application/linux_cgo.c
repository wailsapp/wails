//go:build linux && !android && !gtk3 && !purego && !fluidui && !server

#include "linux_cgo.h"

#ifdef GDK_WINDOWING_X11
#include <gdk/x11/gdkx.h>
#include <X11/Xatom.h>
#include <dlfcn.h>

// Function pointer types for Xlib functions loaded at runtime via dlsym.
// This avoids a direct link dependency on libX11 - the symbols are resolved
// from GTK4's already-loaded X11 backend.
typedef int (*WailsXMoveWindowFunc)(Display*, Window, int, int);
typedef int (*WailsXFlushFunc)(Display*);
typedef Bool (*WailsXTranslateCoordinatesFunc)(Display*, Window, Window, int, int, int*, int*, Window*);
typedef Status (*WailsXSendEventFunc)(Display*, Window, Bool, long, XEvent*);
typedef Atom (*WailsXInternAtomFunc)(Display*, const char*, Bool);
typedef Display* (*WailsXOpenDisplayFunc)(const char*);
typedef int (*WailsXCloseDisplayFunc)(Display*);
typedef int (*WailsXGetWindowPropertyFunc)(Display*, Window, Atom, long, long, Bool, Atom, Atom*, int*, unsigned long*, unsigned long*, unsigned char**);
typedef int (*WailsXFreeFunc)(void*);

// WailsXRRMonitorInfo is XRRMonitorInfo, declared here so that building does not need
// the headers of libXrandr.
typedef struct {
    Atom name;
    Bool primary, automatic;
    int noutput, x, y, width, height, mwidth, mheight;
    XID *outputs;
} WailsXRRMonitorInfo;
typedef Status (*WailsXRRQueryVersionFunc)(Display*, int*, int*);
typedef WailsXRRMonitorInfo* (*WailsXRRGetMonitorsFunc)(Display*, Window, Bool, int*);

static WailsXMoveWindowFunc wails_XMoveWindow = NULL;
static WailsXFlushFunc wails_XFlush = NULL;
static WailsXTranslateCoordinatesFunc wails_XTranslateCoordinates = NULL;
static WailsXSendEventFunc wails_XSendEvent = NULL;
static WailsXInternAtomFunc wails_XInternAtom = NULL;
static WailsXOpenDisplayFunc wails_XOpenDisplay = NULL;
static WailsXCloseDisplayFunc wails_XCloseDisplay = NULL;
static WailsXGetWindowPropertyFunc wails_XGetWindowProperty = NULL;
static WailsXFreeFunc wails_XFree = NULL;
static WailsXRRQueryVersionFunc wails_XRRQueryVersion = NULL;
static WailsXRRGetMonitorsFunc wails_XRRGetMonitors = NULL;
static gboolean x11_funcs_resolved = FALSE;

static void resolve_x11_funcs(void) {
    if (x11_funcs_resolved) return;
    x11_funcs_resolved = TRUE;
    wails_XMoveWindow = (WailsXMoveWindowFunc)dlsym(RTLD_DEFAULT, "XMoveWindow");
    wails_XFlush = (WailsXFlushFunc)dlsym(RTLD_DEFAULT, "XFlush");
    wails_XTranslateCoordinates = (WailsXTranslateCoordinatesFunc)dlsym(RTLD_DEFAULT, "XTranslateCoordinates");
    wails_XSendEvent = (WailsXSendEventFunc)dlsym(RTLD_DEFAULT, "XSendEvent");
    wails_XInternAtom = (WailsXInternAtomFunc)dlsym(RTLD_DEFAULT, "XInternAtom");
    wails_XOpenDisplay = (WailsXOpenDisplayFunc)dlsym(RTLD_DEFAULT, "XOpenDisplay");
    wails_XCloseDisplay = (WailsXCloseDisplayFunc)dlsym(RTLD_DEFAULT, "XCloseDisplay");
    wails_XGetWindowProperty = (WailsXGetWindowPropertyFunc)dlsym(RTLD_DEFAULT, "XGetWindowProperty");
    wails_XFree = (WailsXFreeFunc)dlsym(RTLD_DEFAULT, "XFree");
    wails_XRRQueryVersion = (WailsXRRQueryVersionFunc)dlsym(RTLD_DEFAULT, "XRRQueryVersion");
    wails_XRRGetMonitors = (WailsXRRGetMonitorsFunc)dlsym(RTLD_DEFAULT, "XRRGetMonitors");
}

// GTK 4.18 deprecated its X11 calls, and X11 stays supported here for as long as GTK
// has it. They are made only in these helpers, so a build is quiet without a blanket
// flag that would also hide any other deprecation.
G_GNUC_BEGIN_IGNORE_DEPRECATIONS
static Display *x11_display(GdkDisplay *display) { return gdk_x11_display_get_xdisplay(display); }
static Window x11_window(GdkSurface *surface) { return gdk_x11_surface_get_xid(GDK_X11_SURFACE(surface)); }
static void x11_clear_user_time(GdkSurface *surface) { gdk_x11_surface_set_user_time(surface, 0); }
static gboolean x11_work_area(GdkMonitor *monitor, GdkRectangle *area) {
    if (!GDK_IS_X11_MONITOR(monitor)) return FALSE;
    gdk_x11_monitor_get_workarea(monitor, area);
    return TRUE;
}
G_GNUC_END_IGNORE_DEPRECATIONS
#endif

#ifdef WAILS_GTK_DEBUG
#define DEBUG_LOG(fmt, ...) fprintf(stderr, "[GTK4] " fmt "\n", ##__VA_ARGS__)
#else
#define DEBUG_LOG(fmt, ...)
#endif

// ============================================================================
// Global state
// ============================================================================

static GMenu *app_menu_model = NULL;
static GSimpleActionGroup *app_action_group = NULL;

// ============================================================================
// Main thread dispatch
// ============================================================================

static gboolean dispatchCallback(gpointer data) {
    struct CallbackID *args = data;
    unsigned int cid = args->value;
    dispatchOnMainThreadCallback(cid);
    free(args);
    return G_SOURCE_REMOVE;
}

// Native GPU frame clocks can keep GTK's redraw priority continuously ready, so an
// application with native content dispatches at G_PRIORITY_DEFAULT: window commands and
// shutdown must not wait for an idle frame. Others keep g_idle_add's priority.
static gint dispatch_priority = G_PRIORITY_DEFAULT_IDLE;

void dispatchOnMainThreadAtDefaultPriority(void) {
    g_atomic_int_set(&dispatch_priority, G_PRIORITY_DEFAULT);
}

void dispatchOnMainThread(unsigned int id) {
    CallbackID *args = malloc(sizeof(CallbackID));
    args->value = id;
    g_idle_add_full(g_atomic_int_get(&dispatch_priority), (GSourceFunc)dispatchCallback, (gpointer)args, NULL);
}

// ============================================================================
// Signal handling
// ============================================================================

static void fix_signal(int signum) {
    struct sigaction st;

    if (sigaction(signum, NULL, &st) < 0) {
        goto fix_signal_error;
    }
    st.sa_flags |= SA_ONSTACK;
    if (sigaction(signum, &st, NULL) < 0) {
        goto fix_signal_error;
    }
    return;
fix_signal_error:
    fprintf(stderr, "error fixing handler for signal %d, please "
            "report this issue to "
            "https://github.com/wailsapp/wails: %s\n",
            signum, strerror(errno));
}

void install_signal_handlers(void) {
#if defined(SIGCHLD)
    fix_signal(SIGCHLD);
#endif
#if defined(SIGHUP)
    fix_signal(SIGHUP);
#endif
#if defined(SIGINT)
    fix_signal(SIGINT);
#endif
#if defined(SIGQUIT)
    fix_signal(SIGQUIT);
#endif
#if defined(SIGABRT)
    fix_signal(SIGABRT);
#endif
#if defined(SIGFPE)
    fix_signal(SIGFPE);
#endif
#if defined(SIGTERM)
    fix_signal(SIGTERM);
#endif
#if defined(SIGBUS)
    fix_signal(SIGBUS);
#endif
#if defined(SIGSEGV)
    fix_signal(SIGSEGV);
#endif
    // NOTE: Do NOT add SA_ONSTACK to SIGUSR1. WebKit's JavaScriptCore uses
    // SIGUSR1 to suspend/resume threads for conservative GC stack scanning.
    // Once JSC installs its own SIGUSR1 handler it owns the signal (Go no
    // longer handles it), and forcing SA_ONSTACK makes that handler run on
    // Go's alternate signal stack, breaking GC thread synchronisation and
    // freezing WebKit during idle collection. See issue #5527.
#if defined(SIGXCPU)
    fix_signal(SIGXCPU);
#endif
#if defined(SIGXFSZ)
    fix_signal(SIGXFSZ);
#endif
}

// WebKit's JSC lazily installs signal handlers without SA_ONSTACK when
// JavaScript first executes. This timer re-applies the fix every 50ms
// for the first 5 seconds, covering the JSC initialization window.
static gboolean install_signal_handlers_timeout(gpointer data) {
    install_signal_handlers();
    int *remaining = (int *)data;
    (*remaining)--;
    if (*remaining <= 0) {
        return G_SOURCE_REMOVE;
    }
    return G_SOURCE_CONTINUE;
}

void schedule_signal_handler_fix(void) {
    int *remaining = (int *)g_malloc(sizeof(int));
    *remaining = 100;
    g_timeout_add_full(G_PRIORITY_DEFAULT, 50, install_signal_handlers_timeout, remaining, g_free);
}

// ============================================================================
// Object data helpers
// ============================================================================

void save_window_id(void *object, uint value) {
    g_object_set_data((GObject *)object, "windowid", GUINT_TO_POINTER((guint)value));
}

guint get_window_id(void *object) {
    return GPOINTER_TO_UINT(g_object_get_data((GObject *)object, "windowid"));
}

void save_webview_to_content_manager(void *contentManager, void *webview) {
    g_object_set_data(G_OBJECT((WebKitUserContentManager *)contentManager), "webview", webview);
}

WebKitWebView* get_webview_from_content_manager(void *contentManager) {
    return WEBKIT_WEB_VIEW(g_object_get_data(G_OBJECT(contentManager), "webview"));
}

// ============================================================================
// Signal connection (wrapper for macro)
// ============================================================================

void signal_connect(void *widget, char *event, void *cb, uintptr_t data) {
    g_signal_connect(widget, event, cb, (gpointer)data);
}

int is_user_media_permission_request(WebKitPermissionRequest *request) {
    return WEBKIT_IS_USER_MEDIA_PERMISSION_REQUEST(request) ? 1 : 0;
}

int is_user_media_for_audio(WebKitPermissionRequest *request) {
    return webkit_user_media_permission_is_for_audio_device(WEBKIT_USER_MEDIA_PERMISSION_REQUEST(request)) ? 1 : 0;
}

int is_user_media_for_video(WebKitPermissionRequest *request) {
    return webkit_user_media_permission_is_for_video_device(WEBKIT_USER_MEDIA_PERMISSION_REQUEST(request)) ? 1 : 0;
}

// ============================================================================
// WebView helpers
// ============================================================================

WebKitWebView* webkit_web_view(GtkWidget *webview) {
    return WEBKIT_WEB_VIEW(webview);
}

// WebKitGTK 6.0: webkit_web_view_new_with_user_content_manager() was removed
// Use g_object_new() with the "user-content-manager" property instead
GtkWidget* create_webview_with_user_content_manager(WebKitUserContentManager *manager) {
    return GTK_WIDGET(g_object_new(WEBKIT_TYPE_WEB_VIEW,
                                   "user-content-manager", manager,
                                   NULL));
}

// ============================================================================
// Menu system (GMenu/GAction for GTK4)
// ============================================================================

static void on_action_activated(GSimpleAction *action, GVariant *parameter, gpointer user_data) {
    MenuItemData *data = (MenuItemData *)user_data;
    if (data != NULL) {
        menuActionActivated(data->id);
    }
}

void init_app_action_group(void) {
    if (app_action_group == NULL) {
        app_action_group = g_simple_action_group_new();
    }
}

void set_app_menu_model(GMenu *menu) {
    app_menu_model = menu;
}

GMenuItem* create_menu_item(const char *label, const char *action_name, guint item_id) {
    init_app_action_group();

    char full_action_name[256];
    snprintf(full_action_name, sizeof(full_action_name), "app.%s", action_name);

    GMenuItem *item = g_menu_item_new(label, full_action_name);

    GSimpleAction *action = g_simple_action_new(action_name, NULL);
    MenuItemData *data = g_new0(MenuItemData, 1);
    data->id = item_id;
    data->action = action;
    g_signal_connect(action, "activate", G_CALLBACK(on_action_activated), data);
    g_action_map_add_action(G_ACTION_MAP(app_action_group), G_ACTION(action));

    return item;
}

GMenuItem* create_check_menu_item(const char *label, const char *action_name, guint item_id, gboolean initial_state) {
    init_app_action_group();

    char full_action_name[256];
    snprintf(full_action_name, sizeof(full_action_name), "app.%s", action_name);

    GMenuItem *item = g_menu_item_new(label, full_action_name);

    GSimpleAction *action = g_simple_action_new_stateful(action_name, NULL, g_variant_new_boolean(initial_state));
    MenuItemData *data = g_new0(MenuItemData, 1);
    data->id = item_id;
    data->action = action;
    g_signal_connect(action, "activate", G_CALLBACK(on_action_activated), data);
    g_action_map_add_action(G_ACTION_MAP(app_action_group), G_ACTION(action));

    return item;
}

static void on_radio_action_activated(GSimpleAction *action, GVariant *parameter, gpointer user_data) {
    const gchar *target = g_variant_get_string(parameter, NULL);
    g_simple_action_set_state(action, g_variant_new_string(target));
    guint item_id = (guint)atoi(target);
    menuActionActivated(item_id);
}

GMenuItem* create_radio_menu_item(const char *label, const char *action_name, const char *target, const char *initial_value, guint item_id) {
    init_app_action_group();

    char full_action_name[256];
    snprintf(full_action_name, sizeof(full_action_name), "app.%s", action_name);

    GMenuItem *item = g_menu_item_new(label, NULL);
    g_menu_item_set_action_and_target(item, full_action_name, "s", target);

    GAction *existing = g_action_map_lookup_action(G_ACTION_MAP(app_action_group), action_name);
    if (existing == NULL) {
        GSimpleAction *action = g_simple_action_new_stateful(
            action_name,
            G_VARIANT_TYPE_STRING,
            g_variant_new_string(initial_value)
        );
        MenuItemData *data = g_new0(MenuItemData, 1);
        data->id = item_id;
        data->action = action;
        g_signal_connect(action, "activate", G_CALLBACK(on_radio_action_activated), data);
        g_action_map_add_action(G_ACTION_MAP(app_action_group), G_ACTION(action));
    }

    return item;
}

GtkWidget* create_menu_bar_from_model(GMenu *menu_model) {
    return gtk_popover_menu_bar_new_from_model(G_MENU_MODEL(menu_model));
}

GtkWidget* create_header_bar_with_menu(GMenu *menu_model) {
    GtkWidget *header_bar = gtk_header_bar_new();
    
    GtkWidget *menu_button = gtk_menu_button_new();
    gtk_menu_button_set_icon_name(GTK_MENU_BUTTON(menu_button), "open-menu-symbolic");
    gtk_menu_button_set_menu_model(GTK_MENU_BUTTON(menu_button), G_MENU_MODEL(menu_model));
    gtk_widget_set_tooltip_text(menu_button, "Main Menu");
    gtk_accessible_update_property(GTK_ACCESSIBLE(menu_button),
        GTK_ACCESSIBLE_PROPERTY_LABEL, "Main Menu", -1);
    
    gtk_header_bar_pack_end(GTK_HEADER_BAR(header_bar), menu_button);
    
    return header_bar;
}

void attach_action_group_to_widget(GtkWidget *widget) {
    init_app_action_group();
    gtk_widget_insert_action_group(widget, "app", G_ACTION_GROUP(app_action_group));
}

void set_action_accelerator(GtkApplication *app, const char *action_name, const char *accel) {
    if (app == NULL || accel == NULL || strlen(accel) == 0) return;

    char full_action_name[256];
    snprintf(full_action_name, sizeof(full_action_name), "app.%s", action_name);

    const char *accels[] = { accel, NULL };
    gtk_application_set_accels_for_action(app, full_action_name, accels);
}

char* build_accelerator_string(guint key, GdkModifierType mods) {
    return gtk_accelerator_name(key, mods);
}

void set_action_enabled(const char *action_name, gboolean enabled) {
    if (app_action_group == NULL) return;
    GAction *action = g_action_map_lookup_action(G_ACTION_MAP(app_action_group), action_name);
    if (action != NULL && G_IS_SIMPLE_ACTION(action)) {
        g_simple_action_set_enabled(G_SIMPLE_ACTION(action), enabled);
    }
}

void set_action_state(const char *action_name, gboolean state) {
    if (app_action_group == NULL) return;
    GAction *action = g_action_map_lookup_action(G_ACTION_MAP(app_action_group), action_name);
    if (action != NULL && G_IS_SIMPLE_ACTION(action)) {
        g_simple_action_set_state(G_SIMPLE_ACTION(action), g_variant_new_boolean(state));
    }
}

gboolean get_action_state(const char *action_name) {
    if (app_action_group == NULL) return FALSE;
    GAction *action = g_action_map_lookup_action(G_ACTION_MAP(app_action_group), action_name);
    if (action != NULL) {
        GVariant *state = g_action_get_state(action);
        if (state != NULL) {
            gboolean result = g_variant_get_boolean(state);
            g_variant_unref(state);
            return result;
        }
    }
    return FALSE;
}

// Radio group actions carry a string state: the selected item's target.
// get_action_state_string returns a g_strdup copy the caller frees with g_free,
// or NULL when the action is missing.
char* get_action_state_string(const char *action_name) {
    if (app_action_group == NULL) return NULL;
    GAction *action = g_action_map_lookup_action(G_ACTION_MAP(app_action_group), action_name);
    if (action == NULL) return NULL;
    GVariant *state = g_action_get_state(action);
    if (state == NULL) return NULL;
    char *result = g_strdup(g_variant_get_string(state, NULL));
    g_variant_unref(state);
    return result;
}

void set_action_state_string(const char *action_name, const char *value) {
    if (app_action_group == NULL) return;
    GAction *action = g_action_map_lookup_action(G_ACTION_MAP(app_action_group), action_name);
    if (action != NULL && G_IS_SIMPLE_ACTION(action)) {
        g_simple_action_set_state(G_SIMPLE_ACTION(action), g_variant_new_string(value));
    }
}

void menu_remove_item(GMenu *menu, gint position) {
    g_menu_remove(menu, position);
}

void menu_insert_item(GMenu *menu, gint position, GMenuItem *item) {
    g_menu_insert_item(menu, position, item);
}

static void on_context_menu_closed(GtkPopover *popover, gpointer user_data) {
    // Unparent on the next main loop iteration so the popover finishes
    // its close animation/cleanup before being removed from the widget tree.
    g_idle_add_once((GSourceOnceFunc)gtk_widget_unparent, GTK_WIDGET(popover));
}

void show_context_menu(GtkWidget *parent, GMenu *menu_model, int x, int y) {
    init_app_action_group();

    GtkWidget *popover = gtk_popover_menu_new_from_model(G_MENU_MODEL(menu_model));
    gtk_widget_set_parent(popover, parent);
    gtk_popover_set_has_arrow(GTK_POPOVER(popover), FALSE);
    gtk_popover_set_position(GTK_POPOVER(popover), GTK_POS_BOTTOM);

    // Ensure the menu actions resolve even if the parent's hierarchy does not
    // already expose the "app" action group.
    gtk_widget_insert_action_group(popover, "app", G_ACTION_GROUP(app_action_group));

    GdkRectangle rect = { .x = x, .y = y, .width = 1, .height = 1 };
    gtk_popover_set_pointing_to(GTK_POPOVER(popover), &rect);

    g_signal_connect(popover, "closed", G_CALLBACK(on_context_menu_closed), NULL);

    gtk_popover_popup(GTK_POPOVER(popover));
}

// ============================================================================
// Window event controllers (GTK4 style)
// ============================================================================

static void connect_window_surface_signals(GtkWidget *widget, gpointer data) {
    GdkSurface *surface = gtk_native_get_surface(GTK_NATIVE(widget));
    if (surface == NULL || !GDK_IS_TOPLEVEL(surface)) {
        return;
    }

    g_signal_connect(surface, "notify::width", G_CALLBACK(handleSurfaceSizeChanged), data);
    g_signal_connect(surface, "notify::height", G_CALLBACK(handleSurfaceSizeChanged), data);
    g_signal_connect(surface, "notify::state", G_CALLBACK(handleSurfaceStateChanged), data);

    handleSurfaceSizeChanged(G_OBJECT(surface), NULL, (uintptr_t)data);
    handleSurfaceStateChanged(G_OBJECT(surface), NULL, (uintptr_t)data);
}

static void handle_window_realize(GtkWidget *widget, gpointer data) {
    connect_window_surface_signals(widget, data);
}

void setupWindowEventControllers(GtkWindow *window, GtkWidget *webview, uintptr_t winID) {
    // Close request (replaces delete-event)
    g_signal_connect(window, "close-request", G_CALLBACK(handleCloseRequest), (gpointer)winID);

    // GdkSurface exposes actual configured size and all toplevel state changes.
    // The surface is normally created when the GtkWindow is realised.
    if (gtk_widget_get_realized(GTK_WIDGET(window))) {
        connect_window_surface_signals(GTK_WIDGET(window), (gpointer)winID);
    } else {
        g_signal_connect(window, "realize", G_CALLBACK(handle_window_realize), (gpointer)winID);
    }

    // Focus controller for window
    GtkEventController *focus_controller = gtk_event_controller_focus_new();
    gtk_widget_add_controller(GTK_WIDGET(window), focus_controller);
    g_signal_connect(focus_controller, "enter", G_CALLBACK(handleFocusEnter), (gpointer)winID);
    g_signal_connect(focus_controller, "leave", G_CALLBACK(handleFocusLeave), (gpointer)winID);

    if (webview == NULL) return;

    // Click gesture for webview (button press/release)
    GtkGesture *click_gesture = gtk_gesture_click_new();
    gtk_gesture_single_set_button(GTK_GESTURE_SINGLE(click_gesture), 0); // Listen to all buttons
    gtk_widget_add_controller(webview, GTK_EVENT_CONTROLLER(click_gesture));
    g_signal_connect(click_gesture, "pressed", G_CALLBACK(handleButtonPressed), (gpointer)winID);
    g_signal_connect(click_gesture, "released", G_CALLBACK(handleButtonReleased), (gpointer)winID);

    // Key controller for webview
    GtkEventController *key_controller = gtk_event_controller_key_new();
    gtk_widget_add_controller(webview, key_controller);
    g_signal_connect(key_controller, "key-pressed", G_CALLBACK(handleKeyPressed), (gpointer)winID);
}

// ============================================================================
// Window drag/resize (GdkToplevel for GTK4)
// ============================================================================

void beginWindowDrag(GtkWindow *window, int button, double x, double y, guint32 timestamp) {
    GtkNative *native = gtk_widget_get_native(GTK_WIDGET(window));
    if (native == NULL) return;

    GdkSurface *surface = gtk_native_get_surface(native);
    if (surface == NULL || !GDK_IS_TOPLEVEL(surface)) return;

    GdkToplevel *toplevel = GDK_TOPLEVEL(surface);
    GdkDevice *device = NULL;
    GdkDisplay *display = gdk_surface_get_display(surface);
    GdkSeat *seat = gdk_display_get_default_seat(display);
    if (seat) {
        device = gdk_seat_get_pointer(seat);
    }

    gdk_toplevel_begin_move(toplevel, device, button, x, y, timestamp);
}

void beginWindowResize(GtkWindow *window, GdkSurfaceEdge edge, int button, double x, double y, guint32 timestamp) {
    GtkNative *native = gtk_widget_get_native(GTK_WIDGET(window));
    if (native == NULL) return;

    GdkSurface *surface = gtk_native_get_surface(native);
    if (surface == NULL || !GDK_IS_TOPLEVEL(surface)) return;

    GdkToplevel *toplevel = GDK_TOPLEVEL(surface);
    GdkDevice *device = NULL;
    GdkDisplay *display = gdk_surface_get_display(surface);
    GdkSeat *seat = gdk_display_get_default_seat(display);
    if (seat) {
        device = gdk_seat_get_pointer(seat);
    }

    gdk_toplevel_begin_resize(toplevel, edge, device, button, x, y, timestamp);
}

// ============================================================================
// Drag and drop (GtkDropTarget for GTK4)
// ============================================================================

static gboolean on_drop_accept(GtkDropTarget *target, GdkDrop *drop, gpointer data) {
    GdkContentFormats *formats = gdk_drop_get_formats(drop);
    return gdk_content_formats_contain_gtype(formats, GDK_TYPE_FILE_LIST);
}

static GdkDragAction on_drop_enter(GtkDropTarget *target, gdouble x, gdouble y, gpointer data) {
    onDropEnter((uintptr_t)data);
    return GDK_ACTION_COPY;
}

static void on_drop_leave(GtkDropTarget *target, gpointer data) {
    onDropLeave((uintptr_t)data);
}

static GdkDragAction on_drop_motion(GtkDropTarget *target, gdouble x, gdouble y, gpointer data) {
    onDropMotion((gint)x, (gint)y, (uintptr_t)data);
    return GDK_ACTION_COPY;
}

static gboolean on_drop(GtkDropTarget *target, const GValue *value, gdouble x, gdouble y, gpointer data) {
    if (!G_VALUE_HOLDS(value, GDK_TYPE_FILE_LIST)) {
        return FALSE;
    }

    GSList *file_list = g_value_get_boxed(value);
    if (file_list == NULL) {
        return FALSE;
    }

    guint count = g_slist_length(file_list);
    if (count == 0) {
        return FALSE;
    }

    char **paths = g_new0(char*, count + 1);
    guint i = 0;
    for (GSList *l = file_list; l != NULL; l = l->next) {
        GFile *file = G_FILE(l->data);
        // Non-local GFiles have no path; storing NULL would end the
        // NULL-terminated list early on the Go side and drop later files.
        char *path = g_file_get_path(file);
        if (path != NULL) {
            paths[i++] = path;
        }
    }
    paths[i] = NULL;

    onDropFiles(paths, (gint)x, (gint)y, (uintptr_t)data);

    for (i = 0; paths[i] != NULL; i++) {
        g_free(paths[i]);
    }
    g_free(paths);

    return TRUE;
}

static void on_motion_enter(GtkDropControllerMotion *ctrl, gdouble x, gdouble y, gpointer data) {
    onDropEnter((uintptr_t)data);
}

static void on_motion_leave(GtkDropControllerMotion *ctrl, gpointer data) {
    onDropLeave((uintptr_t)data);
}

static void on_motion_motion(GtkDropControllerMotion *ctrl, gdouble x, gdouble y, gpointer data) {
    onDropMotion((gint)x, (gint)y, (uintptr_t)data);
}

void enableDND(GtkWidget *widget, uintptr_t winID) {
    GtkEventController *motion_ctrl = gtk_drop_controller_motion_new();
    gtk_event_controller_set_propagation_phase(motion_ctrl, GTK_PHASE_CAPTURE);
    g_signal_connect(motion_ctrl, "enter", G_CALLBACK(on_motion_enter), (gpointer)winID);
    g_signal_connect(motion_ctrl, "leave", G_CALLBACK(on_motion_leave), (gpointer)winID);
    g_signal_connect(motion_ctrl, "motion", G_CALLBACK(on_motion_motion), (gpointer)winID);
    gtk_widget_add_controller(widget, motion_ctrl);
    
    GtkDropTarget *target = gtk_drop_target_new(GDK_TYPE_FILE_LIST, GDK_ACTION_COPY);
    gtk_event_controller_set_propagation_phase(GTK_EVENT_CONTROLLER(target), GTK_PHASE_CAPTURE);
    g_signal_connect(target, "accept", G_CALLBACK(on_drop_accept), (gpointer)winID);
    g_signal_connect(target, "enter", G_CALLBACK(on_drop_enter), (gpointer)winID);
    g_signal_connect(target, "leave", G_CALLBACK(on_drop_leave), (gpointer)winID);
    g_signal_connect(target, "motion", G_CALLBACK(on_drop_motion), (gpointer)winID);
    g_signal_connect(target, "drop", G_CALLBACK(on_drop), (gpointer)winID);
    gtk_widget_add_controller(widget, GTK_EVENT_CONTROLLER(target));
}

void disableDND(GtkWidget *widget, uintptr_t winID) {
}

// ============================================================================
// File dialogs (GtkFileDialog for GTK4)
// ============================================================================

GtkFileDialog* create_file_dialog(const char *title) {
    GtkFileDialog *dialog = gtk_file_dialog_new();
    gtk_file_dialog_set_title(dialog, title);
    return dialog;
}

void add_file_filter(GtkFileDialog *dialog, GListStore *filters, const char *name, const char *pattern) {
    GtkFileFilter *filter = gtk_file_filter_new();
    gtk_file_filter_set_name(filter, name);

    gchar **patterns = g_strsplit(pattern, ";", -1);
    for (int i = 0; patterns[i] != NULL; i++) {
        gchar *p = g_strstrip(patterns[i]);
        if (strlen(p) > 0) {
            gtk_file_filter_add_pattern(filter, p);
        }
    }
    g_strfreev(patterns);

    g_list_store_append(filters, filter);
    g_object_unref(filter);
}

void set_file_dialog_filters(GtkFileDialog *dialog, GListStore *filters) {
    gtk_file_dialog_set_filters(dialog, G_LIST_MODEL(filters));
}

// File dialog callbacks

static void on_file_dialog_open_finish(GObject *source, GAsyncResult *result, gpointer user_data) {
    FileDialogData *data = (FileDialogData *)user_data;
    GtkFileDialog *dialog = GTK_FILE_DIALOG(source);
    GError *error = NULL;

    GFile *file = gtk_file_dialog_open_finish(dialog, result, &error);

    if (error != NULL) {
        DEBUG_LOG("open_finish error: %s", error->message);
        fileDialogCallback(data->request_id, NULL, 0, TRUE);
        g_error_free(error);
    } else if (file != NULL) {
        char *path = g_file_get_path(file);
        char *files[1] = { path };
        fileDialogCallback(data->request_id, files, 1, FALSE);
        g_free(path);
        g_object_unref(file);
    } else {
        // Cancelled - no error but no file
        fileDialogCallback(data->request_id, NULL, 0, TRUE);
    }

    g_free(data);
}

static void on_file_dialog_open_multiple_finish(GObject *source, GAsyncResult *result, gpointer user_data) {
    FileDialogData *data = (FileDialogData *)user_data;
    GtkFileDialog *dialog = GTK_FILE_DIALOG(source);
    GError *error = NULL;

    GListModel *files = gtk_file_dialog_open_multiple_finish(dialog, result, &error);

    if (error != NULL) {
        DEBUG_LOG("open_multiple_finish error: %s", error->message);
        fileDialogCallback(data->request_id, NULL, 0, TRUE);
        g_error_free(error);
    } else if (files != NULL) {
        guint n = g_list_model_get_n_items(files);
        char **paths = g_new0(char*, n + 1);

        for (guint i = 0; i < n; i++) {
            GFile *file = G_FILE(g_list_model_get_item(files, i));
            paths[i] = g_file_get_path(file);
            g_object_unref(file);
        }

        fileDialogCallback(data->request_id, paths, (int)n, FALSE);

        for (guint i = 0; i < n; i++) {
            g_free(paths[i]);
        }
        g_free(paths);
        g_object_unref(files);
    } else {
        fileDialogCallback(data->request_id, NULL, 0, TRUE);
    }

    g_free(data);
}

static void on_file_dialog_select_folder_finish(GObject *source, GAsyncResult *result, gpointer user_data) {
    FileDialogData *data = (FileDialogData *)user_data;
    GtkFileDialog *dialog = GTK_FILE_DIALOG(source);
    GError *error = NULL;

    GFile *file = gtk_file_dialog_select_folder_finish(dialog, result, &error);

    if (error != NULL) {
        DEBUG_LOG("select_folder_finish error: %s", error->message);
        fileDialogCallback(data->request_id, NULL, 0, TRUE);
        g_error_free(error);
    } else if (file != NULL) {
        char *path = g_file_get_path(file);
        char *files[1] = { path };
        fileDialogCallback(data->request_id, files, 1, FALSE);
        g_free(path);
        g_object_unref(file);
    } else {
        fileDialogCallback(data->request_id, NULL, 0, TRUE);
    }

    g_free(data);
}

static void on_file_dialog_select_multiple_folders_finish(GObject *source, GAsyncResult *result, gpointer user_data) {
    FileDialogData *data = (FileDialogData *)user_data;
    GtkFileDialog *dialog = GTK_FILE_DIALOG(source);
    GError *error = NULL;

    GListModel *files = gtk_file_dialog_select_multiple_folders_finish(dialog, result, &error);

    if (error != NULL) {
        DEBUG_LOG("select_multiple_folders_finish error: %s", error->message);
        fileDialogCallback(data->request_id, NULL, 0, TRUE);
        g_error_free(error);
    } else if (files != NULL) {
        guint n = g_list_model_get_n_items(files);
        char **paths = g_new0(char*, n + 1);

        for (guint i = 0; i < n; i++) {
            GFile *file = G_FILE(g_list_model_get_item(files, i));
            paths[i] = g_file_get_path(file);
            g_object_unref(file);
        }

        fileDialogCallback(data->request_id, paths, (int)n, FALSE);

        for (guint i = 0; i < n; i++) {
            g_free(paths[i]);
        }
        g_free(paths);
        g_object_unref(files);
    } else {
        fileDialogCallback(data->request_id, NULL, 0, TRUE);
    }

    g_free(data);
}

static void on_file_dialog_save_finish(GObject *source, GAsyncResult *result, gpointer user_data) {
    FileDialogData *data = (FileDialogData *)user_data;
    GtkFileDialog *dialog = GTK_FILE_DIALOG(source);
    GError *error = NULL;

    GFile *file = gtk_file_dialog_save_finish(dialog, result, &error);

    if (error != NULL) {
        DEBUG_LOG("save_finish error: %s", error->message);
        fileDialogCallback(data->request_id, NULL, 0, TRUE);
        g_error_free(error);
    } else if (file != NULL) {
        char *path = g_file_get_path(file);
        char *files[1] = { path };
        fileDialogCallback(data->request_id, files, 1, FALSE);
        g_free(path);
        g_object_unref(file);
    } else {
        fileDialogCallback(data->request_id, NULL, 0, TRUE);
    }

    g_free(data);
}

void show_open_file_dialog(GtkWindow *parent, GtkFileDialog *dialog, guint request_id, gboolean allow_multiple, gboolean is_folder) {
    FileDialogData *data = g_new0(FileDialogData, 1);
    data->request_id = request_id;
    data->allow_multiple = allow_multiple;
    data->is_folder = is_folder;

    if (is_folder && allow_multiple) {
        gtk_file_dialog_select_multiple_folders(dialog, parent, NULL, on_file_dialog_select_multiple_folders_finish, data);
    } else if (is_folder) {
        gtk_file_dialog_select_folder(dialog, parent, NULL, on_file_dialog_select_folder_finish, data);
    } else if (allow_multiple) {
        gtk_file_dialog_open_multiple(dialog, parent, NULL, on_file_dialog_open_multiple_finish, data);
    } else {
        gtk_file_dialog_open(dialog, parent, NULL, on_file_dialog_open_finish, data);
    }
}

void show_save_file_dialog(GtkWindow *parent, GtkFileDialog *dialog, guint request_id) {
    FileDialogData *data = g_new0(FileDialogData, 1);
    data->request_id = request_id;
    data->is_save = TRUE;

    gtk_file_dialog_save(dialog, parent, NULL, on_file_dialog_save_finish, data);
}

// ============================================================================
// Custom Message Dialogs (GtkWindow-based for proper styling)
// ============================================================================

typedef struct {
    GtkWindow *dialog;
    guint request_id;
    int button_count;
    int cancel_button;
    GtkWidget **buttons;
} MessageDialogData;

static void message_dialog_cleanup(MessageDialogData *data) {
    if (data->buttons != NULL) {
        g_free(data->buttons);
    }
    g_free(data);
}

static void on_message_dialog_button_clicked(GtkButton *button, gpointer user_data) {
    MessageDialogData *data = (MessageDialogData *)user_data;
    int index = GPOINTER_TO_INT(g_object_get_data(G_OBJECT(button), "button-index"));
    
    alertDialogCallback(data->request_id, index);
    gtk_window_destroy(data->dialog);
    message_dialog_cleanup(data);
}

static gboolean on_message_dialog_close(GtkWindow *window, gpointer user_data) {
    MessageDialogData *data = (MessageDialogData *)user_data;
    int result = (data->cancel_button >= 0) ? data->cancel_button : -1;
    alertDialogCallback(data->request_id, result);
    message_dialog_cleanup(data);
    // FALSE lets GTK's default close-request handler destroy the window.
    // Returning TRUE means "handled, don't close": the dialog would stay on
    // screen forever with its buttons wired to the freed MessageDialogData.
    return FALSE;
}

static gboolean on_message_dialog_key_pressed(GtkEventControllerKey *controller,
                                               guint keyval, guint keycode,
                                               GdkModifierType state, gpointer user_data) {
    MessageDialogData *data = (MessageDialogData *)user_data;
    
    if (keyval == GDK_KEY_Escape && data->cancel_button >= 0 && data->cancel_button < data->button_count) {
        gtk_widget_activate(data->buttons[data->cancel_button]);
        return TRUE;
    }
    return FALSE;
}

void show_message_dialog(GtkWindow *parent, const char *heading, const char *body,
                         const char *icon_name, const unsigned char *icon_data, int icon_data_len,
                         const char **buttons, int button_count,
                         int default_button, int cancel_button, int destructive_button,
                         guint request_id) {
    
    GtkWidget *dialog = gtk_window_new();
    gtk_window_set_modal(GTK_WINDOW(dialog), TRUE);
    gtk_window_set_resizable(GTK_WINDOW(dialog), FALSE);
    gtk_window_set_decorated(GTK_WINDOW(dialog), TRUE);
    gtk_widget_add_css_class(dialog, "message");
    gtk_widget_set_size_request(dialog, 300, -1);
    
    if (parent != NULL) {
        gtk_window_set_transient_for(GTK_WINDOW(dialog), parent);
    }
    
    MessageDialogData *data = g_new0(MessageDialogData, 1);
    data->dialog = GTK_WINDOW(dialog);
    data->request_id = request_id;
    data->button_count = button_count;
    data->cancel_button = cancel_button;
    data->buttons = (button_count > 0) ? g_new0(GtkWidget*, button_count) : NULL;
    
    GtkWidget *content = gtk_box_new(GTK_ORIENTATION_VERTICAL, 12);
    gtk_widget_set_margin_start(content, 24);
    gtk_widget_set_margin_end(content, 24);
    gtk_widget_set_margin_top(content, 24);
    gtk_widget_set_margin_bottom(content, 24);
    
    const int symbolic_icon_size = 32;
    GtkWidget *icon_widget = NULL;
    if (icon_data != NULL && icon_data_len > 0) {
        GBytes *bytes = g_bytes_new(icon_data, icon_data_len);
        GdkTexture *texture = gdk_texture_new_from_bytes(bytes, NULL);
        g_bytes_unref(bytes);
        if (texture != NULL) {
            int tex_size = gdk_texture_get_width(texture);
            GtkWidget *image = gtk_image_new_from_paintable(GDK_PAINTABLE(texture));
            gtk_image_set_pixel_size(GTK_IMAGE(image), tex_size);
            icon_widget = image;
            g_object_unref(texture);
        }
    } else if (icon_name != NULL && strlen(icon_name) > 0) {
        icon_widget = gtk_image_new_from_icon_name(icon_name);
        gtk_image_set_pixel_size(GTK_IMAGE(icon_widget), symbolic_icon_size);
    }
    
    if (icon_widget != NULL) {
        gtk_widget_set_halign(icon_widget, GTK_ALIGN_CENTER);
        gtk_widget_set_margin_bottom(icon_widget, 12);
        gtk_box_append(GTK_BOX(content), icon_widget);
    }
    
    if (heading != NULL && strlen(heading) > 0) {
        GtkWidget *heading_label = gtk_label_new(heading);
        gtk_widget_add_css_class(heading_label, "title-2");
        gtk_widget_set_halign(heading_label, GTK_ALIGN_CENTER);
        gtk_label_set_wrap(GTK_LABEL(heading_label), TRUE);
        gtk_label_set_max_width_chars(GTK_LABEL(heading_label), 50);
        gtk_box_append(GTK_BOX(content), heading_label);
    }
    
    if (body != NULL && strlen(body) > 0) {
        GtkWidget *body_label = gtk_label_new(body);
        gtk_widget_set_halign(body_label, GTK_ALIGN_CENTER);
        gtk_label_set_wrap(GTK_LABEL(body_label), TRUE);
        gtk_label_set_max_width_chars(GTK_LABEL(body_label), 50);
        gtk_widget_add_css_class(body_label, "dim-label");
        gtk_box_append(GTK_BOX(content), body_label);
    }
    
    if (button_count > 0) {
        GtkWidget *button_box = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 8);
        gtk_widget_set_halign(button_box, GTK_ALIGN_CENTER);
        gtk_widget_set_margin_top(button_box, 12);
        
        for (int i = 0; i < button_count; i++) {
            GtkWidget *btn = gtk_button_new_with_label(buttons[i]);
            g_object_set_data(G_OBJECT(btn), "button-index", GINT_TO_POINTER(i));
            g_signal_connect(btn, "clicked", G_CALLBACK(on_message_dialog_button_clicked), data);
            data->buttons[i] = btn;
            
            if (i == default_button) {
                gtk_widget_add_css_class(btn, "suggested-action");
                gtk_widget_add_css_class(btn, "default");
            }
            if (i == destructive_button) {
                gtk_widget_add_css_class(btn, "destructive-action");
            }
            
            gtk_box_append(GTK_BOX(button_box), btn);
        }
        
        gtk_box_append(GTK_BOX(content), button_box);
    }
    
    gtk_window_set_child(GTK_WINDOW(dialog), content);
    
    GtkEventController *key_controller = gtk_event_controller_key_new();
    g_signal_connect(key_controller, "key-pressed", G_CALLBACK(on_message_dialog_key_pressed), data);
    gtk_widget_add_controller(dialog, key_controller);
    
    g_signal_connect(dialog, "close-request", G_CALLBACK(on_message_dialog_close), data);
    
    gtk_window_present(GTK_WINDOW(dialog));
    
    if (default_button >= 0 && default_button < button_count) {
        gtk_window_set_default_widget(GTK_WINDOW(dialog), data->buttons[default_button]);
        gtk_widget_grab_focus(data->buttons[default_button]);
    }
}

// ============================================================================
// Clipboard (async API for GTK4)
// ============================================================================

// Per-call state: the nested g_main_context_iteration loop below can dispatch
// arbitrary main-loop sources, including another clipboard_get_text_sync call.
// With static globals the two calls would clobber each other's result/done
// flags; with stack-allocated state each call completes independently.
typedef struct {
    char *result;
    gboolean done;
} ClipboardSyncData;

static void on_clipboard_sync_finish(GObject *source, GAsyncResult *result, gpointer user_data) {
    ClipboardSyncData *data = (ClipboardSyncData *)user_data;
    GdkClipboard *clipboard = GDK_CLIPBOARD(source);
    GError *error = NULL;

    data->result = gdk_clipboard_read_text_finish(clipboard, result, &error);

    if (error != NULL) {
        DEBUG_LOG("clipboard read error: %s", error->message);
        g_error_free(error);
        data->result = NULL;
    }
    data->done = TRUE;
}

char* clipboard_get_text_sync(void) {
    GdkDisplay *display = gdk_display_get_default();
    GdkClipboard *clipboard = gdk_display_get_clipboard(display);

    ClipboardSyncData data = { NULL, FALSE };

    gdk_clipboard_read_text_async(clipboard, NULL, on_clipboard_sync_finish, &data);

    GMainContext *ctx = g_main_context_default();
    while (!data.done) {
        g_main_context_iteration(ctx, TRUE);
    }

    return data.result;
}

void clipboard_free_text(char *text) {
    if (text != NULL) {
        g_free(text);
    }
}

// ============================================================================
// Window position (X11 only)
// ============================================================================

#ifdef GDK_WINDOWING_X11
// root_cardinals reads a CARDINAL list from the X11 root window. The caller frees
// what it returns with XFree; NULL means the property is missing or malformed.
static long *root_cardinals(Display *display, const char *name, unsigned long *count) {
    Atom property = wails_XInternAtom(display, name, True);
    if (property == None) return NULL;

    Atom type = None;
    int format = 0;
    unsigned long after = 0;
    unsigned char *data = NULL;
    if (wails_XGetWindowProperty(display, DefaultRootWindow(display), property,
                                 0, 4096, False, XA_CARDINAL,
                                 &type, &format, count, &after, &data) != Success || data == NULL) {
        return NULL;
    }
    if (type != XA_CARDINAL || format != 32 || *count == 0) {
        wails_XFree(data);
        return NULL;
    }
    return (long *)data;
}

// monitors_right is the right edge of the rightmost monitor, in X11 pixels. The root
// window is no substitute: Xwayland may make it larger than the monitors.
static int monitors_right(Display *display) {
    int major = 0, minor = 0, count = 0, right = 0;
    WailsXRRMonitorInfo *monitors = NULL;
    // A server older than RandR 1.5 answers the request with an error, and Xlib exits
    // the process on one.
    if (wails_XRRQueryVersion != NULL && wails_XRRGetMonitors != NULL &&
        wails_XRRQueryVersion(display, &major, &minor) && (major > 1 || (major == 1 && minor >= 5))) {
        monitors = wails_XRRGetMonitors(display, DefaultRootWindow(display), True, &count);
    }
    if (monitors == NULL) return DisplayWidth(display, DefaultScreen(display));
    for (int i = 0; i < count; i++) {
        right = MAX(right, monitors[i].x + monitors[i].width);
    }
    wails_XFree(monitors);
    return right;
}
#endif

// screen_work_area reports the desktop area left free by panels and docks.
// GTK4 removed gdk_monitor_get_workarea and Wayland has no protocol for it, so
// Screen.WorkArea is the whole monitor on this backend and anything positioning
// itself lands under the taskbar.
//
// The window manager still publishes _NET_WORKAREA on the X11 root window, and
// a Wayland session keeps it current through XWayland, so it is read from there
// — including from a Wayland app, whose process already has libX11 mapped
// because GTK links both backends. Returns FALSE when there is no X display at
// all, leaving the caller on the full monitor as before.
//
// The area is in X11 pixels. right is the right edge of the rightmost monitor in
// the same pixels, or 0 if GTK itself is on X11, where the monitor's scale applies.
gboolean screen_work_area(int *x, int *y, int *width, int *height, int *right) {
#ifdef GDK_WINDOWING_X11
    resolve_x11_funcs();
    if (wails_XOpenDisplay == NULL || wails_XGetWindowProperty == NULL || wails_XFree == NULL ||
        wails_XInternAtom == NULL || wails_XCloseDisplay == NULL) {
        return FALSE;
    }

    Display *display = wails_XOpenDisplay(NULL);
    if (display == NULL) return FALSE;

    gboolean ok = FALSE;
    unsigned long count = 0;
    long *areas = root_cardinals(display, "_NET_WORKAREA", &count);
    if (areas != NULL) {
        // There is one rectangle for each virtual desktop.
        unsigned long first = 0, desktops = 0;
        long *desktop = root_cardinals(display, "_NET_CURRENT_DESKTOP", &desktops);
        if (desktop != NULL) {
            if (desktop[0] >= 0 && (unsigned long)desktop[0] < count / 4) first = desktop[0] * 4;
            wails_XFree(desktop);
        }
        if (count >= 4) {
            *x = (int)areas[first];
            *y = (int)areas[first + 1];
            *width = (int)areas[first + 2];
            *height = (int)areas[first + 3];
            *right = GDK_IS_X11_DISPLAY(gdk_display_get_default()) ? 0 : monitors_right(display);
            ok = *width > 0 && *height > 0;
        }
        wails_XFree(areas);
    }

    wails_XCloseDisplay(display);
    return ok;
#else
    (void)x; (void)y; (void)width; (void)height; (void)right;
    return FALSE;
#endif
}

// window_show_inactive maps a window without asking for focus: a user time of zero
// is how a client tells an X11 window manager not to give it any, and present would
// ask for it. Wayland has no such word, so what happens there is the compositor's.
void window_show_inactive(GtkWindow *window) {
#ifdef GDK_WINDOWING_X11
    gtk_widget_realize(GTK_WIDGET(window));
    GtkNative *native = gtk_widget_get_native(GTK_WIDGET(window));
    GdkSurface *surface = native == NULL ? NULL : gtk_native_get_surface(native);
    if (surface != NULL && GDK_IS_X11_SURFACE(surface)) {
        x11_clear_user_time(surface);
    }
#endif
    gtk_widget_set_visible(GTK_WIDGET(window), TRUE);
    window_apply_pending_always_on_top(window);
    // A window manager raises what it maps, focused or not, and this one is to stay
    // out of the way. Lowering is a request, so a Wayland compositor may not.
    GtkNative *shown = gtk_widget_get_native(GTK_WIDGET(window));
    GdkSurface *mapped = shown == NULL ? NULL : gtk_native_get_surface(shown);
    if (mapped != NULL && GDK_IS_TOPLEVEL(mapped)) {
        gdk_toplevel_lower(GDK_TOPLEVEL(mapped));
    }
}

// window_clear_background lets what is behind a window show through where its content
// draws nothing. GTK4 does this with style, not a visual.
G_GNUC_BEGIN_IGNORE_DEPRECATIONS
void window_clear_background(GtkWindow *window) {
    GtkCssProvider *provider = gtk_css_provider_new();
    gtk_css_provider_load_from_data(provider, "window.wails-see-through, window.wails-see-through #webview-box { background: transparent; }", -1);
    gtk_style_context_add_provider_for_display(gtk_widget_get_display(GTK_WIDGET(window)), GTK_STYLE_PROVIDER(provider), GTK_STYLE_PROVIDER_PRIORITY_APPLICATION);
    g_object_unref(provider);
    gtk_widget_add_css_class(GTK_WIDGET(window), "wails-see-through");
}
G_GNUC_END_IGNORE_DEPRECATIONS

// primary_monitor_x11 returns the monitor that the user made primary, or NULL if
// the display is not X11 or has none. The caller does not own it.
GdkMonitor *primary_monitor_x11(GdkDisplay *display) {
    GdkMonitor *monitor = NULL;
#ifdef GDK_WINDOWING_X11
    if (GDK_IS_X11_DISPLAY(display)) {
        G_GNUC_BEGIN_IGNORE_DEPRECATIONS
        monitor = gdk_x11_display_get_primary_monitor(display);
        G_GNUC_END_IGNORE_DEPRECATIONS
    }
#endif
    return monitor;
}

void window_move_x11(GtkWindow *window, int x, int y) {
#ifdef GDK_WINDOWING_X11
    GtkNative *native = gtk_widget_get_native(GTK_WIDGET(window));
    if (native == NULL) return;

    GdkSurface *surface = gtk_native_get_surface(native);
    if (surface == NULL) return;

    GdkDisplay *display = gdk_surface_get_display(surface);
    if (!GDK_IS_X11_DISPLAY(display)) return;

    resolve_x11_funcs();
    if (wails_XMoveWindow == NULL) return;

    Display *xdisplay = x11_display(display);
    Window xwindow = x11_window(surface);
    wails_XMoveWindow(xdisplay, xwindow, x, y);
    if (wails_XFlush != NULL) wails_XFlush(xdisplay);
#endif
}

// window_x11_frame reads what fitting a mapped window needs: the size of its content,
// the size of that with the window manager's frame, and the work area of its monitor.
// It returns FALSE where they cannot be known, which is everywhere but X11. A window
// manager that draws no frame has no extents, and the frame is then the content.
gboolean window_x11_frame(GtkWindow *window, int *width, int *height, int *frame_width, int *frame_height, GdkRectangle *area) {
#ifdef GDK_WINDOWING_X11
    GtkNative *native = gtk_widget_get_native(GTK_WIDGET(window));
    GdkSurface *surface = native == NULL ? NULL : gtk_native_get_surface(native);
    if (surface == NULL) return FALSE;

    GdkDisplay *display = gdk_surface_get_display(surface);
    if (!GDK_IS_X11_DISPLAY(display)) return FALSE;

    GdkMonitor *monitor = gdk_display_get_monitor_at_surface(display, surface);
    if (monitor == NULL || !x11_work_area(monitor, area)) return FALSE;

    *width = gdk_surface_get_width(surface);
    *height = gdk_surface_get_height(surface);
    *frame_width = *width;
    *frame_height = *height;

    resolve_x11_funcs();
    if (wails_XGetWindowProperty == NULL || wails_XInternAtom == NULL || wails_XFree == NULL) return TRUE;

    Display *xdisplay = x11_display(display);
    Atom type;
    int format;
    unsigned long count, remaining;
    unsigned char *data = NULL;
    Atom extents = wails_XInternAtom(xdisplay, "_NET_FRAME_EXTENTS", False);
    if (wails_XGetWindowProperty(xdisplay, x11_window(surface), extents, 0, 4, False, XA_CARDINAL,
                                 &type, &format, &count, &remaining, &data) == Success && data != NULL) {
        if (type == XA_CARDINAL && format == 32 && count == 4) {
            const long *sides = (const long *)data; // left, right, top, bottom
            *frame_width += (int)(sides[0] + sides[1]);
            *frame_height += (int)(sides[2] + sides[3]);
        }
        wails_XFree(data);
    }
    return TRUE;
#else
    return FALSE;
#endif
}

// A window manager frames a window a moment after GDK calls it mapped, and GDK has no
// signal for that, so this looks for the frame. One that never comes is not a fault: a
// window manager may draw none, and then the content is the whole window.
#define WINDOW_FRAME_CHECKS 40
#define WINDOW_FRAME_CHECK_MS 50

typedef struct {
    GtkWindow *window;
    uintptr_t id;
    int checks;
} WindowFrameWait;

static gboolean check_window_frame(gpointer data) {
    WindowFrameWait *wait = data;
    int width = 0, height = 0, frame_width = 0, frame_height = 0;
    GdkRectangle area;
    gboolean framed = window_x11_frame(wait->window, &width, &height, &frame_width, &frame_height, &area) &&
                      width > 1 && height > 1 && (frame_width > width || frame_height > height);
    if (!framed && --wait->checks > 0) return G_SOURCE_CONTINUE;
    if (framed) handleWindowFramed(wait->id);
    g_object_unref(wait->window);
    g_free(wait);
    return G_SOURCE_REMOVE;
}

static void on_surface_mapped(GdkSurface *surface, GParamSpec *pspec, gpointer data) {
    if (!gdk_surface_get_mapped(surface)) return;
    g_signal_handlers_disconnect_by_func(surface, G_CALLBACK(on_surface_mapped), data);
    WindowFrameWait *wait = data;
    g_timeout_add(WINDOW_FRAME_CHECK_MS, check_window_frame, wait);
}

static void on_window_realized_for_frame(GtkWidget *widget, gpointer data) {
    g_signal_handlers_disconnect_by_func(widget, G_CALLBACK(on_window_realized_for_frame), data);
    GdkSurface *surface = gtk_native_get_surface(GTK_NATIVE(widget));
    if (surface != NULL) g_signal_connect(surface, "notify::mapped", G_CALLBACK(on_surface_mapped), data);
}

// window_notify_framed calls handleWindowFramed once, when the window is first on screen
// with a frame around it. Only X11 reports one, so anywhere else it never calls.
void window_notify_framed(GtkWindow *window, uintptr_t winID) {
#ifdef GDK_WINDOWING_X11
    if (!GDK_IS_X11_DISPLAY(gtk_widget_get_display(GTK_WIDGET(window)))) return;
    WindowFrameWait *wait = g_new0(WindowFrameWait, 1);
    wait->window = g_object_ref(window);
    wait->id = winID;
    wait->checks = WINDOW_FRAME_CHECKS;
    if (gtk_widget_get_realized(GTK_WIDGET(window))) on_window_realized_for_frame(GTK_WIDGET(window), wait);
    else g_signal_connect(window, "realize", G_CALLBACK(on_window_realized_for_frame), wait);
#endif
}

void window_get_position_x11(GtkWindow *window, int *x, int *y) {
    *x = 0;
    *y = 0;
#ifdef GDK_WINDOWING_X11
    GtkNative *native = gtk_widget_get_native(GTK_WIDGET(window));
    if (native == NULL) return;

    GdkSurface *surface = gtk_native_get_surface(native);
    if (surface == NULL) return;

    GdkDisplay *display = gdk_surface_get_display(surface);
    if (!GDK_IS_X11_DISPLAY(display)) return;

    resolve_x11_funcs();
    if (wails_XTranslateCoordinates == NULL) return;

    Display *xdisplay = x11_display(display);
    Window xwindow = x11_window(surface);

    Window child;
    Window root = DefaultRootWindow(xdisplay);
    int abs_x, abs_y;
    if (wails_XTranslateCoordinates(xdisplay, xwindow, root, 0, 0, &abs_x, &abs_y, &child)) {
        *x = abs_x;
        *y = abs_y;
    }
#endif
}

// ============================================================================
// Always-on-top (X11 only via _NET_WM_STATE_ABOVE)
// ============================================================================

static void window_send_always_on_top_x11(GtkWindow *window, gboolean always_on_top) {
#ifdef GDK_WINDOWING_X11
    GtkNative *native = gtk_widget_get_native(GTK_WIDGET(window));
    if (native == NULL) return;

    GdkSurface *surface = gtk_native_get_surface(native);
    if (surface == NULL) return;

    GdkDisplay *display = gdk_surface_get_display(surface);
    if (!GDK_IS_X11_DISPLAY(display)) return;

    resolve_x11_funcs();
    if (wails_XSendEvent == NULL || wails_XInternAtom == NULL) return;

    Display *xdisplay = x11_display(display);
    Window xwindow = x11_window(surface);
    Window root = DefaultRootWindow(xdisplay);

    Atom net_wm_state = wails_XInternAtom(xdisplay, "_NET_WM_STATE", False);
    Atom net_wm_state_above = wails_XInternAtom(xdisplay, "_NET_WM_STATE_ABOVE", False);

    XEvent xev = {0};
    xev.type = ClientMessage;
    xev.xclient.display = xdisplay;
    xev.xclient.window = xwindow;
    xev.xclient.message_type = net_wm_state;
    xev.xclient.format = 32;
    xev.xclient.data.l[0] = always_on_top ? 1 : 0; // _NET_WM_STATE_ADD=1, _NET_WM_STATE_REMOVE=0
    xev.xclient.data.l[1] = net_wm_state_above;
    xev.xclient.data.l[2] = 0;
    xev.xclient.data.l[3] = 1; // source: normal application

    wails_XSendEvent(xdisplay, root, False,
                     SubstructureRedirectMask | SubstructureNotifyMask, &xev);
    if (wails_XFlush != NULL) wails_XFlush(xdisplay);
#endif
}

void window_set_always_on_top(GtkWindow *window, gboolean always_on_top) {
    // Store the desired state so windowShow can re-apply it if the surface
    // doesn't exist yet. Use 1=true, 2=false as sentinels (NULL means never set).
    g_object_set_data(G_OBJECT(window), "wails-always-on-top",
                      GINT_TO_POINTER(always_on_top ? 1 : 2));
    window_send_always_on_top_x11(window, always_on_top);
}

// Apply a previously-set always-on-top state once the window surface exists.
// Called from windowShow after gtk_window_present.
void window_apply_pending_always_on_top(GtkWindow *window) {
    gpointer stored = g_object_get_data(G_OBJECT(window), "wails-always-on-top");
    if (stored == NULL) return; // never been set
    window_send_always_on_top_x11(window, GPOINTER_TO_INT(stored) == 1 ? TRUE : FALSE);
}

// ============================================================================
// Window size constraints (max size enforcement for GTK4)
// ============================================================================

static void on_window_size_changed(GObject *object, GParamSpec *pspec, gpointer data) {
    GtkWindow *window = GTK_WINDOW(object);

    // Don't clamp during fullscreen or maximize - these should bypass max size
    // constraints, matching V2 behaviour where geometry hints are suspended.
    if (gtk_window_is_fullscreen(window) || gtk_window_is_maximized(window)) return;

    int maxW = GPOINTER_TO_INT(g_object_get_data(G_OBJECT(window), "wails-max-width"));
    int maxH = GPOINTER_TO_INT(g_object_get_data(G_OBJECT(window), "wails-max-height"));

    if (maxW <= 0 && maxH <= 0) return;

    int w = gtk_widget_get_width(GTK_WIDGET(window));
    int h = gtk_widget_get_height(GTK_WIDGET(window));

    gboolean needs_clamp = FALSE;
    if (maxW > 0 && w > maxW) { w = maxW; needs_clamp = TRUE; }
    if (maxH > 0 && h > maxH) { h = maxH; needs_clamp = TRUE; }

    if (needs_clamp) {
        gtk_window_set_default_size(window, w, h);
    }
}

void window_set_max_size(GtkWindow *window, int maxWidth, int maxHeight) {
    g_object_set_data(G_OBJECT(window), "wails-max-width", GINT_TO_POINTER(maxWidth));
    g_object_set_data(G_OBJECT(window), "wails-max-height", GINT_TO_POINTER(maxHeight));

    // Check if we already connected the signal
    gpointer connected = g_object_get_data(G_OBJECT(window), "wails-max-size-connected");
    if (connected == NULL) {
        g_signal_connect(window, "notify::default-width", G_CALLBACK(on_window_size_changed), NULL);
        g_signal_connect(window, "notify::default-height", G_CALLBACK(on_window_size_changed), NULL);
        g_object_set_data(G_OBJECT(window), "wails-max-size-connected", GINT_TO_POINTER(1));
    }

}

// ============================================================================
// Misc
// ============================================================================

int GetNumScreens(void) {
    return 0;
}
