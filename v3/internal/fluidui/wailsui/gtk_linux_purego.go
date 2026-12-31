//go:build linux && (purego || fluidui) && !gtk3 && !android && !server

package wailsui

// The GTK4 calls of the host with no cgo. The libraries are the ones pkg/application
// has opened, and the conventions are its conventions: a C pointer is a uintptr, a
// gboolean an int32, a GType a uint64, and a string result that must be freed is a
// uintptr for takeString. Nothing here was compiled against a header, so a signature
// is only as right as it was typed: check a new one against the GTK headers.

import (
	"fmt"
	"strings"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/wailsapp/wails/v3/internal/gtk4lib"
)

var (
	libGLib, libGObject, libGio, libGtk uintptr

	g_free                               func(uintptr)
	g_malloc0                            func(uint64) uintptr
	g_strdup                             func(string) uintptr
	g_strsplit                           func(string, string, int32) uintptr
	g_strfreev                           func(uintptr)
	g_error_free                         func(uintptr)
	g_slist_free                         func(uintptr)
	g_bytes_new                          func(unsafe.Pointer, uint64) uintptr
	g_bytes_unref                        func(uintptr)
	g_bytes_get_data                     func(uintptr, *uint64) uintptr
	g_idle_add_full                      func(int32, uintptr, uintptr, uintptr) uint32
	g_timeout_add                        func(uint32, uintptr, uintptr) uint32
	g_source_remove                      func(uint32) int32
	g_main_context_default               func() uintptr
	g_main_context_is_owner              func(uintptr) int32
	g_main_context_iteration             func(uintptr, int32) int32
	pango_attr_list_unref                func(uintptr)
	g_object_ref                         func(uintptr) uintptr
	g_object_unref                       func(uintptr)
	g_signal_connect_data                func(uintptr, string, uintptr, uintptr, uintptr, int32) uint64
	g_signal_handlers_disconnect_matched func(uintptr, uint32, uint32, uint32, uintptr, uintptr, uintptr) uint32
	g_type_from_name                     func(string) uint64
	g_type_check_instance_is_a           func(uintptr, uint64) int32
	g_type_check_value_holds             func(uintptr, uint64) int32
	g_boxed_type_register_static         func(string, uintptr, uintptr) uint64
	g_value_init                         func(*gValue, uint64) uintptr
	g_value_set_boxed                    func(*gValue, uintptr)
	g_value_get_boxed                    func(uintptr) uintptr
	g_value_unset                        func(*gValue)
	g_value_get_int                      func(*gValue) int32
	g_object_get_property                func(uintptr, string, *gValue)
	gtk_settings_get_default             func() uintptr
	g_list_model_get_n_items             func(uintptr) uint32
	g_list_model_get_item                func(uintptr, uint32) uintptr
	g_file_get_path                      func(uintptr) uintptr
	g_cancellable_new                    func() uintptr
	g_cancellable_cancel                 func(uintptr)
	g_input_stream_read_bytes_async      func(uintptr, uint64, int32, uintptr, uintptr, uintptr)
	g_input_stream_read_bytes_finish     func(uintptr, uintptr, *uintptr) uintptr

	gtk_get_major_version func() uint32
	gtk_get_minor_version func() uint32

	gtk_gl_area_new                    func() uintptr
	gtk_gl_area_get_type               func() uint64
	gtk_gl_area_set_required_version   func(uintptr, int32, int32)
	gtk_gl_area_set_allowed_apis       func(uintptr, uint32)
	gtk_gl_area_set_has_depth_buffer   func(uintptr, int32)
	gtk_gl_area_set_has_stencil_buffer func(uintptr, int32)
	gtk_gl_area_get_error              func(uintptr) uintptr
	gtk_gl_area_set_error              func(uintptr, uintptr)
	gtk_gl_area_queue_render           func(uintptr)
	gtk_gl_area_make_current           func(uintptr)
	gtk_gl_area_attach_buffers         func(uintptr)
	gtk_gl_area_get_context            func(uintptr) uintptr

	gdk_display_create_gl_context       func(uintptr, *uintptr) uintptr
	gdk_gl_context_set_required_version func(uintptr, int32, int32)
	gdk_gl_context_set_allowed_apis     func(uintptr, uint32)
	gdk_gl_context_realize              func(uintptr, *uintptr) int32
	gdk_gl_context_get_current          func() uintptr
	gdk_gl_context_get_use_es           func(uintptr) int32
	gdk_gl_context_make_current         func(uintptr)
	gdk_gl_context_clear_current        func()

	gtk_widget_get_display                     func(uintptr) uintptr
	gtk_widget_add_tick_callback               func(uintptr, uintptr, uintptr, uintptr) uint32
	gtk_widget_remove_tick_callback            func(uintptr, uint32)
	gtk_widget_get_root                        func(uintptr) uintptr
	gtk_widget_get_width                       func(uintptr) int32
	gtk_widget_get_height                      func(uintptr) int32
	gtk_widget_get_scale_factor                func(uintptr) int32
	gtk_widget_get_mapped                      func(uintptr) int32
	gtk_widget_get_visible                     func(uintptr) int32
	gtk_widget_grab_focus                      func(uintptr) int32
	gtk_widget_set_hexpand                     func(uintptr, int32)
	gtk_widget_set_vexpand                     func(uintptr, int32)
	gtk_widget_set_focusable                   func(uintptr, int32)
	gtk_widget_set_focus_on_click              func(uintptr, int32)
	gtk_widget_set_name                        func(uintptr, string)
	gtk_widget_add_controller                  func(uintptr, uintptr)
	gtk_widget_observe_controllers             func(uintptr) uintptr
	gtk_widget_set_cursor_from_name            func(uintptr, string)
	gtk_widget_get_clipboard                   func(uintptr) uintptr
	gtk_widget_set_margin_start                func(uintptr, int32)
	gtk_widget_set_margin_end                  func(uintptr, int32)
	gtk_widget_set_margin_top                  func(uintptr, int32)
	gtk_widget_set_margin_bottom               func(uintptr, int32)
	gtk_widget_add_css_class                   func(uintptr, string)
	gtk_widget_remove_css_class                func(uintptr, string)
	gtk_widget_set_visible                     func(uintptr, int32)
	gtk_box_new                                func(int32, int32) uintptr
	gtk_window_set_titlebar                    func(uintptr, uintptr)
	gtk_window_set_decorated                   func(uintptr, int32)
	gtk_css_provider_new                       func() uintptr
	gtk_css_provider_load_from_string          func(uintptr, string)
	gtk_style_context_add_provider_for_display func(uintptr, uintptr, uint32)
	gdk_display_get_default                    func() uintptr
	gtk_widget_set_state_flags                 func(uintptr, uint32, int32)
	gtk_widget_unset_state_flags               func(uintptr, uint32)
	gtk_drag_check_threshold                   func(uintptr, int32, int32, int32, int32) int32

	gtk_window_get_type       func() uint64
	gtk_window_get_resizable  func(uintptr) int32
	gtk_window_is_maximized   func(uintptr) int32
	gtk_window_maximize       func(uintptr)
	gtk_window_unmaximize     func(uintptr)
	gtk_window_is_active      func(uintptr) int32
	gtk_window_get_child      func(uintptr) uintptr
	gtk_window_set_child      func(uintptr, uintptr)
	gtk_window_set_focus      func(uintptr, uintptr)
	gtk_overlay_get_type      func() uint64
	gtk_overlay_get_child     func(uintptr) uintptr
	gtk_box_get_type          func() uint64
	gtk_box_append            func(uintptr, uintptr)
	gtk_label_new             func(string) uintptr
	gtk_frame_new             func(uintptr) uintptr
	gtk_frame_set_child       func(uintptr, uintptr)
	gtk_native_get_surface    func(uintptr) uintptr
	gdk_toplevel_get_type     func() uint64
	gdk_toplevel_begin_move   func(uintptr, uintptr, int32, float64, float64, uint32)
	gdk_toplevel_begin_resize func(uintptr, int32, uintptr, int32, float64, float64, uint32)

	gtk_event_controller_get_current_event        func(uintptr) uintptr
	gtk_event_controller_get_current_event_state  func(uintptr) uint32
	gtk_event_controller_get_current_event_device func(uintptr) uintptr
	gtk_event_controller_get_current_event_time   func(uintptr) uint32
	gtk_event_controller_set_propagation_phase    func(uintptr, int32)
	gtk_event_controller_key_new                  func() uintptr
	gtk_event_controller_motion_new               func() uintptr
	gtk_event_controller_focus_new                func() uintptr
	gtk_event_controller_scroll_new               func(uint32) uintptr
	gtk_event_controller_scroll_get_unit          func(uintptr) int32
	gtk_gesture_click_new                         func() uintptr
	gtk_gesture_zoom_new                          func() uintptr
	gtk_gesture_single_set_button                 func(uintptr, uint32)
	gtk_gesture_single_get_current_button         func(uintptr) uint32
	gtk_gesture_set_state                         func(uintptr, int32) int32
	gdk_event_get_position                        func(uintptr, *float64, *float64) int32
	gdk_event_get_device                          func(uintptr) uintptr
	gdk_event_get_time                            func(uintptr) uint32
	gdk_keyval_to_lower                           func(uint32) uint32
	gdk_display_translate_key                     func(uintptr, uint32, uint32, int32, *uint32, *int32, *int32, *uint32) int32
	gtk_event_controller_key_get_group            func(uintptr) uint32

	gtk_im_multicontext_new            func() uintptr
	gtk_im_context_set_client_widget   func(uintptr, uintptr)
	gtk_im_context_set_use_preedit     func(uintptr, int32)
	gtk_im_context_get_preedit_string  func(uintptr, *uintptr, *uintptr, *int32)
	gtk_im_context_focus_in            func(uintptr)
	gtk_im_context_focus_out           func(uintptr)
	gtk_im_context_reset               func(uintptr)
	gtk_im_context_filter_keypress     func(uintptr, uintptr) int32
	gtk_im_context_set_cursor_location func(uintptr, *gdkRectangle)

	gtk_drag_source_new              func() uintptr
	gtk_drag_source_set_actions      func(uintptr, uint32)
	gtk_drag_source_drag_cancel      func(uintptr)
	gtk_drag_icon_get_for_drag       func(uintptr) uintptr
	gtk_drag_icon_set_child          func(uintptr, uintptr)
	gdk_drag_set_hotspot             func(uintptr, int32, int32)
	gtk_drop_target_new              func(uint64, uint32) uintptr
	gtk_drop_target_set_preload      func(uintptr, int32)
	gtk_drop_target_get_value        func(uintptr) uintptr
	gtk_drop_target_get_current_drop func(uintptr) uintptr
	gdk_drop_status                  func(uintptr, uint32, uint32)
	gdk_file_list_get_type           func() uint64
	gdk_file_list_get_files          func(uintptr) uintptr

	gdk_content_provider_new_for_value func(*gValue) uintptr
	gdk_content_provider_new_for_bytes func(string, uintptr) uintptr
	gdk_content_provider_new_union     func(unsafe.Pointer, uint64) uintptr
	gdk_clipboard_set_text             func(uintptr, string)
	gdk_clipboard_set_content          func(uintptr, uintptr) int32
	gdk_clipboard_read_text_async      func(uintptr, uintptr, uintptr, uintptr)
	gdk_clipboard_read_text_finish     func(uintptr, uintptr, *uintptr) uintptr
	gdk_clipboard_read_async           func(uintptr, uintptr, int32, uintptr, uintptr, uintptr)
	gdk_clipboard_read_finish          func(uintptr, uintptr, *uintptr, *uintptr) uintptr
)

// Values from the GTK4, GDK and GLib headers, which a build with no cgo cannot include.
const (
	gSignalMatchData  = 1 << 4 // G_SIGNAL_MATCH_DATA
	gPriorityDefault  = 0
	gPriorityHighIdle = 100

	gdkGLAPIGL   = 1 << 0 // GdkGLAPI
	gdkGLAPIGLES = 1 << 1

	gdkButton1Mask = 1 << 8 // GdkModifierType
	gdkKeyEscape   = 0xff1b

	gdkActionCopy = 1 << 0 // GdkDragAction
	gdkActionMove = 1 << 1

	gdkDragCancelNoTarget = 0 // GdkDragCancelReason
	gdkScrollUnitSurface  = 1 // GdkScrollUnit

	// GdkSurfaceEdge
	gdkEdgeNorthWest = 0
	gdkEdgeNorth     = 1
	gdkEdgeNorthEast = 2
	gdkEdgeWest      = 3
	gdkEdgeEast      = 4
	gdkEdgeSouthWest = 5
	gdkEdgeSouth     = 6
	gdkEdgeSouthEast = 7

	gtkPhaseCapture                  = 1       // GtkPropagationPhase
	gtkEventSequenceClaimed          = 1       // GtkEventSequenceState
	gtkEventControllerScrollBothAxes = 3       // GtkEventControllerScrollFlags
	gtkStateFlagDropActive           = 1 << 12 // GtkStateFlags
)

// gValue mirrors GValue: a GType and two words of payload.
type gValue struct {
	gtype uint64
	data  [2]uint64
}

// GdkRectangle
type gdkRectangle struct{ x, y, width, height int32 }

// hostAvailable opens GTK and binds every call the host makes, once. A build with no
// cgo has no headers to refuse an old GTK at compile time, so the check is here.
var hostAvailable = sync.OnceValue(func() error {
	var missing []string
	open := func(handle *uintptr, library gtk4lib.Library) {
		var errs []string
		if *handle, errs = library.Open(); *handle == 0 {
			missing = append(missing, fmt.Sprintf("%s (%s)", library.Names[0], strings.Join(errs, "; ")))
		}
	}
	open(&libGLib, gtk4lib.GLib)
	open(&libGObject, gtk4lib.GObject)
	open(&libGio, gtk4lib.Gio)
	open(&libGtk, gtk4lib.Gtk)
	if len(missing) > 0 {
		return fmt.Errorf("the fluidui native host cannot load GTK4: %s", strings.Join(missing, ", "))
	}
	for _, binding := range hostBindings() {
		symbol, err := purego.Dlsym(*binding.library, binding.name)
		if err != nil || symbol == 0 {
			missing = append(missing, binding.name)
			continue
		}
		purego.RegisterFunc(binding.function, symbol)
	}
	if len(missing) > 0 {
		return fmt.Errorf("the fluidui native host requires GTK 4.12 or newer; the installed libraries lack %s", strings.Join(missing, ", "))
	}
	if major, minor := gtk_get_major_version(), gtk_get_minor_version(); major != 4 || minor < 12 {
		return fmt.Errorf("the fluidui native host requires GTK 4.12 or newer; this is GTK %d.%d", major, minor)
	}
	return nil
})

type hostBinding struct {
	function any
	library  *uintptr
	name     string
}

func hostBindings() []hostBinding {
	glib, gobject, gio, gtk := &libGLib, &libGObject, &libGio, &libGtk
	return []hostBinding{
		{&g_free, glib, "g_free"}, {&g_malloc0, glib, "g_malloc0"}, {&g_strdup, glib, "g_strdup"},
		{&g_strsplit, glib, "g_strsplit"}, {&g_strfreev, glib, "g_strfreev"}, {&g_error_free, glib, "g_error_free"},
		{&g_slist_free, glib, "g_slist_free"}, {&g_bytes_new, glib, "g_bytes_new"}, {&g_bytes_unref, glib, "g_bytes_unref"},
		{&g_bytes_get_data, glib, "g_bytes_get_data"}, {&g_idle_add_full, glib, "g_idle_add_full"},
		{&g_timeout_add, glib, "g_timeout_add"}, {&g_source_remove, glib, "g_source_remove"},
		{&g_main_context_default, glib, "g_main_context_default"}, {&g_main_context_is_owner, glib, "g_main_context_is_owner"},
		{&g_main_context_iteration, glib, "g_main_context_iteration"},
		// Pango is one of GTK's own libraries, so GTK's handle finds it.
		{&pango_attr_list_unref, gtk, "pango_attr_list_unref"},
		{&g_object_ref, gobject, "g_object_ref"}, {&g_object_unref, gobject, "g_object_unref"},
		{&g_signal_connect_data, gobject, "g_signal_connect_data"},
		{&g_signal_handlers_disconnect_matched, gobject, "g_signal_handlers_disconnect_matched"},
		{&g_type_from_name, gobject, "g_type_from_name"}, {&g_type_check_instance_is_a, gobject, "g_type_check_instance_is_a"},
		{&g_type_check_value_holds, gobject, "g_type_check_value_holds"},
		{&g_boxed_type_register_static, gobject, "g_boxed_type_register_static"},
		{&g_value_init, gobject, "g_value_init"}, {&g_value_set_boxed, gobject, "g_value_set_boxed"},
		{&g_value_get_boxed, gobject, "g_value_get_boxed"}, {&g_value_unset, gobject, "g_value_unset"},
		{&g_value_get_int, gobject, "g_value_get_int"}, {&g_object_get_property, gobject, "g_object_get_property"},
		{&gtk_settings_get_default, gtk, "gtk_settings_get_default"},
		{&g_list_model_get_n_items, gio, "g_list_model_get_n_items"}, {&g_list_model_get_item, gio, "g_list_model_get_item"},
		{&g_file_get_path, gio, "g_file_get_path"}, {&g_cancellable_new, gio, "g_cancellable_new"},
		{&g_cancellable_cancel, gio, "g_cancellable_cancel"},
		{&g_input_stream_read_bytes_async, gio, "g_input_stream_read_bytes_async"},
		{&g_input_stream_read_bytes_finish, gio, "g_input_stream_read_bytes_finish"},

		{&gtk_get_major_version, gtk, "gtk_get_major_version"}, {&gtk_get_minor_version, gtk, "gtk_get_minor_version"},
		{&gtk_gl_area_new, gtk, "gtk_gl_area_new"}, {&gtk_gl_area_get_type, gtk, "gtk_gl_area_get_type"},
		{&gtk_gl_area_set_required_version, gtk, "gtk_gl_area_set_required_version"},
		{&gtk_gl_area_set_allowed_apis, gtk, "gtk_gl_area_set_allowed_apis"},
		{&gtk_gl_area_set_has_depth_buffer, gtk, "gtk_gl_area_set_has_depth_buffer"},
		{&gtk_gl_area_set_has_stencil_buffer, gtk, "gtk_gl_area_set_has_stencil_buffer"},
		{&gtk_gl_area_get_error, gtk, "gtk_gl_area_get_error"}, {&gtk_gl_area_set_error, gtk, "gtk_gl_area_set_error"},
		{&gtk_gl_area_queue_render, gtk, "gtk_gl_area_queue_render"}, {&gtk_gl_area_make_current, gtk, "gtk_gl_area_make_current"},
		{&gtk_gl_area_attach_buffers, gtk, "gtk_gl_area_attach_buffers"}, {&gtk_gl_area_get_context, gtk, "gtk_gl_area_get_context"},
		{&gdk_display_create_gl_context, gtk, "gdk_display_create_gl_context"},
		{&gdk_gl_context_set_required_version, gtk, "gdk_gl_context_set_required_version"},
		{&gdk_gl_context_set_allowed_apis, gtk, "gdk_gl_context_set_allowed_apis"},
		{&gdk_gl_context_realize, gtk, "gdk_gl_context_realize"}, {&gdk_gl_context_get_current, gtk, "gdk_gl_context_get_current"},
		{&gdk_gl_context_get_use_es, gtk, "gdk_gl_context_get_use_es"}, {&gdk_gl_context_make_current, gtk, "gdk_gl_context_make_current"},
		{&gdk_gl_context_clear_current, gtk, "gdk_gl_context_clear_current"},

		{&gtk_widget_get_display, gtk, "gtk_widget_get_display"}, {&gtk_widget_add_tick_callback, gtk, "gtk_widget_add_tick_callback"},
		{&gtk_widget_remove_tick_callback, gtk, "gtk_widget_remove_tick_callback"}, {&gtk_widget_get_root, gtk, "gtk_widget_get_root"},
		{&gtk_widget_get_width, gtk, "gtk_widget_get_width"}, {&gtk_widget_get_height, gtk, "gtk_widget_get_height"},
		{&gtk_widget_get_scale_factor, gtk, "gtk_widget_get_scale_factor"}, {&gtk_widget_get_mapped, gtk, "gtk_widget_get_mapped"},
		{&gtk_widget_get_visible, gtk, "gtk_widget_get_visible"}, {&gtk_widget_grab_focus, gtk, "gtk_widget_grab_focus"},
		{&gtk_widget_set_hexpand, gtk, "gtk_widget_set_hexpand"}, {&gtk_widget_set_vexpand, gtk, "gtk_widget_set_vexpand"},
		{&gtk_widget_set_focusable, gtk, "gtk_widget_set_focusable"}, {&gtk_widget_set_focus_on_click, gtk, "gtk_widget_set_focus_on_click"},
		{&gtk_widget_set_name, gtk, "gtk_widget_set_name"}, {&gtk_widget_add_controller, gtk, "gtk_widget_add_controller"},
		{&gtk_widget_observe_controllers, gtk, "gtk_widget_observe_controllers"},
		{&gtk_widget_set_cursor_from_name, gtk, "gtk_widget_set_cursor_from_name"}, {&gtk_widget_get_clipboard, gtk, "gtk_widget_get_clipboard"},
		{&gtk_widget_set_margin_start, gtk, "gtk_widget_set_margin_start"}, {&gtk_widget_set_margin_end, gtk, "gtk_widget_set_margin_end"},
		{&gtk_widget_set_margin_top, gtk, "gtk_widget_set_margin_top"}, {&gtk_widget_set_margin_bottom, gtk, "gtk_widget_set_margin_bottom"},
		{&gtk_widget_add_css_class, gtk, "gtk_widget_add_css_class"}, {&gtk_widget_remove_css_class, gtk, "gtk_widget_remove_css_class"},
		{&gtk_widget_set_visible, gtk, "gtk_widget_set_visible"}, {&gtk_box_new, gtk, "gtk_box_new"},
		{&gtk_window_set_titlebar, gtk, "gtk_window_set_titlebar"}, {&gtk_window_set_decorated, gtk, "gtk_window_set_decorated"},
		{&gtk_css_provider_new, gtk, "gtk_css_provider_new"}, {&gtk_css_provider_load_from_string, gtk, "gtk_css_provider_load_from_string"},
		{&gtk_style_context_add_provider_for_display, gtk, "gtk_style_context_add_provider_for_display"}, {&gdk_display_get_default, gtk, "gdk_display_get_default"}, {&gtk_widget_set_state_flags, gtk, "gtk_widget_set_state_flags"},
		{&gtk_widget_unset_state_flags, gtk, "gtk_widget_unset_state_flags"}, {&gtk_drag_check_threshold, gtk, "gtk_drag_check_threshold"},

		{&gtk_window_get_type, gtk, "gtk_window_get_type"}, {&gtk_window_get_resizable, gtk, "gtk_window_get_resizable"},
		{&gtk_window_is_maximized, gtk, "gtk_window_is_maximized"}, {&gtk_window_maximize, gtk, "gtk_window_maximize"},
		{&gtk_window_unmaximize, gtk, "gtk_window_unmaximize"}, {&gtk_window_is_active, gtk, "gtk_window_is_active"},
		{&gtk_window_get_child, gtk, "gtk_window_get_child"}, {&gtk_window_set_child, gtk, "gtk_window_set_child"},
		{&gtk_window_set_focus, gtk, "gtk_window_set_focus"}, {&gtk_overlay_get_type, gtk, "gtk_overlay_get_type"},
		{&gtk_overlay_get_child, gtk, "gtk_overlay_get_child"}, {&gtk_box_get_type, gtk, "gtk_box_get_type"},
		{&gtk_box_append, gtk, "gtk_box_append"}, {&gtk_label_new, gtk, "gtk_label_new"}, {&gtk_frame_new, gtk, "gtk_frame_new"},
		{&gtk_frame_set_child, gtk, "gtk_frame_set_child"}, {&gtk_native_get_surface, gtk, "gtk_native_get_surface"},
		{&gdk_toplevel_get_type, gtk, "gdk_toplevel_get_type"}, {&gdk_toplevel_begin_move, gtk, "gdk_toplevel_begin_move"},
		{&gdk_toplevel_begin_resize, gtk, "gdk_toplevel_begin_resize"},

		{&gtk_event_controller_get_current_event, gtk, "gtk_event_controller_get_current_event"},
		{&gtk_event_controller_get_current_event_state, gtk, "gtk_event_controller_get_current_event_state"},
		{&gtk_event_controller_get_current_event_device, gtk, "gtk_event_controller_get_current_event_device"},
		{&gtk_event_controller_get_current_event_time, gtk, "gtk_event_controller_get_current_event_time"},
		{&gtk_event_controller_set_propagation_phase, gtk, "gtk_event_controller_set_propagation_phase"},
		{&gtk_event_controller_key_new, gtk, "gtk_event_controller_key_new"},
		{&gtk_event_controller_motion_new, gtk, "gtk_event_controller_motion_new"},
		{&gtk_event_controller_focus_new, gtk, "gtk_event_controller_focus_new"},
		{&gtk_event_controller_scroll_new, gtk, "gtk_event_controller_scroll_new"},
		{&gtk_event_controller_scroll_get_unit, gtk, "gtk_event_controller_scroll_get_unit"},
		{&gtk_gesture_click_new, gtk, "gtk_gesture_click_new"}, {&gtk_gesture_zoom_new, gtk, "gtk_gesture_zoom_new"},
		{&gtk_gesture_single_set_button, gtk, "gtk_gesture_single_set_button"},
		{&gtk_gesture_single_get_current_button, gtk, "gtk_gesture_single_get_current_button"},
		{&gtk_gesture_set_state, gtk, "gtk_gesture_set_state"}, {&gdk_event_get_position, gtk, "gdk_event_get_position"},
		{&gdk_event_get_device, gtk, "gdk_event_get_device"}, {&gdk_event_get_time, gtk, "gdk_event_get_time"},
		{&gdk_keyval_to_lower, gtk, "gdk_keyval_to_lower"},
		{&gdk_display_translate_key, gtk, "gdk_display_translate_key"},
		{&gtk_event_controller_key_get_group, gtk, "gtk_event_controller_key_get_group"},

		{&gtk_im_multicontext_new, gtk, "gtk_im_multicontext_new"},
		{&gtk_im_context_set_client_widget, gtk, "gtk_im_context_set_client_widget"},
		{&gtk_im_context_set_use_preedit, gtk, "gtk_im_context_set_use_preedit"},
		{&gtk_im_context_get_preedit_string, gtk, "gtk_im_context_get_preedit_string"},
		{&gtk_im_context_focus_in, gtk, "gtk_im_context_focus_in"}, {&gtk_im_context_focus_out, gtk, "gtk_im_context_focus_out"},
		{&gtk_im_context_reset, gtk, "gtk_im_context_reset"},
		{&gtk_im_context_filter_keypress, gtk, "gtk_im_context_filter_keypress"},
		{&gtk_im_context_set_cursor_location, gtk, "gtk_im_context_set_cursor_location"},

		{&gtk_drag_source_new, gtk, "gtk_drag_source_new"}, {&gtk_drag_source_set_actions, gtk, "gtk_drag_source_set_actions"},
		{&gtk_drag_source_drag_cancel, gtk, "gtk_drag_source_drag_cancel"},
		{&gtk_drag_icon_get_for_drag, gtk, "gtk_drag_icon_get_for_drag"}, {&gtk_drag_icon_set_child, gtk, "gtk_drag_icon_set_child"},
		{&gdk_drag_set_hotspot, gtk, "gdk_drag_set_hotspot"}, {&gtk_drop_target_new, gtk, "gtk_drop_target_new"},
		{&gtk_drop_target_set_preload, gtk, "gtk_drop_target_set_preload"}, {&gtk_drop_target_get_value, gtk, "gtk_drop_target_get_value"},
		{&gtk_drop_target_get_current_drop, gtk, "gtk_drop_target_get_current_drop"}, {&gdk_drop_status, gtk, "gdk_drop_status"},
		{&gdk_file_list_get_type, gtk, "gdk_file_list_get_type"}, {&gdk_file_list_get_files, gtk, "gdk_file_list_get_files"},

		{&gdk_content_provider_new_for_value, gtk, "gdk_content_provider_new_for_value"},
		{&gdk_content_provider_new_for_bytes, gtk, "gdk_content_provider_new_for_bytes"},
		{&gdk_content_provider_new_union, gtk, "gdk_content_provider_new_union"},
		{&gdk_clipboard_set_text, gtk, "gdk_clipboard_set_text"}, {&gdk_clipboard_set_content, gtk, "gdk_clipboard_set_content"},
		{&gdk_clipboard_read_text_async, gtk, "gdk_clipboard_read_text_async"},
		{&gdk_clipboard_read_text_finish, gtk, "gdk_clipboard_read_text_finish"},
		{&gdk_clipboard_read_async, gtk, "gdk_clipboard_read_async"}, {&gdk_clipboard_read_finish, gtk, "gdk_clipboard_read_finish"},
	}
}

func gbool(value bool) int32 {
	if value {
		return 1
	}
	return 0
}

// cPointer turns an address C gave into a pointer Go can read through.
func cPointer(address uintptr) unsafe.Pointer { return *(*unsafe.Pointer)(unsafe.Pointer(&address)) }

// goString copies a NUL-terminated C string, and leaves freeing it to its owner.
func goString(c uintptr) string {
	if c == 0 {
		return ""
	}
	p, n := cPointer(c), 0
	for *(*byte)(unsafe.Add(p, n)) != 0 {
		n++
	}
	return string(unsafe.Slice((*byte)(p), n))
}

// takeString copies a C string that is ours to free, and frees it.
func takeString(c uintptr) string {
	value := goString(c)
	if c != 0 {
		g_free(c)
	}
	return value
}

// takeError is the message of a GError, which it frees. GError is a quark and a code,
// four bytes each, and then the message.
func takeError(gerror uintptr, fallback string) string {
	if gerror == 0 {
		return fallback
	}
	message := goString(*(*uintptr)(unsafe.Add(cPointer(gerror), 8)))
	g_error_free(gerror)
	return message
}

func isA(instance uintptr, gtype uint64) bool {
	return instance != 0 && g_type_check_instance_is_a(instance, gtype) != 0
}

// connect is g_signal_connect, which is a macro.
func connect(object uintptr, signal string, callback, data uintptr) {
	g_signal_connect_data(object, signal, callback, data, 0, 0)
}

// disconnectByData is g_signal_handlers_disconnect_by_data, which is a macro.
func disconnectByData(object, data uintptr) {
	g_signal_handlers_disconnect_matched(object, gSignalMatchData, 0, 0, 0, 0, data)
}

// cPointerAddress is the address of a GValue of Go's, for a call that takes one const.
func cPointerAddress(value *gValue) uintptr { return uintptr(unsafe.Pointer(value)) }
