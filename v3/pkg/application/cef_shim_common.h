//go:build cef

#ifndef WAILS_CEF_SHIM_COMMON_H
#define WAILS_CEF_SHIM_COMMON_H

// What the macOS, Windows and Linux shims share. Include this before any CEF
// header.

// CEF versions its API. The version must be pinned before the CEF headers are
// included, and configured in the library with cef_api_hash() before any other
// CEF call in every process, otherwise struct validation fails with
// "invalid version -1".
//
// This pins the floor (CEF_API_VERSION_MIN) rather than the ceiling
// deliberately. The struct layouts a given version describes are frozen, so
// building against the oldest supported version lets one Wails release work
// with any CEF distribution new enough to still offer it, instead of tying the
// build to the exact CEF version it was compiled against. Raise it only when
// something here needs an API that the floor does not expose.
#define CEF_API_VERSION 13300

#include <stdlib.h>
#include <string.h>

#include "include/capi/cef_base_capi.h"
#include "include/internal/cef_string.h"

// --- strings --------------------------------------------------------------

static inline void set_str(cef_string_t* dest, const char* src) {
  if (src == NULL || *src == '\0') return;
  cef_string_utf8_to_utf16(src, strlen(src), dest);
}

// --- reference counting ---------------------------------------------------

// CEF hands a callback one reference to every object argument, and expects the
// callback to give it back. An argument that is not released stays in memory
// until the application exits; for a request, that includes its whole body.
// CEF_RELEASE returns that reference. A callback that keeps an argument keeps
// this reference instead of taking another.
#define CEF_RELEASE(object)                         \
  do {                                              \
    if ((object) != NULL) {                         \
      (object)->base.release(&(object)->base);      \
    }                                               \
  } while (0)

// CEF takes and gives back references on several threads, so the counts are
// atomic.
#define WAILS_REF_ADD(count) ((void)__atomic_add_fetch((count), 1, __ATOMIC_RELAXED))
#define WAILS_REF_DROP(count) (__atomic_sub_fetch((count), 1, __ATOMIC_ACQ_REL) == 0)
#define WAILS_REF_GET(count) (__atomic_load_n((count), __ATOMIC_ACQUIRE))

// Every CEF struct begins with cef_base_ref_counted_t. REFCOUNT_IMPL emits the
// four functions CEF requires for a heap allocated wrapper whose first member
// is the CEF struct and which carries an int ref_count. destroy is called with
// the object when the last reference goes, and has to free it.
#define REFCOUNT_IMPL(prefix, type, destroy)                                  \
  static void CEF_CALLBACK prefix##_add_ref(cef_base_ref_counted_t* self) {    \
    WAILS_REF_ADD(&((type*)self)->ref_count);                                 \
  }                                                                           \
  static int CEF_CALLBACK prefix##_release(cef_base_ref_counted_t* self) {     \
    type* o = (type*)self;                                                    \
    if (!WAILS_REF_DROP(&o->ref_count)) return 0;                             \
    destroy(o);                                                               \
    return 1;                                                                 \
  }                                                                           \
  static int CEF_CALLBACK prefix##_has_one_ref(cef_base_ref_counted_t* self) { \
    return WAILS_REF_GET(&((type*)self)->ref_count) == 1;                     \
  }                                                                           \
  static int CEF_CALLBACK prefix##_has_at_least_one_ref(                      \
      cef_base_ref_counted_t* self) {                                         \
    return WAILS_REF_GET(&((type*)self)->ref_count) >= 1;                     \
  }

#define REFCOUNT_INIT(prefix, obj, structsize)         \
  (obj)->ref_count = 1;                                \
  (obj)->base.base.size = structsize;                  \
  (obj)->base.base.add_ref = prefix##_add_ref;         \
  (obj)->base.base.release = prefix##_release;         \
  (obj)->base.base.has_one_ref = prefix##_has_one_ref; \
  (obj)->base.base.has_at_least_one_ref = prefix##_has_at_least_one_ref;

// --- scheme handler (cef_shim_scheme.c) -----------------------------------

// WAILS_SCHEME serves the application's assets. Using a custom scheme rather
// than a loopback HTTP listener keeps the asset server, and with it every bound
// Go method behind /wails/runtime, unreachable from outside this process.
#define WAILS_SCHEME "wails"
#define WAILS_HOST "localhost"

// wails_cef_register_scheme makes CEF ask this process for wails:// requests.
void wails_cef_register_scheme(void);

#endif
