//go:build linux && cgo && !gtk3

package main

/*
#cgo pkg-config: gtk4
#include <gtk/gtk.h>
#include <stdlib.h>
static GtkWidget *find_area(GtkWidget *widget) {
 if (GTK_IS_GL_AREA(widget)) return widget;
 for (GtkWidget *child=gtk_widget_get_first_child(widget);child;child=gtk_widget_get_next_sibling(child)) {
  GtkWidget *found=find_area(child);if(found)return found;
 }
 return NULL;
}
static int inject_commit(GtkWindow *window,char *text){
 GtkWidget *area=find_area(GTK_WIDGET(window));if(!area)return 0;
 GListModel *controllers=gtk_widget_observe_controllers(area);
 int sent=0;
 for(guint i=0;i<g_list_model_get_n_items(controllers);i++) {
  GObject *controller=g_list_model_get_item(controllers,i);
  if(GTK_IS_EVENT_CONTROLLER_KEY(controller)) {
   GtkIMContext *ime=gtk_event_controller_key_get_im_context(GTK_EVENT_CONTROLLER_KEY(controller));
   if(ime){g_signal_emit_by_name(ime,"commit",text);sent=1;}
  }
  g_object_unref(controller);
 }
 g_object_unref(controllers);return sent;
}
*/
import "C"
import (
	"github.com/wailsapp/wails/v3/pkg/application"
	"log"
	"unsafe"
)

func injectText(window *application.WebviewWindow, text string) {
	value := C.CString(text)
	defer C.free(unsafe.Pointer(value))
	if C.inject_commit((*C.GtkWindow)(window.NativeWindow()), value) == 0 {
		log.Fatal("native GTK IME not found")
	}
}
