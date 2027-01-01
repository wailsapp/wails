#ifndef FLUIDUI_WAILS_SURFACE_LINUX_H
#define FLUIDUI_WAILS_SURFACE_LINUX_H
#include <stdint.h>

// Keep GTK headers in the C implementations. cgo only needs opaque handles.
typedef struct _GtkWindow GtkWindow;
typedef struct _GtkWidget GtkWidget;
typedef struct FluidUISurface FluidUISurface;
typedef struct { int width, height, scale; } FluidUISize;
FluidUISize fluidui_surface_size(FluidUISurface *surface);
int fluidui_surface_mapped(FluidUISurface *surface);
void fluidui_surface_cursor(FluidUISurface *surface, const char *name);
int fluidui_surface_uses_x11(FluidUISurface *surface);
int fluidui_surface_uses_es(FluidUISurface *surface);
int fluidui_on_main_context(void);
unsigned int fluidui_keyval_lower(unsigned int keyval);
FluidUISurface *fluidui_surface_new(GtkWindow *window, uintptr_t handle);
int fluidui_surface_window_cursor(FluidUISurface *surface, int shape);
void fluidui_surface_accept_files(FluidUISurface *surface);
void fluidui_surface_set_continuous(FluidUISurface *surface, int active);
void fluidui_surface_request_frame(FluidUISurface *surface);
void fluidui_surface_close(FluidUISurface *surface);
void fluidui_window_round_frameless(GtkWindow *window);
GtkWidget *fluidui_surface_widget(FluidUISurface *surface);
void fluidui_surface_make_current(FluidUISurface *surface);
void fluidui_surface_restore_framebuffer(FluidUISurface *surface);
const char *fluidui_surface_error(FluidUISurface *surface);
unsigned int fluidui_framebuffer(void);
unsigned int fluidui_read_pixels(unsigned int framebuffer, int width, int height, void *pixels);
void fluidui_surface_caret(FluidUISurface *surface, int x, int y, int width, int height);
void fluidui_surface_reset_ime(FluidUISurface *surface);
void fluidui_clipboard_write(FluidUISurface *surface, const char *text);
#endif
