#ifndef FLUIDUI_WAILS_SURFACE_LINUX_H
#define FLUIDUI_WAILS_SURFACE_LINUX_H
#include <gtk/gtk.h>
#if !GTK_CHECK_VERSION(4, 12, 0)
#error "The fluidui native host requires GTK 4.12 or newer"
#endif
#include <stdint.h>

typedef struct GPUUISurface GPUUISurface;
GPUUISurface *gpuui_surface_new(GtkWindow *window, uintptr_t handle);
int gpuui_surface_window_cursor(GPUUISurface *surface, int shape);
void gpuui_surface_accept_files(GPUUISurface *surface);
void gpuui_surface_set_continuous(GPUUISurface *surface, int active);
void gpuui_surface_request_frame(GPUUISurface *surface);
void gpuui_surface_close(GPUUISurface *surface);
void gpuui_window_round_frameless(GtkWindow *window);
GtkWidget *gpuui_surface_widget(GPUUISurface *surface);
void gpuui_surface_make_current(GPUUISurface *surface);
void gpuui_surface_restore_framebuffer(GPUUISurface *surface);
const char *gpuui_surface_error(GPUUISurface *surface);
unsigned int gpuui_framebuffer(void);
unsigned int gpuui_read_pixels(unsigned int framebuffer, int width, int height, void *pixels);
void gpuui_surface_caret(GPUUISurface *surface, int x, int y, int width, int height);
void gpuui_surface_reset_ime(GPUUISurface *surface);
void gpuui_clipboard_write(GPUUISurface *surface, const char *text);
#endif
