#ifndef WAILSUI_SURFACE_ANDROID_H
#define WAILSUI_SURFACE_ANDROID_H

#include <jni.h>
#include <stdint.h>

// Touch phases, as WailsGPUView reports them.
enum { wailsuiTouchDown = 0, wailsuiTouchMoved = 1, wailsuiTouchUp = 2 };

// wailsuiAttach keeps the WailsGPUView the activity made, for calls into it.
void wailsuiAttach(JNIEnv *env, jobject view);

// These call WailsGPUView from any thread.
void wailsuiRequestFrame(void);
void wailsuiSetPageColour(int32_t argb);
void wailsuiStartTextInput(const uint16_t *text, int length, int64_t selectionStart, int64_t selectionEnd,
	int64_t x, int64_t y, int64_t width, int64_t height, int64_t generation);
void wailsuiMoveTextInput(int x, int y, int width, int height);
void wailsuiDismissTextInput(void);

// The screen reader's view of the content changed; focused is the node with the
// toolkit's focus, and moved says whether it moved.
void wailsuiAccessibilityChanged(int moved, int32_t focused);
void wailsuiAnnounce(const uint16_t *text, int length, int assertive);

// wailsuiSetEditor shows Android's text field over the focused field, which is encoded
// as JSON, or takes it away.
void wailsuiSetEditor(const uint16_t *field, int length);

// wailsuiNewString makes a Java string of UTF-16 units.
jstring wailsuiNewString(JNIEnv *env, const uint16_t *text, int length);

// wailsuiStringChars copies a Java string's UTF-16 into a buffer the caller frees.
uint16_t *wailsuiStringChars(JNIEnv *env, jstring s, int *length);

int32_t wailsuiThread(void);

#endif
