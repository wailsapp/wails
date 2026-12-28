//go:build android

#include <stdlib.h>
#include <string.h>
#include <unistd.h>

#include "surface_android.h"

static JavaVM *vm;
static jobject view;
static jmethodID requestFrame, setPageColour, startTextInput, moveTextInput, dismissTextInput, accessibilityChanged, announce, setEditor;

void wailsuiAttach(JNIEnv *env, jobject v) {
	(*env)->GetJavaVM(env, &vm);
	if (view) {
		(*env)->DeleteGlobalRef(env, view);
	}
	view = (*env)->NewGlobalRef(env, v);
	jclass cls = (*env)->GetObjectClass(env, v);
	requestFrame = (*env)->GetMethodID(env, cls, "requestFrame", "()V");
	setPageColour = (*env)->GetMethodID(env, cls, "setPageColour", "(I)V");
	startTextInput = (*env)->GetMethodID(env, cls, "startTextInput", "(Ljava/lang/String;JJJJJJJ)V");
	dismissTextInput = (*env)->GetMethodID(env, cls, "dismissTextInput", "()V");
	moveTextInput = (*env)->GetMethodID(env, cls, "moveTextInput", "(IIII)V");
	accessibilityChanged = (*env)->GetMethodID(env, cls, "accessibilityChanged", "(ZI)V");
	announce = (*env)->GetMethodID(env, cls, "announce", "(Ljava/lang/String;Z)V");
	setEditor = (*env)->GetMethodID(env, cls, "setEditor", "(Ljava/lang/String;)V");
	(*env)->DeleteLocalRef(env, cls);
}

// env gives this thread's JNIEnv, attaching a thread Go started, which detaches
// again in release.
static JNIEnv *env(int *attached) {
	JNIEnv *e = NULL;
	*attached = 0;
	if (!vm || !view) {
		return NULL;
	}
	if ((*vm)->GetEnv(vm, (void **)&e, JNI_VERSION_1_6) == JNI_EDETACHED) {
		if ((*vm)->AttachCurrentThread(vm, &e, NULL) != JNI_OK) {
			return NULL;
		}
		*attached = 1;
	}
	return e;
}

static void release(JNIEnv *e, int attached) {
	if ((*e)->ExceptionCheck(e)) {
		(*e)->ExceptionDescribe(e);
		(*e)->ExceptionClear(e);
	}
	if (attached) {
		(*vm)->DetachCurrentThread(vm);
	}
}

void wailsuiRequestFrame(void) {
	int attached;
	JNIEnv *e = env(&attached);
	if (!e) return;
	(*e)->CallVoidMethod(e, view, requestFrame);
	release(e, attached);
}

void wailsuiSetPageColour(int32_t argb) {
	int attached;
	JNIEnv *e = env(&attached);
	if (!e) return;
	(*e)->CallVoidMethod(e, view, setPageColour, (jint)argb);
	release(e, attached);
}

void wailsuiStartTextInput(const uint16_t *text, int length, int64_t selectionStart, int64_t selectionEnd,
	int64_t x, int64_t y, int64_t width, int64_t height, int64_t generation) {
	int attached;
	JNIEnv *e = env(&attached);
	if (!e) return;
	jstring s = (*e)->NewString(e, (const jchar *)text, length);
	(*e)->CallVoidMethod(e, view, startTextInput, s, (jlong)selectionStart, (jlong)selectionEnd,
		(jlong)x, (jlong)y, (jlong)width, (jlong)height, (jlong)generation);
	(*e)->DeleteLocalRef(e, s);
	release(e, attached);
}

void wailsuiMoveTextInput(int x, int y, int width, int height) {
	int attached;
	JNIEnv *e = env(&attached);
	if (!e) return;
	(*e)->CallVoidMethod(e, view, moveTextInput, (jint)x, (jint)y, (jint)width, (jint)height);
	release(e, attached);
}

void wailsuiDismissTextInput(void) {
	int attached;
	JNIEnv *e = env(&attached);
	if (!e) return;
	(*e)->CallVoidMethod(e, view, dismissTextInput);
	release(e, attached);
}

void wailsuiAccessibilityChanged(int moved, int32_t focused) {
	int attached;
	JNIEnv *e = env(&attached);
	if (!e) return;
	(*e)->CallVoidMethod(e, view, accessibilityChanged, (jboolean)(moved != 0), (jint)focused);
	release(e, attached);
}

void wailsuiAnnounce(const uint16_t *text, int length, int assertive) {
	int attached;
	JNIEnv *e = env(&attached);
	if (!e) return;
	jstring s = (*e)->NewString(e, (const jchar *)text, length);
	(*e)->CallVoidMethod(e, view, announce, s, (jboolean)(assertive != 0));
	(*e)->DeleteLocalRef(e, s);
	release(e, attached);
}

void wailsuiSetEditor(const uint16_t *field, int length) {
	int attached;
	JNIEnv *e = env(&attached);
	if (!e) return;
	jstring s = field ? (*e)->NewString(e, (const jchar *)field, length) : NULL;
	(*e)->CallVoidMethod(e, view, setEditor, s);
	if (s) {
		(*e)->DeleteLocalRef(e, s);
	}
	release(e, attached);
}

jstring wailsuiNewString(JNIEnv *e, const uint16_t *text, int length) {
	return (*e)->NewString(e, (const jchar *)text, length);
}

uint16_t *wailsuiStringChars(JNIEnv *e, jstring s, int *length) {
	*length = 0;
	if (!s) return NULL;
	jsize n = (*e)->GetStringLength(e, s);
	uint16_t *out = malloc(n > 0 ? n * sizeof(uint16_t) : 1);
	if (n > 0) {
		(*e)->GetStringRegion(e, s, 0, n, (jchar *)out);
	}
	*length = n;
	return out;
}

int32_t wailsuiThread(void) {
	return (int32_t)gettid();
}
