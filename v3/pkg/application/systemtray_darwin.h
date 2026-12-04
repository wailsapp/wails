//go:build darwin && !ios

#include <Cocoa/Cocoa.h>

// Namespaced: Chromium (and so the CEF framework a CEF build links) defines its
// own StatusItemController, and two ObjC classes with the same name in one
// process is undefined behaviour the runtime warns about at launch.
@interface WailsStatusItemController : NSObject <NSMenuDelegate>
@property long id;
@property (assign) NSStatusItem *statusItem;
@property (assign) NSMenu *cachedMenu;
@property (strong) id eventMonitor;
- (void)statusItemClicked:(id)sender;
@end

void* systemTrayNew(long id);
void systemTraySetLabel(void* nsStatusItem, char *label);
void systemTraySetANSILabel(void* nsStatusItem, void* attributedString);
void systemTraySetLabelColor(void* nsStatusItem, char *fg, char *bg);
void* createAttributedString(char *title, char *FG, char *BG);
void* appendAttributedString(void* original, char* label, char* fg, char* bg);
NSImage* imageFromBytes(const unsigned char *bytes, int length);
void systemTraySetIcon(void* nsStatusItem, void* nsImage, int position, bool isTemplate);
void systemTrayDestroy(void* nsStatusItem);
void showMenu(void* nsStatusItem, void *nsMenu);
void systemTraySetCachedMenu(void* nsStatusItem, void *nsMenu);
void systemTrayGetBounds(void* nsStatusItem, NSRect *rect, void **screen);
NSRect NSScreen_frame(void* screen);
void windowSetScreen(void* window, void* screen, int yOffset);
int statusBarHeight();
void systemTrayPositionWindow(void* nsStatusItem, void* nsWindow, int offset);

// systemTrayCoerceEventType maps the raw NSEvent.type observed inside
// -[WailsStatusItemController statusItemClicked:] to a mouse-button event type
// that Go's processClick can dispatch on. On current macOS betas the
// currentEvent at action time is no longer the originating mouse-down
// (typically a later NSEventTypeMouseMoved), so callers fall back to
// [NSEvent pressedMouseButtons]. Exposed for regression testing (#5752).
int systemTrayCoerceEventType(int rawEventType, unsigned long pressedMouseButtons);
