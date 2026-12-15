#ifndef FLUIDUI_EMBEDDED_WEBVIEW_H
#define FLUIDUI_EMBEDDED_WEBVIEW_H
#include <stdint.h>
#include <stdlib.h>
typedef struct {
  int x, y, width, height;
} AuroraWebRect;
void *aurora_web_new(void *window, uintptr_t owner, int javascript);
void aurora_web_layout(void *view, AuroraWebRect bounds, AuroraWebRect *clips,
                       int count, double radius);
void aurora_web_navigate(void *view, const char *url);
void aurora_web_html(void *view, const char *html);
void aurora_web_focus(void *view);
void aurora_web_evaluate(void *view, const char *script, uintptr_t request);
void aurora_web_close(void *view);
extern int auroraWebNavigation(uintptr_t owner, char *url);
extern void auroraWebLoaded(uintptr_t owner, char *error);
extern void auroraWebEvaluated(uintptr_t request, char *result, char *error);
#endif
