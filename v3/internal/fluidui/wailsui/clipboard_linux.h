#ifndef FLUIDUI_CLIPBOARD_LINUX_H
#define FLUIDUI_CLIPBOARD_LINUX_H
#include "surface_linux.h"
#include <stdint.h>
void gpuui_clipboard_read_text(GPUUISurface*, uintptr_t);
void gpuui_clipboard_read_formats(GPUUISurface*, uintptr_t, const char*);
void gpuui_clipboard_wait(volatile int*);
void gpuui_clipboard_offer_add(GPtrArray*, const char*, const void*, gsize);
gboolean gpuui_clipboard_offer_commit(GPUUISurface*, GPtrArray*);
#endif
