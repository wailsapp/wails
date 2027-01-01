//go:build linux && cgo && !purego && !fluidui && !gtk3 && !android && !server && !gpuview
#include <gtk/gtk.h>
#include "clipboard_linux.h"

// A read must finish after the frame that asked for it, not during it. The toolkit calls
// back from inside the frame, and GDK stops delivering events from before a frame's
// paint until after it. On X11 an owner's answer is one of those events, so a wait here
// for the answer lasts for ever: it is sitting unread on the socket while the frame it
// would let finish waits for it. So each read is started and left. Its deadline is ours
// rather than the cancellable's, as a selection stream that has no answer never looks
// at the cancellable, and that is the case the deadline is for.
#define CLIPBOARD_READ_MS 2000

extern void fluiduiClipboardRead(uintptr_t id, char *mime, void *data, gsize length, char *error);

typedef struct {
    gint refs; // one for GDK's callback, one for the deadline
    gboolean finished;
    uintptr_t id;
    guint deadline;
    GCancellable *cancel;
    GInputStream *stream;
    char *mime;
    GByteArray *bytes;
} ClipboardRead;

static void clipboard_read_unref(ClipboardRead *read) {
    if (--read->refs > 0) return;
    if (read->stream) g_object_unref(read->stream);
    g_object_unref(read->cancel);
    g_free(read->mime);
    g_byte_array_free(read->bytes, TRUE);
    g_free(read);
}

// clipboard_read_end reports the read once, whichever comes first of an answer, a
// failure and the deadline. What arrives after that only lets go of the read.
static void clipboard_read_end(ClipboardRead *read, const char *error) {
    if (read->finished) return;
    read->finished = TRUE;
    if (read->deadline) {
        g_source_remove(read->deadline);
        read->deadline = 0;
        clipboard_read_unref(read);
    }
    fluiduiClipboardRead(read->id, read->mime, read->bytes->data, read->bytes->len, (char *)error);
}

static gboolean clipboard_read_late(gpointer data) {
    ClipboardRead *read = data;
    read->deadline = 0;
    clipboard_read_end(read, "the program that owns the clipboard did not answer in time");
    g_cancellable_cancel(read->cancel);
    clipboard_read_unref(read);
    return G_SOURCE_REMOVE;
}

static ClipboardRead *clipboard_read_new(uintptr_t id) {
    ClipboardRead *read = g_new0(ClipboardRead, 1);
    read->refs = 2;
    read->id = id;
    read->cancel = g_cancellable_new();
    read->bytes = g_byte_array_new();
    read->deadline = g_timeout_add(CLIPBOARD_READ_MS, clipboard_read_late, read);
    return read;
}

static void clipboard_read_failed(ClipboardRead *read, GError *error) {
    clipboard_read_end(read, error ? error->message : "the clipboard could not be read");
    g_clear_error(&error);
    clipboard_read_unref(read);
}

static void clipboard_text_ready(GObject *object, GAsyncResult *result, gpointer data) {
    ClipboardRead *read = data;
    GError *error = NULL;
    char *text = gdk_clipboard_read_text_finish(GDK_CLIPBOARD(object), result, &error);
    if (!text) { clipboard_read_failed(read, error); return; }
    if (!read->finished) {
        read->mime = g_strdup("text/plain");
        g_byte_array_append(read->bytes, (const guint8 *)text, strlen(text));
    }
    g_free(text);
    clipboard_read_end(read, NULL);
    clipboard_read_unref(read);
}

void fluidui_clipboard_read_text(FluidUISurface *surface, uintptr_t id) {
    ClipboardRead *read = clipboard_read_new(id);
    gdk_clipboard_read_text_async(gtk_widget_get_clipboard(fluidui_surface_widget(surface)), read->cancel, clipboard_text_ready, read);
}

static void clipboard_bytes_ready(GObject *object, GAsyncResult *result, gpointer data) {
    ClipboardRead *read = data;
    GError *error = NULL;
    GBytes *chunk = g_input_stream_read_bytes_finish(G_INPUT_STREAM(object), result, &error);
    if (!chunk) { clipboard_read_failed(read, error); return; }
    gsize length;
    const void *bytes = g_bytes_get_data(chunk, &length);
    if (read->finished) length = 0;
    if (read->bytes->len + length > 32*1024*1024) {
        g_bytes_unref(chunk);
        clipboard_read_end(read, "Clipboard payload exceeds 32 MiB");
        clipboard_read_unref(read);
        return;
    }
    if (length) g_byte_array_append(read->bytes, bytes, length);
    g_bytes_unref(chunk);
    if (!length) {
        clipboard_read_end(read, NULL);
        clipboard_read_unref(read);
        return;
    }
    g_input_stream_read_bytes_async(read->stream, 65536, G_PRIORITY_DEFAULT, read->cancel, clipboard_bytes_ready, read);
}

static void clipboard_formats_ready(GObject *object, GAsyncResult *result, gpointer data) {
    ClipboardRead *read = data;
    GError *error = NULL;
    const char *mime = NULL;
    read->stream = gdk_clipboard_read_finish(GDK_CLIPBOARD(object), result, &mime, &error);
    if (!read->stream) { clipboard_read_failed(read, error); return; }
    read->mime = g_strdup(mime);
    g_input_stream_read_bytes_async(read->stream, 65536, G_PRIORITY_DEFAULT, read->cancel, clipboard_bytes_ready, read);
}

void fluidui_clipboard_read_formats(FluidUISurface *surface, uintptr_t id, const char *preferred) {
    ClipboardRead *read = clipboard_read_new(id);
    char **types = g_strsplit(preferred, "\n", -1);
    gdk_clipboard_read_async(gtk_widget_get_clipboard(fluidui_surface_widget(surface)), (const char **)types, G_PRIORITY_DEFAULT, read->cancel, clipboard_formats_ready, read);
    g_strfreev(types);
}

// fluidui_clipboard_wait is for what cannot be told later. GTK may render another surface
// meanwhile, so it resumes with the GL context it entered with, and the deadline above
// is what bounds it. Inside a frame on X11 that is all it can come to.
void fluidui_clipboard_wait(volatile int *done) {
    GdkGLContext *context = gdk_gl_context_get_current();
    if (context) g_object_ref(context);
    while (!*done) g_main_context_iteration(NULL, TRUE);
    if (context) { gdk_gl_context_make_current(context); g_object_unref(context); }
    else gdk_gl_context_clear_current();
}

void fluidui_clipboard_offer_add(GPtrArray *offers, const char *mime, const void *data, gsize length) {
    GBytes *bytes = g_bytes_new(data, length);
    g_ptr_array_add(offers, gdk_content_provider_new_for_bytes(mime, bytes));
    g_bytes_unref(bytes);
}
gboolean fluidui_clipboard_offer_commit(FluidUISurface *surface, GPtrArray *offers) {
    GdkContentProvider *provider = gdk_content_provider_new_union((GdkContentProvider **)offers->pdata, offers->len);
    gboolean ok = gdk_clipboard_set_content(gtk_widget_get_clipboard(fluidui_surface_widget(surface)), provider);
    g_object_unref(provider);
    g_ptr_array_free(offers, TRUE);
    return ok;
}
