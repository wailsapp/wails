#ifndef FLUIDUI_EMBEDDED_WEBVIEW_H
#define FLUIDUI_EMBEDDED_WEBVIEW_H
#include <stdint.h>
#include <stdlib.h>
typedef struct {
  int x, y, width, height;
} FluidUIWebRect;
void *fluidui_web_new(void *window, uintptr_t owner, int javascript);
void fluidui_web_layout(void *view, FluidUIWebRect bounds, FluidUIWebRect *clips,
                       int count, double radius);
void fluidui_web_navigate(void *view, const char *url);
void fluidui_web_html(void *view, const char *html);
void fluidui_web_focus(void *view);
void fluidui_web_evaluate(void *view, const char *script, uintptr_t request);
void fluidui_web_close(void *view);
extern int fluiduiWebNavigation(uintptr_t owner, char *url);
extern void fluiduiWebLoaded(uintptr_t owner, char *error);
extern void fluiduiWebEvaluated(uintptr_t request, char *result, char *error);
#endif
