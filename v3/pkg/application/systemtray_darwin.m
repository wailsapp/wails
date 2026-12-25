//go:build darwin && !ios && !server && !purego

#include "Cocoa/Cocoa.h"
#include "menuitem_darwin.h"
#include "systemtray_darwin.h"

// AppKit drains the main queue from the outermost run loop only, so anything
// dispatched there waits for a nested menu tracking or modal loop to finish.
// Scheduling on the run loop in common modes reaches the main thread either
// way, matching dispatchOnMainThread in mainthread_darwin.go. The label and
// icon setters use it so they take effect while the menu is open. It gives no
// ordering against the main queue, where systemTrayDestroy runs, so each
// setter retains its status item until its block has run.
static void systemTrayOnMainThread(dispatch_block_t block) {
	CFRunLoopRef loop = CFRunLoopGetMain();
	CFRunLoopPerformBlock(loop, kCFRunLoopCommonModes, block);
	CFRunLoopWakeUp(loop);
}

extern void systrayClickCallback(long, int);
extern int systrayPreClickCallback(long, int);
extern void systrayMenuDisplayedCallback(long, int);

// Bit returned by +[NSEvent pressedMouseButtons] for the right mouse button.
static const NSUInteger kRightMouseButtonBit = 1UL << 1;

// See systemtray_darwin.h for the #5752 rationale.
int systemTrayCoerceEventType(int rawEventType, unsigned long pressedMouseButtons) {
	if (rawEventType == NSEventTypeLeftMouseDown || rawEventType == NSEventTypeRightMouseDown) {
		return rawEventType;
	}
	if (pressedMouseButtons & kRightMouseButtonBit) {
		return (int)NSEventTypeRightMouseDown;
	}
	return (int)NSEventTypeLeftMouseDown;
}

// WailsStatusItemController.m
@implementation WailsStatusItemController

- (void)statusItemClicked:(id)sender {
	NSEvent *event = [NSApp currentEvent];
	systrayClickCallback(self.id,
		systemTrayCoerceEventType((int)event.type,
		                          (unsigned long)[NSEvent pressedMouseButtons]));
}

- (void)menuWillOpen:(NSMenu *)menu {
	systrayMenuDisplayedCallback(self.id, 1);
}

- (void)menuDidClose:(NSMenu *)menu {
	systrayMenuDisplayedCallback(self.id, 0);
	// Remove the menu from the status item so future clicks invoke the
	// action handler instead of re-showing the menu.
	self.statusItem.menu = nil;
	menu.delegate = nil;
}

@end

// Create a new system tray
void* systemTrayNew(long id) {
	WailsStatusItemController *controller = [[WailsStatusItemController alloc] init];
	controller.id = id;
	NSStatusItem *statusItem = [[[NSStatusBar systemStatusBar] statusItemWithLength:NSVariableStatusItemLength] retain];
	controller.statusItem = statusItem;
	[statusItem setTarget:controller];
	[statusItem setAction:@selector(statusItemClicked:)];
	NSButton *button = statusItem.button;
	[button sendActionOn:(NSEventMaskLeftMouseDown|NSEventMaskRightMouseDown)];

	// Install a local event monitor that fires BEFORE the button processes
	// the mouse-down.  When the pre-click callback says "show menu", we
	// temporarily set statusItem.menu so the button enters native menu
	// tracking — this gives proper highlight and does not activate the app.
	controller.eventMonitor = [NSEvent addLocalMonitorForEventsMatchingMask:
		(NSEventMaskLeftMouseDown|NSEventMaskRightMouseDown)
		handler:^NSEvent *(NSEvent *event) {
			if (event.window != button.window) return event;

			int action = systrayPreClickCallback((long)controller.id, (int)event.type);
			if (action == 1 && controller.cachedMenu != nil) {
				controller.cachedMenu.delegate = controller;
				statusItem.menu = controller.cachedMenu;
			}
			return event;
		}];

	return (void*)statusItem;
}

void systemTraySetLabel(void* nsStatusItem, char *label) {
	if( label == NULL ) {
		return;
	}
	// Set the label on the main thread
	NSStatusItem *statusItem = [(NSStatusItem *)nsStatusItem retain];
	systemTrayOnMainThread(^{
		statusItem.button.title = [NSString stringWithUTF8String:label];
		[statusItem release];
		free(label);
	});
}

void systemTraySetANSILabel(void* nsStatusItem, void* label) {
    if( label == NULL ) {
        return;
    }

    NSMutableAttributedString* attributedString = (NSMutableAttributedString*) label;

    // Set the label on the main thread.
    NSStatusItem *statusItem = [(NSStatusItem *)nsStatusItem retain];
    systemTrayOnMainThread(^{
        // setAttributedTitle: copies the string, so drop the owning
        // reference we accumulated while building it.
        [statusItem setAttributedTitle:attributedString];
        [statusItem release];
        [attributedString release];
    });
}

void* appendAttributedString(void *currentString, char *title, char *FG, char *BG) {

    NSMutableAttributedString* newString = createAttributedString(title, FG, BG);
    if( currentString != NULL ) {
        NSMutableAttributedString* current = (NSMutableAttributedString*)currentString;
        [current appendAttributedString:newString];
        // appendAttributedString: copies the run; drop the +1 from
        // createAttributedString
        [newString release];
        newString = current;
    }

    return (void*)newString;
}

void* createAttributedString(char *title, char *FG, char *BG) {

    NSMutableDictionary *dictionary = [NSMutableDictionary new];

    // RGBA
    if(FG != NULL && strlen(FG) > 0) {
        unsigned short r, g, b, a;

        // white by default
        r = g = b = a = 255;
        int count = sscanf(FG, "#%02hx%02hx%02hx%02hx", &r, &g, &b, &a);
        if (count > 0) {
            NSColor *colour = [NSColor colorWithCalibratedRed:(CGFloat)r / 255.0
                                                         green:(CGFloat)g / 255.0
                                                          blue:(CGFloat)b / 255.0
                                                         alpha:(CGFloat)a / 255.0];
            dictionary[NSForegroundColorAttributeName] = colour;

        }
    }

    // Calculate BG colour
    if(BG != NULL && strlen(BG) > 0) {
            unsigned short r, g, b, a;

            // white by default
            r = g = b = a = 255;
            int count = sscanf(BG, "#%02hx%02hx%02hx%02hx", &r, &g, &b, &a);
            if (count > 0) {
                NSColor *colour = [NSColor colorWithCalibratedRed:(CGFloat)r / 255.0
                                                             green:(CGFloat)g / 255.0
                                                              blue:(CGFloat)b / 255.0
                                                             alpha:(CGFloat)a / 255.0];
                dictionary[NSBackgroundColorAttributeName] = colour;
            }
    }
    NSMutableAttributedString *attributedString = [[NSMutableAttributedString alloc] initWithString:[NSString stringWithUTF8String:title] attributes:dictionary];
    // The attributed string keeps its own copy of the attributes
    [dictionary release];
    return (void*)attributedString;
}

// Create an nsimage from a byte array
NSImage* imageFromBytes(const unsigned char *bytes, int length) {
	NSData *data = [NSData dataWithBytes:bytes length:length];
	NSImage *image = [[NSImage alloc] initWithData:data];
	return image;
}

// Set the icon on the system tray
void systemTraySetIcon(void* nsStatusItem, void* nsImage, int position, bool isTemplate) {
	// Set the icon on the main thread
	NSStatusItem *statusItem = [(NSStatusItem *)nsStatusItem retain];
	systemTrayOnMainThread(^{
		NSImage *image = (NSImage *)nsImage;

		NSStatusBar *statusBar = [NSStatusBar systemStatusBar];
		CGFloat thickness = [statusBar thickness];
		[image setSize:NSMakeSize(thickness, thickness)];
		if( isTemplate ) {
			[image setTemplate:YES];
		}
		statusItem.button.image = [image autorelease];
		statusItem.button.imagePosition = position;
		[statusItem release];
	});
}

// Destroy system tray
void systemTrayDestroy(void* nsStatusItem) {
	// Remove the status item from the status bar and its associated menu.
	// The main queue holds this back until an open menu has closed, because
	// showMenu uses the status item and its controller after tracking ends.
	dispatch_async(dispatch_get_main_queue(), ^{
		NSStatusItem *statusItem = (NSStatusItem *)nsStatusItem;
		WailsStatusItemController *controller = (WailsStatusItemController *)[statusItem target];
		if (controller.eventMonitor) {
			[NSEvent removeMonitor:controller.eventMonitor];
			controller.eventMonitor = nil;
		}
		[[NSStatusBar systemStatusBar] removeStatusItem:statusItem];
		[controller release];
		[statusItem release];
	});
}

// showMenu is used for programmatic OpenMenu() calls.  Click-triggered
// menus are handled by the event monitor installed in systemTrayNew.
// The main queue holds a second call back until the open menu has closed,
// so tracking sessions never nest.
void showMenu(void* nsStatusItem, void *nsMenu) {
	dispatch_async(dispatch_get_main_queue(), ^{
		NSStatusItem *statusItem = (NSStatusItem *)nsStatusItem;
		NSMenu *menu = (NSMenu *)nsMenu;
		WailsStatusItemController *controller = (WailsStatusItemController *)[statusItem target];

		// Temporarily assign the menu for native tracking.
		menu.delegate = controller;
		statusItem.menu = menu;

		// Synthesize a mouse-down at the button centre to trigger native
		// menu tracking (highlights the button, blocks until dismissed).
		NSRect frame = [statusItem.button convertRect:statusItem.button.bounds toView:nil];
		NSPoint loc = NSMakePoint(NSMidX(frame), NSMidY(frame));
		NSEvent *event = [NSEvent mouseEventWithType:NSEventTypeLeftMouseDown
		                                    location:loc
		                               modifierFlags:0
		                                   timestamp:[[NSProcessInfo processInfo] systemUptime]
		                                windowNumber:statusItem.button.window.windowNumber
		                                     context:nil
		                                 eventNumber:0
		                                  clickCount:1
		                                    pressure:1.0];
		[statusItem.button mouseDown:event];

		// Menu dismissed — restore custom click handling.
		statusItem.menu = nil;
		menu.delegate = nil;
	});
}

void systemTraySetCachedMenu(void* nsStatusItem, void *nsMenu) {
	NSStatusItem *statusItem = (NSStatusItem *)nsStatusItem;
	WailsStatusItemController *controller = (WailsStatusItemController *)[statusItem target];
	controller.cachedMenu = (NSMenu *)nsMenu;
}

void systemTrayGetBounds(void* nsStatusItem, NSRect *rect, void **outScreen) {
    NSStatusItem *statusItem = (NSStatusItem *)nsStatusItem;
    NSStatusBarButton *button = statusItem.button;
    
    // Get mouse location and find the screen it's on
    NSPoint mouseLocation = [NSEvent mouseLocation];
    NSScreen *screen = nil;
    NSArray *screens = [NSScreen screens];
    
    for (NSScreen *candidate in screens) {
        NSRect frame = [candidate frame];
        if (NSPointInRect(mouseLocation, frame)) {
            screen = candidate;
            break;
        }
    }
    if (!screen) {
        screen = [NSScreen mainScreen];
    }
    
    // Get button frame in screen coordinates
    NSRect buttonFrame = button.frame;
    NSRect buttonFrameScreen = [button.window convertRectToScreen:buttonFrame];
    
    *rect = buttonFrameScreen;
    *outScreen = (void*)screen;
}

NSRect NSScreen_frame(void* screen) {
    return [(NSScreen*)screen frame];
}

int statusBarHeight() {
    NSMenu *mainMenu = [NSApp mainMenu];
    CGFloat menuBarHeight = [mainMenu menuBarHeight];
    return (int)menuBarHeight;
}

void systemTrayPositionWindow(void* nsStatusItem, void* nsWindow, int offset) {
    // Get the status item's button
    NSStatusBarButton *button = [(NSStatusItem*)nsStatusItem button];

    // Get the frame in screen coordinates
    NSRect frame = [button.window convertRectToScreen:button.frame];

    // Get the screen that contains the status item
    NSScreen *screen = [button.window screen];
    if (screen == nil) {
        screen = [NSScreen mainScreen];
    }

    // Get screen's backing scale factor (DPI)
    CGFloat scaleFactor = [screen backingScaleFactor];

    // Get the window's frame
    NSRect windowFrame = [(NSWindow*)nsWindow frame];

    // Calculate the horizontal position (centered under the status item)
    CGFloat windowX = frame.origin.x + (frame.size.width - windowFrame.size.width) / 2;

    // If the window would go off the right edge of the screen, adjust it
    if (windowX + windowFrame.size.width > screen.frame.origin.x + screen.frame.size.width) {
        windowX = screen.frame.origin.x + screen.frame.size.width - windowFrame.size.width;
    }
    // If the window would go off the left edge of the screen, adjust it
    if (windowX < screen.frame.origin.x) {
        windowX = screen.frame.origin.x;
    }

    // Get screen metrics
    NSRect screenFrame = [screen frame];
    NSRect visibleFrame = [screen visibleFrame];

    // Calculate the vertical position
    CGFloat scaledOffset = offset * scaleFactor;
    CGFloat windowY = visibleFrame.origin.y + visibleFrame.size.height - windowFrame.size.height - scaledOffset;

    // Set the window's frame
    windowFrame.origin.x = windowX;
    windowFrame.origin.y = windowY;
    [(NSWindow*)nsWindow setFrame:windowFrame display:YES animate:NO];

    // Set window level to popup menu level so it appears above other windows
    [(NSWindow*)nsWindow setLevel:NSPopUpMenuWindowLevel];

    // Bring window to front
    [(NSWindow*)nsWindow orderFrontRegardless];
}
