#ifndef WAILSUI_SURFACE_IOS_H
#define WAILSUI_SURFACE_IOS_H

#include <stdbool.h>
#include <stdint.h>

// Touch phases, as the Go side reads them.
enum { wailsuiTouchDown = 0, wailsuiTouchMoved = 1, wailsuiTouchUp = 2 };

// Scroll phases, AppKit's NSEventPhase values, which the content reads.
enum { wailsuiScrollBegan = 1, wailsuiScrollChanged = 4, wailsuiScrollEnded = 8, wailsuiScrollCancelled = 16 };

typedef struct {
	double width, height, scale;
	bool visible, focused;
} wailsuiViewMetrics;

bool wailsuiOnMainThread(void);

// All of these run on the UIKit main thread.
void *wailsuiViewNew(void *viewController, uintptr_t handle);
void wailsuiViewRemove(void *view);
wailsuiViewMetrics wailsuiViewMetricsOf(void *view);
void wailsuiViewSetTicking(void *view, bool ticking);
double wailsuiViewRefreshRate(void *view);
void wailsuiViewSetPage(void *view, double r, double g, double b, double a);
void wailsuiViewSetAccessibility(void *view, const char *json, bool moved, int32_t focused);
void wailsuiAnnounce(const char *text);

#endif
