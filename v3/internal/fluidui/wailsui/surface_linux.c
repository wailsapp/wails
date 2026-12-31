//go:build linux && cgo && !purego && !fluidui && !gtk3 && !android && !server && !gpuview

#include <gtk/gtk.h>
#if !GTK_CHECK_VERSION(4, 12, 0)
#error "The fluidui native host requires GTK 4.12 or newer"
#endif
#include "surface_linux.h"
#include <dlfcn.h>
#include <math.h>
#include <stdlib.h>

extern void fluiduiRender(uintptr_t handle);
extern void fluiduiUnrealize(uintptr_t handle);
extern void fluiduiPointer(uintptr_t handle, double x, double y);
extern void fluiduiButton(uintptr_t handle, unsigned int button, int down, double x, double y);
extern void fluiduiKey(uintptr_t handle, unsigned int key, unsigned int base, unsigned int state, int down);
extern void fluiduiKeyFiltering(uintptr_t handle);
extern void fluiduiKeyFiltered(uintptr_t handle, unsigned int key, unsigned int base, unsigned int state, int taken);
extern void fluiduiText(uintptr_t handle, char *text);
extern void fluiduiPreedit(uintptr_t handle, char *text, int cursor);
extern void fluiduiFocus(uintptr_t handle, int focused);
extern void fluiduiWindowActive(uintptr_t handle, int active);
extern void fluiduiScroll(uintptr_t handle, double x, double y, int precise, unsigned int time);
extern void fluiduiPinch(uintptr_t handle, double change);
extern char *fluiduiDragPrepare(uintptr_t handle, double x, double y);
extern int fluiduiDragOver(uintptr_t handle, char *token, double x, double y);
extern void fluiduiDragLeave(uintptr_t handle);
extern int fluiduiDragDrop(uintptr_t handle, char *token, double x, double y);
extern void fluiduiDragEnd(uintptr_t handle, char *token, int dropped, int cancelled);
extern int fluiduiWindowFrameless(uintptr_t handle);
extern void fluiduiFilesDropped(uintptr_t handle, char **paths, int count, double x, double y);
extern int fluiduiWindowDrag(uintptr_t handle, double x, double y);
extern void fluiduiWindowGesture(uintptr_t handle);
extern char *fluiduiDragBegin(uintptr_t handle, char *token);

struct FluidUISurface {
    GtkWidget *area;
    GtkWindow *window;
    GtkIMContext *ime;
    uintptr_t handle;
    guint bootstrap_tick, continuous_tick;
    char *drag_token;
    double pinch_scale;
    gboolean drag_cancelled, drag_failed, drop_inside;
    double drop_x, drop_y, pointer_x, pointer_y;
    // The last press on a handle, by its event's time, for telling a double click.
    guint32 last_press_time;
    double last_press_x, last_press_y;
};

// Ebitengine owns one atlas/device per process. All areas reuse this exact
// context so textures, framebuffer objects and vertex arrays remain valid when
// switching windows. A display context outlives any individual native window, and this
// one stays when there is none, for the next to open.
static GdkGLContext *renderer_context;
static GtkDragSource *active_drag_source;

// A private boxed value has no MIME serializer. GTK can transfer it between
// windows in this process, but the desktop cannot interpret a workspace token
// as text, a URI or a file to open.
static gpointer copy_drag_token(gpointer token) { return g_strdup(token); }
static GType drag_token_type(void) {
    static GType type;
    if (!type) type = g_boxed_type_register_static("FluidUIWorkspaceDragToken", copy_drag_token, g_free);
    return type;
}

static GdkGLContext *create_context(GtkGLArea *area, gpointer data) {
    if (!renderer_context) {
        GError *error = NULL;
        GdkGLContext *context = gdk_display_create_gl_context(gtk_widget_get_display(GTK_WIDGET(area)), &error);
        if (context) {
            gdk_gl_context_set_required_version(context, 3, 0);
            gdk_gl_context_set_allowed_apis(context, GDK_GL_API_GL | GDK_GL_API_GLES);
            if (!gdk_gl_context_realize(context, &error)) g_clear_object(&context);
        }
        if (!context) {
            gtk_gl_area_set_error(area, error);
            g_clear_error(&error);
            return NULL;
        }
        renderer_context = context;
    }
    return g_object_ref(renderer_context);
}

static gboolean render(GtkGLArea *area, GdkGLContext *context, gpointer data) {
    FluidUISurface *surface = data;
    fluiduiRender(surface->handle);
    return TRUE;
}
static void unrealize(GtkWidget *widget, gpointer data) {
    fluiduiUnrealize(((FluidUISurface *)data)->handle);
}
static gboolean continuous_frame(GtkWidget *widget, GdkFrameClock *clock, gpointer data) {
    FluidUISurface *surface = data;
    if (gtk_gl_area_get_error(GTK_GL_AREA(widget))) {
        surface->continuous_tick = 0;
        fluiduiRender(surface->handle);
        return G_SOURCE_REMOVE;
    }
    gtk_gl_area_queue_render(GTK_GL_AREA(widget));
    return G_SOURCE_CONTINUE;
}
void fluidui_surface_set_continuous(FluidUISurface *surface, int active) {
    if (active && !surface->continuous_tick) {
        surface->continuous_tick = gtk_widget_add_tick_callback(surface->area, continuous_frame, surface, NULL);
    } else if (!active && surface->continuous_tick) {
        gtk_widget_remove_tick_callback(surface->area, surface->continuous_tick);
        surface->continuous_tick = 0;
    }
}
// GtkGLArea may not emit render when context creation fails. One initial
// frame-clock callback reports that error after Go has received the surface.
static gboolean bootstrap(GtkWidget *widget, GdkFrameClock *clock, gpointer data) {
    FluidUISurface *surface = data;
    surface->bootstrap_tick = 0;
    if (gtk_gl_area_get_error(GTK_GL_AREA(widget))) fluiduiRender(surface->handle);
    else gtk_gl_area_queue_render(GTK_GL_AREA(widget));
    return G_SOURCE_REMOVE;
}
// A press on a handle close enough in time and place to the last makes a double click.
// GTK cannot count one: the window manager has taken the first press, and its release,
// to move the window.
static gboolean double_click(FluidUISurface *surface, guint32 time, double x, double y) {
    int interval = 400, distance = 5; // GTK's own defaults
    GtkSettings *settings = gtk_settings_get_default();
    if (settings) g_object_get(settings, "gtk-double-click-time", &interval, "gtk-double-click-distance", &distance, NULL);
    gboolean twice = surface->last_press_time != 0 && time - surface->last_press_time <= (guint32)interval &&
                     fabs(x - surface->last_press_x) <= distance && fabs(y - surface->last_press_y) <= distance;
    if (twice) surface->last_press_time = 0;
    else { surface->last_press_time = time; surface->last_press_x = x; surface->last_press_y = y; }
    return twice;
}
static void motion(GtkEventControllerMotion *controller, double x, double y, gpointer data) {
    FluidUISurface *surface = data;
    surface->pointer_x = x; surface->pointer_y = y;
    fluiduiPointer(surface->handle, x, y);
}
static int window_edge(FluidUISurface *surface, double x, double y) {
    if (!fluiduiWindowFrameless(surface->handle)) return -1;
    GtkRoot *root = gtk_widget_get_root(surface->area);
    if (!GTK_IS_WINDOW(root)) return -1;
    gboolean left = x < 5, right = x >= gtk_widget_get_width(surface->area)-5;
    gboolean top = y < 5, bottom = y >= gtk_widget_get_height(surface->area)-5;
    int edge = -1;
    if (gtk_window_get_resizable(GTK_WINDOW(root)) && !gtk_window_is_maximized(GTK_WINDOW(root))) {
        if (top) edge = left ? GDK_SURFACE_EDGE_NORTH_WEST : right ? GDK_SURFACE_EDGE_NORTH_EAST : GDK_SURFACE_EDGE_NORTH;
        else if (bottom) edge = left ? GDK_SURFACE_EDGE_SOUTH_WEST : right ? GDK_SURFACE_EDGE_SOUTH_EAST : GDK_SURFACE_EDGE_SOUTH;
        else if (left) edge = GDK_SURFACE_EDGE_WEST;
        else if (right) edge = GDK_SURFACE_EDGE_EAST;
    }
    return edge;
}

int fluidui_surface_window_cursor(FluidUISurface *surface, int shape) {
    int edge = window_edge(surface, surface->pointer_x, surface->pointer_y);
    switch (edge) {
    case GDK_SURFACE_EDGE_NORTH_WEST: case GDK_SURFACE_EDGE_SOUTH_EAST: return 6;
    case GDK_SURFACE_EDGE_NORTH_EAST: case GDK_SURFACE_EDGE_SOUTH_WEST: return 7;
    case GDK_SURFACE_EDGE_NORTH: case GDK_SURFACE_EDGE_SOUTH: return 5;
    case GDK_SURFACE_EDGE_WEST: case GDK_SURFACE_EDGE_EAST: return 4;
    }
    if (fluiduiWindowDrag(surface->handle, surface->pointer_x, surface->pointer_y)) return 0;
    return shape;
}

// A frameless window still delegates movement and resizing to the compositor.
// Use the originating GDK event's device/time, required by Wayland's input serial.
static gboolean window_gesture(FluidUISurface *surface, GtkGestureClick *gesture, int count, double x, double y) {
    if (gtk_gesture_single_get_current_button(GTK_GESTURE_SINGLE(gesture)) != 1) return FALSE;
    GtkRoot *root = gtk_widget_get_root(surface->area);
    if (!GTK_IS_WINDOW(root)) return FALSE;
    GdkSurface *native = gtk_native_get_surface(GTK_NATIVE(root));
    GdkEvent *event = gtk_event_controller_get_current_event(GTK_EVENT_CONTROLLER(gesture));
    if (!GDK_IS_TOPLEVEL(native) || !event) return FALSE;
    int edge = window_edge(surface, x, y);
    if (edge < 0 && !fluiduiWindowDrag(surface->handle, x, y)) return FALSE;
    double sx, sy;
    if (!gdk_event_get_position(event, &sx, &sy)) return FALSE;
    GdkDevice *device = gdk_event_get_device(event);
    if (!device) return FALSE;
    gtk_gesture_set_state(GTK_GESTURE(gesture), GTK_EVENT_SEQUENCE_CLAIMED);
    fluiduiWindowGesture(surface->handle);
    if (edge >= 0) gdk_toplevel_begin_resize(GDK_TOPLEVEL(native), edge, device, 1, sx, sy, gdk_event_get_time(event));
    else if (count == 2 || double_click(surface, gdk_event_get_time(event), x, y)) {
        surface->last_press_time = 0;
        if (gtk_window_is_maximized(GTK_WINDOW(root))) gtk_window_unmaximize(GTK_WINDOW(root));
        else gtk_window_maximize(GTK_WINDOW(root));
    } else {
        // The move starts on the press. Waiting for the pointer to pass a threshold
        // first, as GtkWindowHandle does, loses the way it has gone by then: a Wayland
        // compositor holds the window where it is under the pointer as the move starts,
        // and on a busy main thread the motion that passes the threshold comes late.
        gdk_toplevel_begin_move(GDK_TOPLEVEL(native), device, 1, sx, sy, gdk_event_get_time(event));
    }
    return TRUE;
}

static void press(GtkGestureClick *gesture, int count, double x, double y, gpointer data) {
    FluidUISurface *surface = data;
    if (window_gesture(surface, gesture, count, x, y)) return;
    gtk_widget_grab_focus(surface->area);
    fluiduiButton(surface->handle, gtk_gesture_single_get_current_button(GTK_GESTURE_SINGLE(gesture)), 1, x, y);
    // Leave the sequence available to GtkDragSource until it decides whether
    // the original press was on a transferable tab.
}
static void release(GtkGestureClick *gesture, int count, double x, double y, gpointer data) {
    fluiduiButton(((FluidUISurface *)data)->handle, gtk_gesture_single_get_current_button(GTK_GESTURE_SINGLE(gesture)), 0, x, y);
}
// The keyval the key types with no modifiers held, in the layout in use, or 0.
static guint unshifted_keyval(FluidUISurface *surface, GtkEventControllerKey *controller, guint code) {
    guint keyval = 0;
    gdk_display_translate_key(gtk_widget_get_display(surface->area), code, 0,
        gtk_event_controller_key_get_group(controller), &keyval, NULL, NULL, NULL);
    return keyval;
}
static gboolean key_press(GtkEventControllerKey *controller, guint key, guint code, GdkModifierType state, gpointer data) {
    if (active_drag_source) {
        if (key == GDK_KEY_Escape) {
            gtk_drag_source_drag_cancel(active_drag_source);
        }
        return TRUE;
    }
    FluidUISurface *surface = data;
    GdkEvent *event = gtk_event_controller_get_current_event(GTK_EVENT_CONTROLLER(controller));
    fluiduiKeyFiltering(surface->handle);
    gboolean taken = gtk_im_context_filter_keypress(surface->ime, event);
    fluiduiKeyFiltered(surface->handle, key, unshifted_keyval(surface, controller, code), state, taken);
    return TRUE;
}
static void key_release(GtkEventControllerKey *controller, guint key, guint code, GdkModifierType state, gpointer data) {
    if (active_drag_source) return;
    FluidUISurface *surface = data;
    // The input method may need the release. The UI hears it either way, and
    // ignores one for a key it never saw go down.
    gtk_im_context_filter_keypress(surface->ime, gtk_event_controller_get_current_event(GTK_EVENT_CONTROLLER(controller)));
    fluiduiKey(surface->handle, key, unshifted_keyval(surface, controller, code), state, 0);
}
static void commit(GtkIMContext *context, char *text, gpointer data) {
    if (active_drag_source) return;
    fluiduiText(((FluidUISurface *)data)->handle, text);
}
static void preedit(GtkIMContext *context, gpointer data) {
    if (active_drag_source) return;
    char *text = NULL; PangoAttrList *attrs = NULL; int cursor = 0;
    gtk_im_context_get_preedit_string(context, &text, &attrs, &cursor);
    fluiduiPreedit(((FluidUISurface *)data)->handle, text, cursor);
    g_free(text);
    if (attrs) pango_attr_list_unref(attrs);
}
static void focus_enter(GtkEventControllerFocus *controller, gpointer data) {
    FluidUISurface *surface = data;
    gtk_im_context_focus_in(surface->ime);
    fluiduiFocus(surface->handle, 1);
}
static void focus_leave(GtkEventControllerFocus *controller, gpointer data) {
    FluidUISurface *surface = data;
    gtk_im_context_focus_out(surface->ime);
    fluiduiFocus(surface->handle, 0);
}
static gboolean scroll(GtkEventControllerScroll *controller, double x, double y, gpointer data) {
    GdkEvent *event = gtk_event_controller_get_current_event(GTK_EVENT_CONTROLLER(controller));
    int precise = gtk_event_controller_scroll_get_unit(controller) == GDK_SCROLL_UNIT_SURFACE;
    fluiduiScroll(((FluidUISurface *)data)->handle, -x, -y, precise, event ? gdk_event_get_time(event) : 0);
    return TRUE;
}

// GTK gives a pinch's scale from where it began, and the UI takes each change.
static void pinch_begin(GtkGesture *gesture, GdkEventSequence *sequence, gpointer data) {
    ((FluidUISurface *)data)->pinch_scale = 1;
}
static void pinch_change(GtkGestureZoom *gesture, double scale, gpointer data) {
    FluidUISurface *surface = data;
    if (scale <= 0 || surface->pinch_scale <= 0) return;
    fluiduiPinch(surface->handle, scale / surface->pinch_scale - 1);
    surface->pinch_scale = scale;
}

static GdkContentProvider *drag_prepare(GtkDragSource *source, double x, double y, gpointer data) {
    FluidUISurface *surface = data;
    char *token = fluiduiDragPrepare(surface->handle, x, y);
    if (!token) return NULL;
    g_free(surface->drag_token);
    surface->drag_token = token;
    surface->drag_cancelled = FALSE;
    surface->drag_failed = FALSE;
    return gdk_content_provider_new_typed(drag_token_type(), token);
}
static gboolean drag_cancel(GtkDragSource *source, GdkDrag *drag, GdkDragCancelReason reason, gpointer data) {
    FluidUISurface *surface = data;
    surface->drag_cancelled = reason != GDK_DRAG_CANCEL_NO_TARGET;
    surface->drag_failed = TRUE;
    return TRUE;
}
static void drag_begin(GtkDragSource *source, GdkDrag *drag, gpointer data) {
    FluidUISurface *surface = data;
    active_drag_source = source;
    gtk_im_context_reset(surface->ime);
    char *title = fluiduiDragBegin(surface->handle, surface->drag_token);
    GtkWidget *label = gtk_label_new(title);
    g_free(title);
    gtk_widget_set_margin_start(label, 14);
    gtk_widget_set_margin_end(label, 14);
    gtk_widget_set_margin_top(label, 8);
    gtk_widget_set_margin_bottom(label, 8);
    GtkWidget *frame = gtk_frame_new(NULL);
    gtk_frame_set_child(GTK_FRAME(frame), label);
    gtk_widget_add_css_class(frame, "background");
    gtk_drag_icon_set_child(GTK_DRAG_ICON(gtk_drag_icon_get_for_drag(drag)), frame);
    gdk_drag_set_hotspot(drag, 12, 12);
}
static void drag_end(GtkDragSource *source, GdkDrag *drag, gboolean delete_data, gpointer data) {
    FluidUISurface *surface = data;
    if (active_drag_source == source) active_drag_source = NULL;
    char *token = surface->drag_token;
    surface->drag_token = NULL;
    delete_data = delete_data && !surface->drag_failed;
    if (token) fluiduiDragEnd(surface->handle, token, delete_data, surface->drag_cancelled);
    g_free(token);
}
static GdkDragAction evaluate_drag_target(GtkDropTarget *target, FluidUISurface *surface) {
    const GValue *value = gtk_drop_target_get_value(target);
    // GTK waits for pending preload data before emitting ::drop, where the
    // application validates the token. Advertise a possible move meanwhile so
    // an immediate release isn't misreported to the source as "no target".
    if (!value) return GDK_ACTION_MOVE;
    if (!G_VALUE_HOLDS(value, drag_token_type())) return 0;
    return fluiduiDragOver(surface->handle, (char *)g_value_get_boxed(value), surface->drop_x, surface->drop_y) ? GDK_ACTION_MOVE : 0;
}
static GdkDragAction drag_over(GtkDropTarget *target, double x, double y, gpointer data) {
    FluidUISurface *surface = data;
    surface->drop_inside = TRUE;
    surface->drop_x = x;
    surface->drop_y = y;
    GdkDragAction action = evaluate_drag_target(target, surface);
    return action;
}
static void drag_value_changed(GtkDropTarget *target, GParamSpec *property, gpointer data) {
    FluidUISurface *surface = data;
    GdkDrop *drop = gtk_drop_target_get_current_drop(target);
    if (!surface->drop_inside || !drop || !gtk_drop_target_get_value(target)) return;
    // Preload completion doesn't emit motion. Refresh the docking preview and
    // native acceptance even if the user holds the pointer completely still.
    GdkDragAction action = evaluate_drag_target(target, surface);
    gdk_drop_status(drop, action, action);
    if (action) gtk_widget_set_state_flags(surface->area, GTK_STATE_FLAG_DROP_ACTIVE, FALSE);
    else gtk_widget_unset_state_flags(surface->area, GTK_STATE_FLAG_DROP_ACTIVE);
}
static void drag_leave(GtkDropTarget *target, gpointer data) {
    FluidUISurface *surface = data;
    surface->drop_inside = FALSE;
    fluiduiDragLeave(surface->handle);
}
static gboolean drag_drop(GtkDropTarget *target, const GValue *value, double x, double y, gpointer data) {
    if (!G_VALUE_HOLDS(value, drag_token_type())) return FALSE;
    return fluiduiDragDrop(((FluidUISurface *)data)->handle, (char *)g_value_get_boxed(value), x, y);
}

static void window_active_changed(GObject *object, GParamSpec *spec, gpointer data) {
    FluidUISurface *surface = data;
    fluiduiWindowActive(surface->handle, gtk_widget_get_visible(GTK_WIDGET(surface->window)) && gtk_window_is_active(surface->window));
}

FluidUISurface *fluidui_surface_new(GtkWindow *window, uintptr_t handle) {
    FluidUISurface *surface = g_new0(FluidUISurface, 1);
    surface->handle = handle;
    surface->window = window;
    g_signal_connect(window, "notify::is-active", G_CALLBACK(window_active_changed), surface);
    g_signal_connect(window, "notify::visible", G_CALLBACK(window_active_changed), surface);
    surface->area = gtk_gl_area_new();
    g_signal_connect(surface->area, "create-context", G_CALLBACK(create_context), surface);
    gtk_gl_area_set_required_version(GTK_GL_AREA(surface->area), 3, 0);
    gtk_gl_area_set_allowed_apis(GTK_GL_AREA(surface->area), GDK_GL_API_GL | GDK_GL_API_GLES);
    gtk_gl_area_set_has_depth_buffer(GTK_GL_AREA(surface->area), FALSE);
    gtk_gl_area_set_has_stencil_buffer(GTK_GL_AREA(surface->area), TRUE);
    gtk_widget_set_hexpand(surface->area, TRUE);
    gtk_widget_set_vexpand(surface->area, TRUE);
    gtk_widget_set_focusable(surface->area, TRUE);
    gtk_widget_set_focus_on_click(surface->area, TRUE);
    gtk_widget_set_name(surface->area, "fluidui-content");
    surface->ime = gtk_im_multicontext_new();
    gtk_im_context_set_client_widget(surface->ime, surface->area);
    gtk_im_context_set_use_preedit(surface->ime, TRUE);
    g_signal_connect(surface->ime, "commit", G_CALLBACK(commit), surface);
    g_signal_connect(surface->ime, "preedit-changed", G_CALLBACK(preedit), surface);
    GtkEventController *keys = gtk_event_controller_key_new();
    g_signal_connect(keys, "key-pressed", G_CALLBACK(key_press), surface);
    g_signal_connect(keys, "key-released", G_CALLBACK(key_release), surface);
    gtk_widget_add_controller(surface->area, keys);
    GtkEventController *pointer = gtk_event_controller_motion_new();
    g_signal_connect(pointer, "motion", G_CALLBACK(motion), surface);
    g_signal_connect(pointer, "enter", G_CALLBACK(motion), surface);
    gtk_widget_add_controller(surface->area, pointer);
    GtkGesture *click = gtk_gesture_click_new();
    gtk_gesture_single_set_button(GTK_GESTURE_SINGLE(click), 0);
    g_signal_connect(click, "pressed", G_CALLBACK(press), surface);
    g_signal_connect(click, "released", G_CALLBACK(release), surface);
    gtk_widget_add_controller(surface->area, GTK_EVENT_CONTROLLER(click));
    GtkDragSource *source = gtk_drag_source_new();
    gtk_drag_source_set_actions(source, GDK_ACTION_MOVE);
    gtk_event_controller_set_propagation_phase(GTK_EVENT_CONTROLLER(source), GTK_PHASE_CAPTURE);
    g_signal_connect(source, "prepare", G_CALLBACK(drag_prepare), surface);
    g_signal_connect(source, "drag-begin", G_CALLBACK(drag_begin), surface);
    g_signal_connect(source, "drag-cancel", G_CALLBACK(drag_cancel), surface);
    g_signal_connect(source, "drag-end", G_CALLBACK(drag_end), surface);
    gtk_widget_add_controller(surface->area, GTK_EVENT_CONTROLLER(source));
    GtkDropTarget *target = gtk_drop_target_new(drag_token_type(), GDK_ACTION_MOVE);
    gtk_drop_target_set_preload(target, TRUE);
    g_signal_connect(target, "notify::value", G_CALLBACK(drag_value_changed), surface);
    g_signal_connect(target, "enter", G_CALLBACK(drag_over), surface);
    g_signal_connect(target, "motion", G_CALLBACK(drag_over), surface);
    g_signal_connect(target, "leave", G_CALLBACK(drag_leave), surface);
    g_signal_connect(target, "drop", G_CALLBACK(drag_drop), surface);
    gtk_widget_add_controller(surface->area, GTK_EVENT_CONTROLLER(target));
    GtkEventController *focus = gtk_event_controller_focus_new();
    g_signal_connect(focus, "enter", G_CALLBACK(focus_enter), surface);
    g_signal_connect(focus, "leave", G_CALLBACK(focus_leave), surface);
    gtk_widget_add_controller(surface->area, focus);
    GtkEventController *wheel = gtk_event_controller_scroll_new(GTK_EVENT_CONTROLLER_SCROLL_BOTH_AXES);
    g_signal_connect(wheel, "scroll", G_CALLBACK(scroll), surface);
    gtk_widget_add_controller(surface->area, wheel);
    GtkGesture *zoom = gtk_gesture_zoom_new();
    g_signal_connect(zoom, "begin", G_CALLBACK(pinch_begin), surface);
    g_signal_connect(zoom, "scale-changed", G_CALLBACK(pinch_change), surface);
    gtk_widget_add_controller(surface->area, GTK_EVENT_CONTROLLER(zoom));
    g_signal_connect(surface->area, "render", G_CALLBACK(render), surface);
    g_signal_connect(surface->area, "unrealize", G_CALLBACK(unrealize), surface);
    surface->bootstrap_tick = gtk_widget_add_tick_callback(surface->area, bootstrap, surface, NULL);

    GtkWidget *content = gtk_window_get_child(window);
    if (GTK_IS_OVERLAY(content)) content = gtk_overlay_get_child(GTK_OVERLAY(content));
    if (GTK_IS_BOX(content)) gtk_box_append(GTK_BOX(content), surface->area);
    else gtk_window_set_child(window, surface->area);
    gtk_window_set_focus(window, surface->area);
    return surface;
}

// A file manager offers a GdkFileList. The toolkit's own drags are a different type, on
// a target of their own.
static gboolean files_dropped(GtkDropTarget *target, const GValue *value, double x, double y, gpointer data) {
    FluidUISurface *surface = data;
    GSList *files = gdk_file_list_get_files(g_value_get_boxed(value));
    int count = g_slist_length(files), i = 0;
    char **paths = g_new0(char *, count);
    for (GSList *file = files; file; file = file->next) {
        char *path = g_file_get_path(G_FILE(file->data));
        if (path) paths[i++] = path;
    }
    if (i) fluiduiFilesDropped(surface->handle, paths, i, x, y);
    while (i) g_free(paths[--i]);
    g_free(paths);
    g_slist_free(files);
    return TRUE;
}

void fluidui_surface_accept_files(FluidUISurface *surface) {
    GtkDropTarget *target = gtk_drop_target_new(GDK_TYPE_FILE_LIST, GDK_ACTION_COPY);
    g_signal_connect(target, "drop", G_CALLBACK(files_dropped), surface);
    gtk_widget_add_controller(surface->area, GTK_EVENT_CONTROLLER(target));
}

// A frameless window keeps GTK's client-side decorations, with an invisible title bar:
// the content is its own title bar, and GTK still rounds the corners (clipping the
// content to them), draws the shadow and
// gives the resize edges outside it. Maximised, tiled or full screen, GTK squares them.
void fluidui_window_round_frameless(GtkWindow *window) {
    static gboolean styled = FALSE;
    GdkDisplay *display = gdk_display_get_default();
    if (!styled && display) {
        // Every corner, a little rounder than most themes: above the user's own
        // stylesheet, which some desktops write to square a window's foot.
        GtkCssProvider *provider = gtk_css_provider_new();
        gtk_css_provider_load_from_string(provider, "window.fluidui-frameless.csd:not(.maximized):not(.fullscreen):not(.tiled):not(.tiled-top):not(.tiled-bottom):not(.tiled-left):not(.tiled-right) { border-radius: 8px; }");
        gtk_style_context_add_provider_for_display(display, GTK_STYLE_PROVIDER(provider), GTK_STYLE_PROVIDER_PRIORITY_USER + 1);
        g_object_unref(provider);
        styled = TRUE;
    }
    gtk_widget_remove_css_class(GTK_WIDGET(window), "wails-frameless");
    gtk_widget_add_css_class(GTK_WIDGET(window), "fluidui-frameless");
    GtkWidget *bar = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 0);
    gtk_widget_set_visible(bar, FALSE);
    gtk_window_set_titlebar(window, bar);
    gtk_window_set_decorated(window, TRUE);
}

void fluidui_surface_close(FluidUISurface *surface) {
    fluidui_surface_set_continuous(surface, 0);
    if (surface->bootstrap_tick) gtk_widget_remove_tick_callback(surface->area, surface->bootstrap_tick);

    g_signal_handlers_disconnect_by_data(surface->window, surface);
    g_signal_handlers_disconnect_by_data(surface->area, surface);
    GListModel *controllers = gtk_widget_observe_controllers(surface->area);
    for (guint i = 0; i < g_list_model_get_n_items(controllers); i++) {
        GObject *controller = g_list_model_get_item(controllers, i);
        if ((GObject *)active_drag_source == controller) active_drag_source = NULL;
        g_signal_handlers_disconnect_by_data(controller, surface);
        g_object_unref(controller);
    }
    g_object_unref(controllers);
    g_signal_handlers_disconnect_by_data(surface->ime, surface);
    gtk_im_context_set_client_widget(surface->ime, NULL);
    g_object_unref(surface->ime);
    g_free(surface->drag_token);
    g_free(surface);
}

FluidUISize fluidui_surface_size(FluidUISurface *surface) {
    GtkWidget *area = surface->area;
    return (FluidUISize){gtk_widget_get_width(area), gtk_widget_get_height(area),
                         gtk_widget_get_scale_factor(area)};
}

int fluidui_surface_mapped(FluidUISurface *surface) {
    return gtk_widget_get_mapped(surface->area);
}

void fluidui_surface_cursor(FluidUISurface *surface, const char *name) {
    gtk_widget_set_cursor_from_name(surface->area, name);
}

int fluidui_surface_uses_x11(FluidUISurface *surface) {
    GType x11 = g_type_from_name("GdkX11Display");
    return x11 && G_TYPE_CHECK_INSTANCE_TYPE(gtk_widget_get_display(surface->area), x11);
}

int fluidui_surface_uses_es(FluidUISurface *surface) {
    return gdk_gl_context_get_use_es(gtk_gl_area_get_context(GTK_GL_AREA(surface->area)));
}

int fluidui_on_main_context(void) { return g_main_context_is_owner(g_main_context_default()); }
unsigned int fluidui_keyval_lower(unsigned int keyval) { return gdk_keyval_to_lower(keyval); }

GtkWidget *fluidui_surface_widget(FluidUISurface *surface) { return surface->area; }
void fluidui_surface_make_current(FluidUISurface *surface) { gtk_gl_area_make_current(GTK_GL_AREA(surface->area)); }
void fluidui_surface_restore_framebuffer(FluidUISurface *surface) {
    gtk_gl_area_make_current(GTK_GL_AREA(surface->area));
    gtk_gl_area_attach_buffers(GTK_GL_AREA(surface->area));
}
const char *fluidui_surface_error(FluidUISurface *surface) {
    GError *error = gtk_gl_area_get_error(GTK_GL_AREA(surface->area));
    return error ? error->message : NULL;
}
static void *gl_symbol(const char *name) {
    static void *gl_library, *es_library;
    GdkGLContext *context = gdk_gl_context_get_current();
    gboolean use_es = context && gdk_gl_context_get_use_es(context);
    void **library = use_es ? &es_library : &gl_library;
    if (!*library) *library = dlopen(use_es ? "libGLESv2.so.2" : "libGL.so.1", RTLD_NOW | RTLD_LOCAL);
    return *library ? dlsym(*library, name) : NULL;
}
unsigned int fluidui_framebuffer(void) {
    void (*get_integer)(unsigned int, int *) = gl_symbol("glGetIntegerv");
    int framebuffer = -1;
    if (get_integer) get_integer(0x8CA6 /* GL_DRAW_FRAMEBUFFER_BINDING */, &framebuffer);
    return (unsigned int)framebuffer;
}
unsigned int fluidui_read_pixels(unsigned int framebuffer, int width, int height, void *pixels) {
    void (*read_pixels)(int,int,int,int,unsigned int,unsigned int,void *) = gl_symbol("glReadPixels");
    void (*get_integer)(unsigned int,int *) = gl_symbol("glGetIntegerv");
    void (*bind_framebuffer)(unsigned int,unsigned int) = gl_symbol("glBindFramebuffer");
    void (*bind_buffer)(unsigned int,unsigned int) = gl_symbol("glBindBuffer");
    void (*pixel_store)(unsigned int,int) = gl_symbol("glPixelStorei");
    unsigned int (*get_error)(void) = gl_symbol("glGetError");
    if (!read_pixels || !get_integer || !bind_framebuffer || !bind_buffer || !pixel_store || !get_error) return 0xffffffff;
    unsigned int error = get_error();
    if (error) return error;
    int read_fbo, pack_buffer, pack_alignment, pack_row_length, pack_skip_rows, pack_skip_pixels;
    get_integer(0x8CAA, &read_fbo);
    get_integer(0x88ED, &pack_buffer);
    get_integer(0x0D05, &pack_alignment);
    get_integer(0x0D02, &pack_row_length);
    get_integer(0x0D03, &pack_skip_rows);
    get_integer(0x0D04, &pack_skip_pixels);
    bind_framebuffer(0x8CA8, framebuffer); /* GL_READ_FRAMEBUFFER */
    bind_buffer(0x88EB, 0); /* GL_PIXEL_PACK_BUFFER */
    pixel_store(0x0D05, 1);
    pixel_store(0x0D02, 0);
    pixel_store(0x0D03, 0);
    pixel_store(0x0D04, 0);
    read_pixels(0, 0, width, height, 0x1908 /* RGBA */, 0x1401 /* UNSIGNED_BYTE */, pixels);
    error = get_error();
    bind_framebuffer(0x8CA8, read_fbo);
    bind_buffer(0x88EB, pack_buffer);
    pixel_store(0x0D05, pack_alignment);
    pixel_store(0x0D02, pack_row_length);
    pixel_store(0x0D03, pack_skip_rows);
    pixel_store(0x0D04, pack_skip_pixels);
    return error;
}
void fluidui_surface_caret(FluidUISurface *surface, int x, int y, int width, int height) {
    GdkRectangle rect = {x, y, width, height};
    gtk_im_context_set_cursor_location(surface->ime, &rect);
}
void fluidui_surface_reset_ime(FluidUISurface *surface) { gtk_im_context_reset(surface->ime); }

void fluidui_clipboard_write(FluidUISurface *surface, const char *text) { gdk_clipboard_set_text(gtk_widget_get_clipboard(surface->area), text); }

void fluidui_surface_request_frame(FluidUISurface *surface) { gtk_gl_area_queue_render(GTK_GL_AREA(surface->area)); }
