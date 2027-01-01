//go:build darwin && !ios && !server && !purego

package application

/*
#cgo CFLAGS: -mmacosx-version-min=10.13 -x objective-c
#cgo LDFLAGS: -framework Cocoa -framework WebKit

#include "Cocoa/Cocoa.h"
#include "menuitem_darwin.h"
#include "application_darwin.h"

#define unicode(input) [NSString stringWithFormat:@"%C", input]

static void* newMenuSectionHeader(char *label) {
	NSMenuItem *item = nil;
#if __MAC_OS_X_VERSION_MAX_ALLOWED >= 140000
	if (@available(macOS 14.0, *)) {
		// Match the owning reference returned by newMenuItem for rebuild/destroy.
		item = [[NSMenuItem sectionHeaderWithTitle:[NSString stringWithUTF8String:label]] retain];
	}
#endif
	free(label);
	return item;
}

// Create menu item
void* newMenuItem(unsigned int menuItemID, char *label, bool disabled, char* tooltip, char* selector) {
	MenuItem *menuItem = [MenuItem new];

    // Label
    menuItem.title = [NSString stringWithUTF8String:label];

	// Always set the action regardless of disabled state
	if (selector != NULL) {
		menuItem.action = NSSelectorFromString([NSString stringWithUTF8String:selector]);
		menuItem.target = disabled ? nil : nil; // Role-based actions always use responder chain
	} else {
		menuItem.action = @selector(handleClick);
		menuItem.target = disabled ? nil : menuItem; // Custom callbacks need target=menuItem when enabled
	}
    menuItem.menuItemID = menuItemID;

	menuItem.enabled = !disabled;

	// Tooltip
	if( tooltip != NULL ) {
		menuItem.toolTip = [NSString stringWithUTF8String:tooltip];
		free(tooltip);
	}

	// Set the tag
	[menuItem setTag:menuItemID];

	return (void*)menuItem;
}

// set menu item label
//
// Apply on the main thread synchronously so a menu reopen reflects the new
// title. See setMenuItemChecked() below / wailsapp/wails#5002 for the stale-
// state race that motivates the isMainThread/dispatch_sync pattern.
void setMenuItemLabel(void* nsMenuItem, char *label) {
    MenuItem *menuItem = (MenuItem *)nsMenuItem;
    if ([NSThread isMainThread]) {
        menuItem.title = [NSString stringWithUTF8String:label];
        free(label);
    } else {
        dispatch_sync(dispatch_get_main_queue(), ^{
            menuItem.title = [NSString stringWithUTF8String:label];
            free(label);
        });
    }
}

// set menu item disabled
//
// Apply synchronously (see setMenuItemChecked() / wailsapp/wails#5002).
void setMenuItemDisabled(void* nsMenuItem, bool disabled) {
    MenuItem *menuItem = (MenuItem *)nsMenuItem;
    void (^apply)(void) = ^{
        [menuItem setEnabled:!disabled];
        // Handle target based on whether item uses custom selector or handleClick
        if( disabled ) {
            [menuItem setTarget:nil];
        } else {
            // Check if this menu item uses a custom selector (role-based)
            // by checking if the action is handleClick or something else
            if ([menuItem action] == @selector(handleClick)) {
                // This is a custom callback menu item, set target to self
                [menuItem setTarget:menuItem];
            } else {
                // This is a role-based menu item, target should be nil
                // to allow the action to be sent up the responder chain
                [menuItem setTarget:nil];
            }
        }
    };
    if ([NSThread isMainThread]) {
        apply();
    } else {
        dispatch_sync(dispatch_get_main_queue(), apply);
    }
}

// set menu item hidden
//
// Apply synchronously (see setMenuItemChecked() / wailsapp/wails#5002).
void setMenuItemHidden(void* nsMenuItem, bool hidden) {
    MenuItem *menuItem = (MenuItem *)nsMenuItem;
    if ([NSThread isMainThread]) {
        [menuItem setHidden:hidden];
    } else {
        dispatch_sync(dispatch_get_main_queue(), ^{
            [menuItem setHidden:hidden];
        });
    }
}

// set menu item tooltip
//
// Apply synchronously (see setMenuItemChecked() / wailsapp/wails#5002).
void setMenuItemTooltip(void* nsMenuItem, char *tooltip) {
    MenuItem *menuItem = (MenuItem *)nsMenuItem;
    if ([NSThread isMainThread]) {
        menuItem.toolTip = [NSString stringWithUTF8String:tooltip];
        free(tooltip);
    } else {
        dispatch_sync(dispatch_get_main_queue(), ^{
            menuItem.toolTip = [NSString stringWithUTF8String:tooltip];
            free(tooltip);
        });
    }
}

// Check menu item
//
// Apply the state change synchronously so a subsequent menu open reflects it.
// dispatch_async enqueues the assignment for the next runloop turn, which can
// land *after* the menu has already been rendered if the user reopens the menu
// quickly (see wailsapp/wails#5002). dispatch_sync from the main thread would
// deadlock, so short-circuit when we are already on the main thread.
void setMenuItemChecked(void* nsMenuItem, bool checked) {
    MenuItem *menuItem = (MenuItem *)nsMenuItem;
    NSControlStateValue newState = checked ? NSControlStateValueOn : NSControlStateValueOff;
    if ([NSThread isMainThread]) {
        menuItem.state = newState;
    } else {
        dispatch_sync(dispatch_get_main_queue(), ^{
            menuItem.state = newState;
        });
    }
}

NSString* translateKey(NSString* key) {

    // Guard against no accelerator key
    if( key == NULL ) {
        return @"";
    }

    if( [key isEqualToString:@"backspace"] ) {
        return unicode(0x0008);
    }
    if( [key isEqualToString:@"tab"] ) {
        return unicode(0x0009);
    }
    if( [key isEqualToString:@"return"] ) {
        return unicode(0x000d);
    }
    if( [key isEqualToString:@"enter"] ) {
        return unicode(0x000d);
    }
    if( [key isEqualToString:@"escape"] ) {
        return unicode(0x001b);
    }
    if( [key isEqualToString:@"left"] ) {
        return unicode(0xf702);
    }
    if( [key isEqualToString:@"right"] ) {
        return unicode(0xf703);
    }
    if( [key isEqualToString:@"up"] ) {
        return unicode(0xf700);
    }
    if( [key isEqualToString:@"down"] ) {
        return unicode(0xf701);
    }
    if( [key isEqualToString:@"space"] ) {
        return unicode(0x0020);
    }
    if( [key isEqualToString:@"delete"] ) {
        return unicode(0x007f);
    }
    if( [key isEqualToString:@"home"] ) {
        return unicode(0x2196);
    }
    if( [key isEqualToString:@"end"] ) {
        return unicode(0x2198);
    }
    if( [key isEqualToString:@"page up"] ) {
        return unicode(0x21de);
    }
    if( [key isEqualToString:@"page down"] ) {
        return unicode(0x21df);
    }
    if( [key isEqualToString:@"f1"] ) {
        return unicode(0xf704);
    }
    if( [key isEqualToString:@"f2"] ) {
        return unicode(0xf705);
    }
    if( [key isEqualToString:@"f3"] ) {
        return unicode(0xf706);
    }
    if( [key isEqualToString:@"f4"] ) {
        return unicode(0xf707);
    }
    if( [key isEqualToString:@"f5"] ) {
        return unicode(0xf708);
    }
    if( [key isEqualToString:@"f6"] ) {
        return unicode(0xf709);
    }
    if( [key isEqualToString:@"f7"] ) {
        return unicode(0xf70a);
    }
    if( [key isEqualToString:@"f8"] ) {
        return unicode(0xf70b);
    }
    if( [key isEqualToString:@"f9"] ) {
        return unicode(0xf70c);
    }
    if( [key isEqualToString:@"f10"] ) {
        return unicode(0xf70d);
    }
    if( [key isEqualToString:@"f11"] ) {
        return unicode(0xf70e);
    }
    if( [key isEqualToString:@"f12"] ) {
        return unicode(0xf70f);
    }
    if( [key isEqualToString:@"f13"] ) {
        return unicode(0xf710);
    }
    if( [key isEqualToString:@"f14"] ) {
        return unicode(0xf711);
    }
    if( [key isEqualToString:@"f15"] ) {
        return unicode(0xf712);
    }
    if( [key isEqualToString:@"f16"] ) {
        return unicode(0xf713);
    }
    if( [key isEqualToString:@"f17"] ) {
        return unicode(0xf714);
    }
    if( [key isEqualToString:@"f18"] ) {
        return unicode(0xf715);
    }
    if( [key isEqualToString:@"f19"] ) {
        return unicode(0xf716);
    }
    if( [key isEqualToString:@"f20"] ) {
        return unicode(0xf717);
    }
    if( [key isEqualToString:@"f21"] ) {
        return unicode(0xf718);
    }
    if( [key isEqualToString:@"f22"] ) {
        return unicode(0xf719);
    }
    if( [key isEqualToString:@"f23"] ) {
        return unicode(0xf71a);
    }
    if( [key isEqualToString:@"f24"] ) {
        return unicode(0xf71b);
    }
    if( [key isEqualToString:@"f25"] ) {
        return unicode(0xf71c);
    }
    if( [key isEqualToString:@"f26"] ) {
        return unicode(0xf71d);
    }
    if( [key isEqualToString:@"f27"] ) {
        return unicode(0xf71e);
    }
    if( [key isEqualToString:@"f28"] ) {
        return unicode(0xf71f);
    }
    if( [key isEqualToString:@"f29"] ) {
        return unicode(0xf720);
    }
    if( [key isEqualToString:@"f30"] ) {
        return unicode(0xf721);
    }
    if( [key isEqualToString:@"f31"] ) {
        return unicode(0xf722);
    }
    if( [key isEqualToString:@"f32"] ) {
        return unicode(0xf723);
    }
    if( [key isEqualToString:@"f33"] ) {
        return unicode(0xf724);
    }
    if( [key isEqualToString:@"f34"] ) {
        return unicode(0xf725);
    }
    if( [key isEqualToString:@"f35"] ) {
        return unicode(0xf726);
    }
    if( [key isEqualToString:@"numLock"] ) {
        return unicode(0xf739);
    }
    return key;
}

// Set the menuitem key equivalent. A NULL key clears it.
void setMenuItemKeyEquivalent(void* nsMenuItem, char *key, int modifier) {
	MenuItem *menuItem = (MenuItem *)nsMenuItem;
	if (key == NULL) {
		menuItem.keyEquivalent = @"";
		menuItem.keyEquivalentModifierMask = 0;
		return;
	}
	NSString *nskey = [NSString stringWithUTF8String:key];
	menuItem.keyEquivalent = translateKey(nskey);
	menuItem.keyEquivalentModifierMask = modifier;
	free(key);
}

// Call the copy selector on the pasteboard
static void copyToPasteboard(char *text) {
	NSPasteboard *pasteboard = [NSPasteboard generalPasteboard];
	[pasteboard clearContents];
	[pasteboard setString:[NSString stringWithUTF8String:text] forType:NSPasteboardTypeString];
}

// Call the paste selector on the pasteboard
static char *pasteFromPasteboard(void) {
	NSPasteboard *pasteboard = [NSPasteboard generalPasteboard];
	NSString *text = [pasteboard stringForType:NSPasteboardTypeString];
	if( text == nil ) {
		return NULL;
	}
	return strdup([text UTF8String]);
}

void performSelectorOnMainThreadForFirstResponder(SEL selector) {
    NSWindow *activeWindow = [[NSApplication sharedApplication] keyWindow];
    if (activeWindow) {
		[activeWindow performSelectorOnMainThread:selector withObject:nil waitUntilDone:YES];
    }
}

void setMenuItemBitmap(void* nsMenuItem, unsigned char *bitmap, int length) {
	MenuItem *menuItem = (MenuItem *)nsMenuItem;
	NSImage *image = [[NSImage alloc] initWithData:[NSData dataWithBytes:bitmap length:length]];
	[menuItem setImage:image];
	// The menu item retains its image
	[image release];
}

void destroyMenuItem(void* nsMenuItem) {
	MenuItem *menuItem = (MenuItem *)nsMenuItem;
	[menuItem release];
}
*/
import "C"
import (
	"unsafe"
)

// macosMenuItemNative is empty: the cgo backend reads an item's state back
// from its NSMenuItem.
type macosMenuItemNative struct{}

func (m macosMenuItem) setTooltip(tooltip string) {
	C.setMenuItemTooltip(m.nsMenuItem, C.CString(tooltip))
}

func (m macosMenuItem) setLabel(s string) {
	C.setMenuItemLabel(m.nsMenuItem, C.CString(s))
}

func (m macosMenuItem) setDisabled(disabled bool) {
	C.setMenuItemDisabled(m.nsMenuItem, C.bool(disabled))
}

func (m macosMenuItem) setChecked(checked bool) {
	C.setMenuItemChecked(m.nsMenuItem, C.bool(checked))
}

func (m macosMenuItem) setHidden(hidden bool) {
	C.setMenuItemHidden(m.nsMenuItem, C.bool(hidden))
}

func (m macosMenuItem) setBitmap(bitmap []byte) {
	C.setMenuItemBitmap(m.nsMenuItem, (*C.uchar)(&bitmap[0]), C.int(len(bitmap)))
}

func (m macosMenuItem) setAccelerator(accelerator *accelerator) {
	// Set the keyboard shortcut of the menu item
	var modifier C.int
	var key *C.char
	if accelerator != nil {
		modifier = C.int(toMacModifier(accelerator.Modifiers))
		key = C.CString(accelerator.Key)
	}

	// Convert the key to a string
	C.setMenuItemKeyEquivalent(m.nsMenuItem, key, modifier)
}

func newMenuItemImpl(item *MenuItem) *macosMenuItem {
	result := &macosMenuItem{
		menuItem: item,
	}
	if item.itemType == sectionHeader {
		result.nsMenuItem = C.newMenuSectionHeader(C.CString(item.label))
		return result
	}

	selector := getSelectorForRole(item.role)
	if selector != nil {
		defer C.free(unsafe.Pointer(selector))
	}
	result.nsMenuItem = unsafe.Pointer(C.newMenuItem(
		C.uint(item.id),
		C.CString(item.label),
		C.bool(item.disabled),
		C.CString(item.tooltip),
		selector,
	))

	switch item.itemType {
	case checkbox, radio:
		C.setMenuItemChecked(result.nsMenuItem, C.bool(item.checked))
	}

	if item.accelerator != nil {
		result.setAccelerator(item.accelerator)
	}
	return result
}

// destroyNSMenuItem releases the NSMenuItem.
func (m *macosMenuItem) destroyNSMenuItem() {
	C.destroyMenuItem(m.nsMenuItem)
}
