#ifndef WAILSUI_EDITOR_IOS_H
#define WAILSUI_EDITOR_IOS_H

#include <stdint.h>

// wailsuiViewSetEditor shows the platform's text controls over the focused field, as
// the JSON describes it, or takes them away when there is none. It runs on the UIKit
// main thread.
void wailsuiViewSetEditor(void *view, uintptr_t handle, const char *json);

#endif
