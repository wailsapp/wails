#import <Cocoa/Cocoa.h>
#import <WebKit/WebKit.h>
#include <assert.h>
#include <stdio.h>
#include "webview_window_darwin.h"

// Exercises windowIgnoresCloseRequest, the decision WebviewWindowDelegate makes
// in windowShouldClose: before emitting WindowShouldClose. It decides against a
// probe window, so it needs no display. Exits non-zero on any failure.

// A window as far as windowIgnoresCloseRequest reads one.
@interface ProbeWindow : NSObject
@property BOOL isVisible;
@property BOOL isMiniaturized;
@end
@implementation ProbeWindow
@end

static BOOL ignores(BOOL visible, BOOL miniaturized) {
    ProbeWindow *window = [ProbeWindow new];
    window.isVisible = visible;
    window.isMiniaturized = miniaturized;
    return windowIgnoresCloseRequest((NSWindow *)window);
}

int main(void) {
    @autoreleasepool {
        // On screen: a window shown with Show(), or created hidden and ordered
        // in without it. Either way the close is the application's to decide.
        assert(!ignores(YES, NO));
        // Minimised: still open, so still asked.
        assert(!ignores(NO, YES));
        // Ordered out, as Hide() leaves it (#4389).
        assert(ignores(NO, NO));
    }
    printf("ok\n");
    return 0;
}
