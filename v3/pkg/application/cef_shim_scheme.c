//go:build cef && !server && (darwin || windows || linux)

#include "cef_shim_common.h"
#include "cef_shim_scheme.h"

#include <stdint.h>

#include "include/capi/cef_request_capi.h"
#include "include/capi/cef_resource_handler_capi.h"
#include "include/capi/cef_response_capi.h"
#include "include/capi/cef_scheme_capi.h"

// Requests are served in Go, in process; see cef_scheme.go. A request gets an
// id when CEF makes its handler, and goCefRequestCancel ends it. CEF calls the
// handler on a small pool of threads that all requests share, so nothing here
// waits: a callback that cannot answer yet hands Go the CEF callback to run
// when it can.
extern int goCefRequestNew(void);
extern int goCefRequestStart(int id, const char* url, const char* method,
                             const char* headers, const void* body,
                             size_t body_len, int body_incomplete,
                             void* callback);
extern void goCefRequestCancel(int id);
extern int goCefResponseStatus(int id);
extern char* goCefResponseHeaders(int id);
extern int64_t goCefResponseLength(int id);
extern int goCefResponseRead(int id, void* data, int len, void* callback);

// What goCefResponseRead returns besides a number of bytes. These match the
// constants in cef_response.go.
#define WAILS_READ_END 0
#define WAILS_READ_PENDING (-1)

static char* str_to_utf8(cef_string_userfree_t src) {
  if (src == NULL) return NULL;
  cef_string_utf8_t out = {0};
  cef_string_utf16_to_utf8(src->str, src->length, &out);
  char* copy = out.str ? strdup(out.str) : NULL;
  cef_string_utf8_clear(&out);
  cef_string_userfree_free(src);
  return copy;
}

static int is_content_type(const char* name) {
  static const char want[] = "content-type";
  size_t i = 0;
  for (; name[i] != '\0' && want[i] != '\0'; i++) {
    char c = name[i];
    if (c >= 'A' && c <= 'Z') c = (char)(c - 'A' + 'a');
    if (c != want[i]) return 0;
  }
  return name[i] == want[i];
}

// --- callbacks handed to Go -----------------------------------------------

void wails_cef_open_continue(void* callback) {
  cef_callback_t* cb = (cef_callback_t*)callback;
  cb->cont(cb);
  CEF_RELEASE(cb);
}

void wails_cef_open_drop(void* callback) {
  cef_callback_t* cb = (cef_callback_t*)callback;
  CEF_RELEASE(cb);
}

void wails_cef_read_continue(void* callback, int bytes) {
  cef_resource_read_callback_t* cb = (cef_resource_read_callback_t*)callback;
  cb->cont(cb, bytes);
  CEF_RELEASE(cb);
}

void wails_cef_read_drop(void* callback) {
  cef_resource_read_callback_t* cb = (cef_resource_read_callback_t*)callback;
  CEF_RELEASE(cb);
}

// --- resource handler -----------------------------------------------------

typedef struct {
  cef_resource_handler_t base;
  int ref_count;
  int id;
} wails_resource_t;

static void resource_destroy(wails_resource_t* r) {
  // Usually done already, by resource_cancel.
  goCefRequestCancel(r->id);
  free(r);
}

REFCOUNT_IMPL(resource, wails_resource_t, resource_destroy)

// read_body collects the request body, so POSTs to /wails/runtime carry their
// payload.
//
// Chromium does not give the browser process the bytes of a Blob, a File or a
// stream: such a body arrives as an element with no bytes in it. Go is told, so
// that the request is refused rather than served with part of its body missing.
// The page script in cef_bridge.go sends plain bytes instead.
static void* read_body(cef_request_t* request, size_t* len, int* incomplete) {
  void* body = NULL;
  *len = 0;
  *incomplete = 0;
  cef_post_data_t* post = request->get_post_data(request);
  if (post == NULL) return NULL;

  *incomplete = post->has_excluded_elements(post) != 0;
  size_t count = post->get_element_count(post);
  if (count > 0) {
    // get_elements takes the array as input as well as output: CEF wraps
    // whatever each slot already points at, so it must start zeroed.
    cef_post_data_element_t** elements = (cef_post_data_element_t**)calloc(
        count, sizeof(cef_post_data_element_t*));
    size_t n = count;
    post->get_elements(post, &n, elements);
    for (size_t i = 0; i < n; i++) {
      if (elements[i] == NULL) continue;
      if (elements[i]->get_type(elements[i]) != PDE_TYPE_BYTES) {
        *incomplete = 1;
      }
      size_t size = elements[i]->get_bytes_count(elements[i]);
      if (size > 0) {
        void* grown = realloc(body, *len + size);
        if (grown == NULL) {
          *incomplete = 1;
        } else {
          body = grown;
          elements[i]->get_bytes(elements[i], size, (char*)body + *len);
          *len += size;
        }
      }
      CEF_RELEASE(elements[i]);
    }
    free(elements);
  }
  CEF_RELEASE(post);
  return body;
}

// read_headers flattens the request headers into "name\nvalue\n" pairs. The
// runtime identifies itself with x-wails-client-id and x-wails-window-name.
static char* read_headers(cef_request_t* request) {
  cef_string_multimap_t map = cef_string_multimap_alloc();
  request->get_header_map(request, map);
  size_t count = cef_string_multimap_size(map);
  size_t len = 0;
  char* headers = (char*)calloc(1, 1);
  for (size_t i = 0; i < count; i++) {
    cef_string_t key = {0};
    cef_string_t value = {0};
    cef_string_multimap_key(map, i, &key);
    cef_string_multimap_value(map, i, &value);

    cef_string_utf8_t key8 = {0};
    cef_string_utf8_t value8 = {0};
    cef_string_utf16_to_utf8(key.str, key.length, &key8);
    cef_string_utf16_to_utf8(value.str, value.length, &value8);

    const char* k = key8.str ? key8.str : "";
    const char* v = value8.str ? value8.str : "";
    if (*k != '\0' && strchr(k, '\n') == NULL && strchr(v, '\n') == NULL) {
      size_t klen = strlen(k), vlen = strlen(v);
      char* grown = (char*)realloc(headers, len + klen + vlen + 3);
      if (grown != NULL) {
        headers = grown;
        memcpy(headers + len, k, klen);
        len += klen;
        headers[len++] = '\n';
        memcpy(headers + len, v, vlen);
        len += vlen;
        headers[len++] = '\n';
        headers[len] = '\0';
      }
    }

    cef_string_utf8_clear(&key8);
    cef_string_utf8_clear(&value8);
    cef_string_clear(&key);
    cef_string_clear(&value);
  }
  cef_string_multimap_free(map);
  return headers;
}

static int CEF_CALLBACK resource_open(cef_resource_handler_t* self,
                                      cef_request_t* request,
                                      int* handle_request,
                                      cef_callback_t* callback) {
  wails_resource_t* r = (wails_resource_t*)self;

  char* url = str_to_utf8(request->get_url(request));
  char* method = str_to_utf8(request->get_method(request));
  char* headers = read_headers(request);
  size_t body_len = 0;
  int body_incomplete = 0;
  void* body = read_body(request, &body_len, &body_incomplete);
  CEF_RELEASE(request);

  // Go copies what it is given, and keeps the callback if it takes the request.
  int started = goCefRequestStart(r->id, url ? url : "", method ? method : "",
                                  headers ? headers : "", body, body_len,
                                  body_incomplete, callback);
  free(url);
  free(method);
  free(headers);
  free(body);

  if (!started) {
    CEF_RELEASE(callback);
    *handle_request = 1;
    return 0;
  }
  *handle_request = 0;
  return 1;
}

static void CEF_CALLBACK resource_get_response_headers(
    cef_resource_handler_t* self, cef_response_t* response,
    int64_t* response_length, cef_string_t* redirectUrl) {
  wails_resource_t* r = (wails_resource_t*)self;
  response->set_status(response, goCefResponseStatus(r->id));
  *response_length = goCefResponseLength(r->id);

  // Headers arrive as repeated "name\nvalue\n" pairs. A value can be empty, so
  // this cannot be strtok, which takes two separators in a row for one. They
  // are set together, because a name can occur more than once.
  char* headers = goCefResponseHeaders(r->id);
  if (headers != NULL) {
    cef_string_multimap_t map = cef_string_multimap_alloc();
    char* at = headers;
    for (;;) {
      char* name = at;
      char* name_end = strchr(name, '\n');
      if (name_end == NULL) break;
      char* value = name_end + 1;
      char* value_end = strchr(value, '\n');
      if (value_end == NULL) break;
      *name_end = '\0';
      *value_end = '\0';
      at = value_end + 1;

      cef_string_t cname = {0};
      cef_string_t cvalue = {0};
      set_str(&cname, name);
      set_str(&cvalue, value);
      cef_string_multimap_append(map, &cname, &cvalue);
      cef_string_clear(&cname);
      cef_string_clear(&cvalue);

      if (is_content_type(name)) {
        // CEF wants the bare mime type; any charset or other parameters are
        // carried by the Content-Type header itself.
        value[strcspn(value, "; \t")] = '\0';
        cef_string_t cmime = {0};
        set_str(&cmime, value);
        response->set_mime_type(response, &cmime);
        cef_string_clear(&cmime);
      }
    }
    response->set_header_map(response, map);
    cef_string_multimap_free(map);
    free(headers);
  }
  CEF_RELEASE(response);
}

static int CEF_CALLBACK resource_read(cef_resource_handler_t* self,
                                      void* data_out, int bytes_to_read,
                                      int* bytes_read,
                                      cef_resource_read_callback_t* callback) {
  wails_resource_t* r = (wails_resource_t*)self;
  int n = goCefResponseRead(r->id, data_out, bytes_to_read, callback);
  if (n == WAILS_READ_PENDING) {
    // Go has the callback. data_out stays valid for as long as Go keeps it.
    *bytes_read = 0;
    return 1;
  }
  CEF_RELEASE(callback);
  if (n > 0) {
    *bytes_read = n;
    return 1;
  }
  *bytes_read = n == WAILS_READ_END ? 0 : -2;  // ERR_FAILED
  return 0;
}

// CEF calls this when it is done with the request, however it ended.
static void CEF_CALLBACK resource_cancel(cef_resource_handler_t* self) {
  goCefRequestCancel(((wails_resource_t*)self)->id);
}

static cef_resource_handler_t* resource_create(void) {
  wails_resource_t* r = (wails_resource_t*)calloc(1, sizeof(wails_resource_t));
  REFCOUNT_INIT(resource, r, sizeof(cef_resource_handler_t))
  r->id = goCefRequestNew();
  r->base.open = resource_open;
  r->base.get_response_headers = resource_get_response_headers;
  r->base.read = resource_read;
  r->base.cancel = resource_cancel;
  return &r->base;
}

// --- scheme handler factory -----------------------------------------------

typedef struct {
  cef_scheme_handler_factory_t base;
  int ref_count;
} wails_scheme_factory_t;

REFCOUNT_IMPL(scheme_factory, wails_scheme_factory_t, free)

static cef_resource_handler_t* CEF_CALLBACK scheme_factory_create(
    cef_scheme_handler_factory_t* self, cef_browser_t* browser,
    cef_frame_t* frame, const cef_string_t* scheme_name,
    cef_request_t* request) {
  CEF_RELEASE(browser);
  CEF_RELEASE(frame);
  CEF_RELEASE(request);
  return resource_create();
}

void wails_cef_register_scheme(void) {
  wails_scheme_factory_t* f =
      (wails_scheme_factory_t*)calloc(1, sizeof(wails_scheme_factory_t));
  REFCOUNT_INIT(scheme_factory, f, sizeof(cef_scheme_handler_factory_t))
  f->base.create = scheme_factory_create;

  cef_string_t scheme = {0};
  cef_string_t host = {0};
  set_str(&scheme, WAILS_SCHEME);
  set_str(&host, WAILS_HOST);
  cef_register_scheme_handler_factory(&scheme, &host, &f->base);
  cef_string_clear(&scheme);
  cef_string_clear(&host);
}
