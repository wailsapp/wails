#define _GNU_SOURCE
#include <X11/Xlib.h>
#include <X11/extensions/sync.h>
#include <dlfcn.h>
#include <errno.h>
#include <poll.h>
#include <pthread.h>
#include <stdint.h>
#include <stdio.h>
#include <stdlib.h>
#include <sys/syscall.h>
#include <time.h>
#include <unistd.h>

static pthread_mutex_t lock = PTHREAD_MUTEX_INITIALIZER;
static FILE *trace;
static int (*real_poll)(struct pollfd *, nfds_t, int);
static int (*real_ppoll)(struct pollfd *, nfds_t, const struct timespec *, const sigset_t *);

__attribute__((constructor)) static void start(void) {
    real_poll = dlsym(RTLD_NEXT, "poll");
    real_ppoll = dlsym(RTLD_NEXT, "ppoll");
    const char *path = getenv("FLUIDUI_BORDER_TRACE");
    if (path) trace = fopen(path, "a");
    if (trace) setvbuf(trace, NULL, _IOLBF, 0);
}

static void record(const char *kind, unsigned long id, uint64_t value, int w, int h) {
    if (!trace) return;
    int saved_errno = errno;
    struct timespec wall, mono;
    clock_gettime(CLOCK_REALTIME, &wall);
    clock_gettime(CLOCK_MONOTONIC, &mono);
    long tid = syscall(SYS_gettid);
    char line[512];
    int length = snprintf(line, sizeof(line),
        "{\"pid\":%d,\"tid\":%ld,\"kind\":\"%s\",\"at_ns\":%lld,"
        "\"mono_ns\":%lld,\"id\":%lu,\"value\":%llu,\"width\":%d,\"height\":%d}\n",
        getpid(), tid, kind,
        (long long)wall.tv_sec * 1000000000 + wall.tv_nsec,
        (long long)mono.tv_sec * 1000000000 + mono.tv_nsec,
        id, (unsigned long long)value, w, h);
    if (length > 0 && (size_t)length < sizeof(line)) {
        // Helpers inherit the observer: one append write keeps process-local
        // stdio buffers from interleaving records in their shared trace.
        pthread_mutex_lock(&lock);
        (void)write(fileno(trace), line, (size_t)length);
        pthread_mutex_unlock(&lock);
    }
    errno = saved_errno;
}

int poll(struct pollfd *fds, nfds_t count, int timeout) {
    if (!real_poll) real_poll = dlsym(RTLD_NEXT, "poll");
    record("poll-start", count, 0, timeout, 0);
    int result = real_poll(fds, count, timeout);
    record("poll-end", count, 0, timeout, result);
    return result;
}

int ppoll(struct pollfd *fds, nfds_t count, const struct timespec *timeout, const sigset_t *mask) {
    if (!real_ppoll) real_ppoll = dlsym(RTLD_NEXT, "ppoll");
    // The timeout is not recorded; -2 keeps it distinct from a nonblocking call.
    record("ppoll-start", count, 0, -2, 0);
    int result = real_ppoll(fds, count, timeout, mask);
    record("ppoll-end", count, 0, -2, result);
    return result;
}

static void (*real_glx_swap)(Display *, unsigned long);
static unsigned int (*real_egl_swap)(void *, void *);

static void glx_swap(Display *display, unsigned long drawable) {
    record("swap-start", drawable, 0, 0, 0);
    real_glx_swap(display, drawable);
    record("swap-end", drawable, 0, 0, 0);
}

static unsigned int egl_swap(void *display, void *surface) {
    record("swap-start", (unsigned long)surface, 0, 0, 0);
    unsigned int result = real_egl_swap(display, surface);
    record("swap-end", (unsigned long)surface, result, 0, 0);
    return result;
}

// GTK resolves libepoxy's function pointers lazily. The first acknowledgement
// follows the initial swap, so these hooks preserve the resolved GL entry points.
static void hook_swaps(void) {
    void (**glx)(Display *, unsigned long) = dlsym(RTLD_DEFAULT, "epoxy_glXSwapBuffers");
    if (glx && *glx != glx_swap) {
        real_glx_swap = dlsym(RTLD_NEXT, "glXSwapBuffers");
        if (real_glx_swap) *glx = glx_swap;
    }
    unsigned int (**egl)(void *, void *) = dlsym(RTLD_DEFAULT, "epoxy_eglSwapBuffers");
    if (egl && *egl != egl_swap) {
        real_egl_swap = dlsym(RTLD_NEXT, "eglSwapBuffers");
        if (real_egl_swap) *egl = egl_swap;
    }
}

static void event(Display *display, XEvent *value) {
    if (value->type == ClientMessage) {
        static Atom atom;
        if (!atom) atom = XInternAtom(display, "_NET_WM_SYNC_REQUEST", False);
        if ((Atom)value->xclient.data.l[0] == atom) {
            uint64_t counter = ((uint64_t)(uint32_t)value->xclient.data.l[3] << 32) |
                (uint32_t)value->xclient.data.l[2];
            record("sync-request", value->xclient.window, counter, 0, 0);
        }
    }
    if (value->type == ConfigureNotify) {
        record("configure", value->xconfigure.window, 0,
            value->xconfigure.width, value->xconfigure.height);
    }
}

int XNextEvent(Display *display, XEvent *value) {
    static int (*next)(Display *, XEvent *);
    if (!next) next = dlsym(RTLD_NEXT, "XNextEvent");
    int result = next(display, value);
    int saved_errno = errno;
    event(display, value);
    errno = saved_errno;
    return result;
}

Bool XCheckIfEvent(Display *display, XEvent *value,
        Bool (*predicate)(Display *, XEvent *, XPointer), XPointer arg) {
    static Bool (*check)(Display *, XEvent *, Bool (*)(Display *, XEvent *, XPointer), XPointer);
    if (!check) check = dlsym(RTLD_NEXT, "XCheckIfEvent");
    Bool result = check(display, value, predicate, arg);
    int saved_errno = errno;
    if (result) event(display, value);
    errno = saved_errno;
    return result;
}

int XIfEvent(Display *display, XEvent *value,
        Bool (*predicate)(Display *, XEvent *, XPointer), XPointer arg) {
    static int (*next)(Display *, XEvent *, Bool (*)(Display *, XEvent *, XPointer), XPointer);
    if (!next) next = dlsym(RTLD_NEXT, "XIfEvent");
    int result = next(display, value, predicate, arg);
    int saved_errno = errno;
    event(display, value);
    errno = saved_errno;
    return result;
}

Status XSyncSetCounter(Display *display, XSyncCounter counter, XSyncValue value) {
    static Status (*set)(Display *, XSyncCounter, XSyncValue);
    if (!set) set = dlsym(RTLD_NEXT, "XSyncSetCounter");
    Status result = set(display, counter, value);
    int saved_errno = errno;
    record("sync-set-counter", counter, ((uint64_t)(uint32_t)value.hi << 32) | value.lo, 0, 0);
    hook_swaps();
    errno = saved_errno;
    return result;
}
