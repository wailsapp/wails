// Physical keycodes enter the OS IME; no Unicode text is inserted directly.
#import <AppKit/AppKit.h>
#import <ApplicationServices/ApplicationServices.h>
#include <unistd.h>

static CGEventSourceRef diagnosticSource;
static void releaseDiagnosticSource(void) {
    if (diagnosticSource) CFRelease(diagnosticSource);
}

static bool modifiersClean(void) {
    CGEventFlags mask = kCGEventFlagMaskCommand | kCGEventFlagMaskControl | kCGEventFlagMaskAlternate |
        kCGEventFlagMaskShift | kCGEventFlagMaskSecondaryFn | kCGEventFlagMaskAlphaShift;
    CGEventSourceStateID sources[] = {kCGEventSourceStateHIDSystemState, kCGEventSourceStateCombinedSessionState};
    CGKeyCode modifiers[] = {54, 55, 56, 58, 59, 60, 61, 62, 63};
    for (NSUInteger i = 0; i < 2; i++) {
        if (CGEventSourceFlagsState(sources[i]) & mask) return false;
        for (NSUInteger j = 0; j < sizeof(modifiers) / sizeof(modifiers[0]); j++)
            if (CGEventSourceKeyState(sources[i], modifiers[j])) return false;
    }
    return true;
}

static bool postKey(pid_t pid, CGKeyCode code, bool down, CGEventFlags flags, bool modifier) {
    CGEventRef event = CGEventCreateKeyboardEvent(diagnosticSource, code, down);
    if (!event) return false;
    if (modifier) CGEventSetType(event, kCGEventFlagsChanged);
    CGEventSetFlags(event, flags);
    if (getenv("FLUIDUI_IME_HID_EVENTS")) CGEventPost(kCGHIDEventTap, event);
    else CGEventPostToPid(pid, event);
    CFRelease(event);
    usleep(80000);
    return true;
}

int main(int argc, const char *argv[]) {
    @autoreleasepool {
        if (argc != 3) { fprintf(stderr, "usage: key-event OWNED_PID nihao|nihon|enter|letter-n|space|escape|select-all|undo\n"); return 2; }
        pid_t pid = (pid_t)strtol(argv[1], NULL, 10);
        CGEventFlags hidBefore = CGEventSourceFlagsState(kCGEventSourceStateHIDSystemState);
        CGEventFlags sessionBefore = CGEventSourceFlagsState(kCGEventSourceStateCombinedSessionState);
        if (pid <= 0 || !CGPreflightPostEventAccess() || !modifiersClean()) {
            fprintf(stderr, "event-post access and clean physical/session modifiers required\n"); return 3;
        }
        NSString *action = @(argv[2]);
        NSDictionary *keys = @{@"nihao": @[@45, @34, @4, @0, @31], @"letter-n": @[@45], @"nihon": @[@45, @34, @4, @31, @45], @"enter": @[@36], @"space": @[@49], @"escape": @[@53], @"select-all": @[@0], @"undo": @[@6]};
        NSArray *codes = keys[action];
        if (!codes) return 2;
        const char *privateSource = getenv("FLUIDUI_IME_PRIVATE_SOURCE");
        if (privateSource) {
            if (strcmp(privateSource, "1") != 0) return 2;
            // Diagnostic only: use Apple's public remote-control state table.
            // Keep keycodes, keyboard type and the default source unchanged.
            diagnosticSource = CGEventSourceCreate(kCGEventSourceStatePrivate);
            if (!diagnosticSource) return 1;
            atexit(releaseDiagnosticSource);
        }
        CGEventFlags flags = ([action isEqual:@"select-all"] || [action isEqual:@"undo"]) ? kCGEventFlagMaskCommand : 0;
        bool commandDown = false;
        int result = 0;
        for (NSNumber *code in codes) {
            if (NSWorkspace.sharedWorkspace.frontmostApplication.processIdentifier != pid) {
                fprintf(stderr, "owned app lost foreground; input stopped\n"); result = 3; break;
            }
            if (flags && !commandDown) {
                commandDown = postKey(pid, 55, true, flags, true);
                if (!commandDown) { result = 1; break; }
            }
            bool down = postKey(pid, code.unsignedShortValue, true, flags, false);
            bool up = postKey(pid, code.unsignedShortValue, false, flags, false);
            if (!down || !up) { result = 1; break; }
        }
        // Release only the modifier introduced by this command, including on
        // early failure; a key-up carrying Command alone does not release it.
        if (commandDown && !postKey(pid, 55, false, 0, true)) result = 1;
        if (!modifiersClean()) {
            fprintf(stderr, "modifier cleanup did not return to the clean baseline\n"); result = 3;
        }
        if (result == 0) printf("{\"action\":\"%s\",\"sourceStateID\":%d,\"keyboardType\":%u,\"modifiersClean\":true,\"hidBefore\":%llu,\"sessionBefore\":%llu,\"hidAfter\":%llu,\"sessionAfter\":%llu}\n",
            action.UTF8String, CGEventSourceGetSourceStateID(diagnosticSource), CGEventSourceGetKeyboardType(diagnosticSource), (unsigned long long)hidBefore, (unsigned long long)sessionBefore,
            (unsigned long long)CGEventSourceFlagsState(kCGEventSourceStateHIDSystemState),
            (unsigned long long)CGEventSourceFlagsState(kCGEventSourceStateCombinedSessionState));
        return result;
    }
}
