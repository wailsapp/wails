//go:build linux && cgo && !purego && !fluidui && !gtk3 && !android && !server && !gpuview
#include "embedded_webview_native.h"
#include <gtk/gtk.h>
#include <math.h>
#include <webkit/webkit.h>

// Empty overlay regions must pass pointer events through to the GPU surface.
typedef struct {
  GtkFixed parent;
} FluidUIBrowserLayer;
typedef struct {
  GtkFixedClass parent_class;
} FluidUIBrowserLayerClass;
G_DEFINE_TYPE(FluidUIBrowserLayer, fluidui_browser_layer, GTK_TYPE_FIXED)
static gboolean browser_layer_contains(GtkWidget *widget, double x, double y) {
  graphene_point_t point = GRAPHENE_POINT_INIT(x, y), local;
  for (GtkWidget *child = gtk_widget_get_first_child(widget); child;
       child = gtk_widget_get_next_sibling(child)) {
    if (gtk_widget_get_visible(child) &&
        gtk_widget_compute_point(widget, child, &point, &local) &&
        gtk_widget_contains(child, local.x, local.y))
      return TRUE;
  }
  return FALSE;
}
static void fluidui_browser_layer_class_init(FluidUIBrowserLayerClass *class) {
  GTK_WIDGET_CLASS(class)->contains = browser_layer_contains;
}
static void fluidui_browser_layer_init(FluidUIBrowserLayer *layer) {}

typedef struct {
  GtkWidget parent;
  WebKitWebView *browser;
  GtkFixed *fixed;
  GArray *clips;
  double radius;
  uintptr_t owner;
} FluidUIEmbeddedBrowser;
typedef struct {
  GtkWidgetClass parent_class;
} FluidUIEmbeddedBrowserClass;
G_DEFINE_TYPE(FluidUIEmbeddedBrowser, fluidui_embedded_browser, GTK_TYPE_WIDGET)
static void embedded_measure(GtkWidget *widget, GtkOrientation orientation,
                             int for_size, int *minimum, int *natural,
                             int *min_baseline, int *nat_baseline) {
  *minimum = 0;
  *natural = 0;
  *min_baseline = -1;
  *nat_baseline = -1;
}
static void embedded_allocate(GtkWidget *widget, int width, int height,
                              int baseline) {
  FluidUIEmbeddedBrowser *v = (void *)widget;
  gtk_widget_allocate(GTK_WIDGET(v->browser), width, height, -1, NULL);
  // WebKit's offscreen GtkTextView exists for IME only. It must not steal
  // pointer events at (0,0), which GTK picks before its parent's region test.
  for (GtkWidget *child = gtk_widget_get_first_child(GTK_WIDGET(v->browser));
       child; child = gtk_widget_get_next_sibling(child))
    if (GTK_IS_TEXT_VIEW(child))
      gtk_widget_set_can_target(child, FALSE);
}
static void embedded_snapshot(GtkWidget *widget, GtkSnapshot *snapshot) {
  FluidUIEmbeddedBrowser *v = (void *)widget;
  graphene_rect_t bounds = GRAPHENE_RECT_INIT(
      0, 0, gtk_widget_get_width(widget), gtk_widget_get_height(widget));
  GskRoundedRect round;
  gsk_rounded_rect_init_from_rect(&round, &bounds, v->radius);
  gtk_snapshot_push_rounded_clip(snapshot, &round);
  for (guint i = 0; i < v->clips->len; i++) {
    FluidUIWebRect r = g_array_index(v->clips, FluidUIWebRect, i);
    graphene_rect_t clip = GRAPHENE_RECT_INIT(r.x, r.y, r.width, r.height);
    gtk_snapshot_push_clip(snapshot, &clip);
    gtk_widget_snapshot_child(widget, GTK_WIDGET(v->browser), snapshot);
    gtk_snapshot_pop(snapshot);
  }
  gtk_snapshot_pop(snapshot);
}
static gboolean embedded_contains(GtkWidget *widget, double x, double y) {
  FluidUIEmbeddedBrowser *v = (void *)widget;
  graphene_rect_t bounds = GRAPHENE_RECT_INIT(
      0, 0, gtk_widget_get_width(widget), gtk_widget_get_height(widget));
  double width = bounds.size.width, height = bounds.size.height, r = v->radius;
  if (x < 0 || y < 0 || x >= width || y >= height)
    return FALSE;
  double cx = CLAMP(x, r, width - r), cy = CLAMP(y, r, height - r);
  if ((x - cx) * (x - cx) + (y - cy) * (y - cy) > r * r)
    return FALSE;
  for (guint i = 0; i < v->clips->len; i++) {
    FluidUIWebRect r = g_array_index(v->clips, FluidUIWebRect, i);
    if (x >= r.x && y >= r.y && x < r.x + r.width && y < r.y + r.height)
      return TRUE;
  }
  return FALSE;
}
// GTK picks descendant widgets before testing an ancestor's contains(). Put
// the region predicate on the WebKit event target itself as well.
typedef struct {
  WebKitWebView parent;
} FluidUIWebContent;
typedef struct {
  WebKitWebViewClass parent_class;
} FluidUIWebContentClass;
G_DEFINE_TYPE(FluidUIWebContent, fluidui_web_content, WEBKIT_TYPE_WEB_VIEW)
static gboolean web_content_contains(GtkWidget *widget, double x, double y) {
  GtkWidget *parent = gtk_widget_get_parent(widget);
  return parent && embedded_contains(parent, x, y);
}
static void fluidui_web_content_class_init(FluidUIWebContentClass *class) {
  GTK_WIDGET_CLASS(class)->contains = web_content_contains;
}
static void fluidui_web_content_init(FluidUIWebContent *content) {}
static void embedded_dispose(GObject *object) {
  FluidUIEmbeddedBrowser *v = (void *)object;
  if (v->browser) {
    gtk_widget_unparent(GTK_WIDGET(v->browser));
    v->browser = NULL;
  }
  g_clear_pointer(&v->clips, g_array_unref);
  G_OBJECT_CLASS(fluidui_embedded_browser_parent_class)->dispose(object);
}
static void
fluidui_embedded_browser_class_init(FluidUIEmbeddedBrowserClass *class) {
  GtkWidgetClass *widget = GTK_WIDGET_CLASS(class);
  widget->measure = embedded_measure;
  widget->size_allocate = embedded_allocate;
  widget->snapshot = embedded_snapshot;
  widget->contains = embedded_contains;
  G_OBJECT_CLASS(class)->dispose = embedded_dispose;
}
static void fluidui_embedded_browser_init(FluidUIEmbeddedBrowser *v) {
  v->clips = g_array_new(FALSE, FALSE, sizeof(FluidUIWebRect));
  gtk_widget_set_overflow(GTK_WIDGET(v), GTK_OVERFLOW_HIDDEN);
}
static gboolean embedded_policy(WebKitWebView *browser,
                                WebKitPolicyDecision *decision,
                                WebKitPolicyDecisionType type,
                                FluidUIEmbeddedBrowser *v) {
  gboolean allowed = FALSE;
  if (type == WEBKIT_POLICY_DECISION_TYPE_NAVIGATION_ACTION) {
    WebKitNavigationAction *action =
        webkit_navigation_policy_decision_get_navigation_action(
            WEBKIT_NAVIGATION_POLICY_DECISION(decision));
    WebKitURIRequest *request = webkit_navigation_action_get_request(action);
    allowed = v->owner &&
              fluiduiWebNavigation(v->owner,
                                  (char *)webkit_uri_request_get_uri(request));
  } else if (type == WEBKIT_POLICY_DECISION_TYPE_RESPONSE)
    allowed = webkit_response_policy_decision_is_mime_type_supported(
        WEBKIT_RESPONSE_POLICY_DECISION(decision));
  if (allowed)
    webkit_policy_decision_use(decision);
  else
    webkit_policy_decision_ignore(decision);
  return TRUE;
}
static gboolean embedded_permission(WebKitWebView *browser,
                                    WebKitPermissionRequest *request,
                                    gpointer data) {
  webkit_permission_request_deny(request);
  return TRUE;
}
static gboolean embedded_filechooser(WebKitWebView *browser,
                                     WebKitFileChooserRequest *request,
                                     gpointer data) {
  webkit_file_chooser_request_cancel(request);
  return TRUE;
}
static gboolean embedded_dialog(WebKitWebView *browser,
                                WebKitScriptDialog *dialog, gpointer data) {
  return TRUE;
}
static gboolean embedded_context(WebKitWebView *browser,
                                 WebKitContextMenu *menu,
                                 WebKitHitTestResult *hit, gpointer data) {
  return TRUE;
}
static void embedded_download(WebKitNetworkSession *session,
                              WebKitDownload *download, gpointer data) {
  webkit_download_cancel(download);
}
static void embedded_load(WebKitWebView *browser, WebKitLoadEvent event,
                          FluidUIEmbeddedBrowser *v) {
  if (event == WEBKIT_LOAD_FINISHED && v->owner)
    fluiduiWebLoaded(v->owner, NULL);
}
static gboolean embedded_failure(WebKitWebView *browser, WebKitLoadEvent event,
                                 char *uri, GError *error,
                                 FluidUIEmbeddedBrowser *v) {
  if (v->owner && !g_error_matches(error, WEBKIT_NETWORK_ERROR,
                                   WEBKIT_NETWORK_ERROR_CANCELLED))
    fluiduiWebLoaded(v->owner, error->message);
  return TRUE;
}
void fluidui_web_prepare(void *window) {
  GtkWindow *parent = GTK_WINDOW(window);
  GtkWidget *root = gtk_window_get_child(parent);
  GtkWidget *fixed =
      g_object_get_data(G_OBJECT(parent), "fluidui-embedded-web-fixed");
  if (!fixed) {
    GtkWidget *overlay = gtk_overlay_new();
    g_object_ref(root);
    gtk_window_set_child(parent, NULL);
    gtk_overlay_set_child(GTK_OVERLAY(overlay), root);
    g_object_unref(root);
    gtk_window_set_child(parent, overlay);
    fixed = g_object_new(fluidui_browser_layer_get_type(), NULL);
    gtk_widget_set_hexpand(fixed, TRUE);
    gtk_widget_set_vexpand(fixed, TRUE);
    gtk_overlay_add_overlay(GTK_OVERLAY(overlay), fixed);
    gtk_overlay_set_measure_overlay(GTK_OVERLAY(overlay), fixed, FALSE);
    g_object_set_data(G_OBJECT(parent), "fluidui-embedded-web-fixed", fixed);
  }
}
void *fluidui_web_new(void *window, uintptr_t owner, int javascript) {
  GtkWidget *fixed =
      g_object_get_data(G_OBJECT(window), "fluidui-embedded-web-fixed");
  if (!fixed)
    return NULL;
  FluidUIEmbeddedBrowser *v =
      g_object_new(fluidui_embedded_browser_get_type(), NULL);
  v->owner = owner;
  v->fixed = GTK_FIXED(fixed);
  WebKitNetworkSession *session = webkit_network_session_new_ephemeral();
  g_signal_connect(session, "download-started", G_CALLBACK(embedded_download),
                   NULL);
  WebKitSettings *settings = webkit_settings_new();
  webkit_settings_set_enable_javascript(settings, javascript != 0);
  webkit_settings_set_javascript_can_open_windows_automatically(settings,
                                                                FALSE);
  webkit_settings_set_enable_developer_extras(settings, FALSE);
  v->browser = g_object_new(fluidui_web_content_get_type(), "network-session",
                            session, "settings", settings, NULL);
  g_object_unref(session);
  g_object_unref(settings);
  gtk_widget_set_parent(GTK_WIDGET(v->browser), GTK_WIDGET(v));
  g_signal_connect(v->browser, "decide-policy", G_CALLBACK(embedded_policy), v);
  g_signal_connect(v->browser, "permission-request",
                   G_CALLBACK(embedded_permission), NULL);
  g_signal_connect(v->browser, "run-file-chooser",
                   G_CALLBACK(embedded_filechooser), NULL);
  g_signal_connect(v->browser, "script-dialog", G_CALLBACK(embedded_dialog),
                   NULL);
  g_signal_connect(v->browser, "context-menu", G_CALLBACK(embedded_context),
                   NULL);
  g_signal_connect(v->browser, "load-changed", G_CALLBACK(embedded_load), v);
  g_signal_connect(v->browser, "load-failed", G_CALLBACK(embedded_failure), v);
  gtk_fixed_put(v->fixed, GTK_WIDGET(v), 0, 0);
  gtk_widget_set_visible(GTK_WIDGET(v), FALSE);
  return v;
}
void fluidui_web_layout(void *view, FluidUIWebRect bounds, FluidUIWebRect *clips,
                       int count, double radius) {
  FluidUIEmbeddedBrowser *v = view;
  g_array_set_size(v->clips, 0);
  if (count > 0)
    g_array_append_vals(v->clips, clips, count);
  v->radius = MAX(0, MIN(radius, MIN(bounds.width, bounds.height) / 2.0));
  gtk_fixed_move(v->fixed, GTK_WIDGET(v), bounds.x, bounds.y);
  gtk_widget_set_size_request(GTK_WIDGET(v), MAX(0, bounds.width),
                              MAX(0, bounds.height));
  gtk_widget_set_visible(GTK_WIDGET(v),
                         count > 0 && bounds.width > 0 && bounds.height > 0);
  gtk_widget_queue_draw(GTK_WIDGET(v));
}
void fluidui_web_navigate(void *view, const char *url) {
  webkit_web_view_load_uri(((FluidUIEmbeddedBrowser *)view)->browser, url);
}
void fluidui_web_html(void *view, const char *html) {
  webkit_web_view_load_html(((FluidUIEmbeddedBrowser *)view)->browser, html,
                            "about:blank");
}
void fluidui_web_focus(void *view) {
  FluidUIEmbeddedBrowser *v = view;
  if (gtk_widget_get_visible(GTK_WIDGET(v)))
    gtk_widget_grab_focus(GTK_WIDGET(v->browser));
}
static void embedded_evaluated(GObject *object, GAsyncResult *result,
                               gpointer data) {
  GError *error = NULL;
  JSCValue *value = webkit_web_view_evaluate_javascript_finish(
      WEBKIT_WEB_VIEW(object), result, &error);
  char *json = value ? jsc_value_to_json(value, 0) : NULL;
  fluiduiWebEvaluated((uintptr_t)data, json ? json : "null",
                     error ? error->message : NULL);
  g_free(json);
  g_clear_object(&value);
  g_clear_error(&error);
}
void fluidui_web_evaluate(void *view, const char *script, uintptr_t request) {
  webkit_web_view_evaluate_javascript(((FluidUIEmbeddedBrowser *)view)->browser,
                                      script, -1, NULL, NULL, NULL,
                                      embedded_evaluated, (gpointer)request);
}
void fluidui_web_close(void *view) {
  FluidUIEmbeddedBrowser *v = view;
  v->owner = 0;
  g_signal_handlers_disconnect_by_data(v->browser, v);
  webkit_web_view_stop_loading(v->browser);
  gtk_fixed_remove(v->fixed, GTK_WIDGET(v));
}
