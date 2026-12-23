#ifndef FLUIDUI_CLIPBOARD_LINUX_H
#define FLUIDUI_CLIPBOARD_LINUX_H
#include "surface_linux.h"
#include <stdint.h>
void fluidui_clipboard_read_text(FluidUISurface*, uintptr_t);
void fluidui_clipboard_read_formats(FluidUISurface*, uintptr_t, const char*);
void fluidui_clipboard_wait(volatile int*);
void fluidui_clipboard_offer_add(GPtrArray*, const char*, const void*, gsize);
gboolean fluidui_clipboard_offer_commit(FluidUISurface*, GPtrArray*);
#endif
