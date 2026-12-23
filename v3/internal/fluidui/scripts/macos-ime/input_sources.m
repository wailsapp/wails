// Input-source inventory and guarded mutations for an owned macOS IME test.
#import <AppKit/AppKit.h>
#import <Carbon/Carbon.h>
#include <fcntl.h>
#include <unistd.h>

static id sourceProperty(TISInputSourceRef source, CFStringRef key) {
    return (__bridge id)TISGetInputSourceProperty(source, key);
}

static NSDictionary *sourceRecord(TISInputSourceRef source) {
    NSMutableDictionary *record = [NSMutableDictionary dictionary];
    NSDictionary *keys = @{
        @"id": (__bridge NSString *)kTISPropertyInputSourceID,
        @"bundle": (__bridge NSString *)kTISPropertyBundleID,
        @"mode": (__bridge NSString *)kTISPropertyInputModeID,
        @"category": (__bridge NSString *)kTISPropertyInputSourceCategory,
        @"type": (__bridge NSString *)kTISPropertyInputSourceType,
        @"name": (__bridge NSString *)kTISPropertyLocalizedName,
        @"enabled": (__bridge NSString *)kTISPropertyInputSourceIsEnabled,
        @"selected": (__bridge NSString *)kTISPropertyInputSourceIsSelected,
        @"enableCapable": (__bridge NSString *)kTISPropertyInputSourceIsEnableCapable,
        @"selectCapable": (__bridge NSString *)kTISPropertyInputSourceIsSelectCapable,
        @"languages": (__bridge NSString *)kTISPropertyInputSourceLanguages
    };
    for (NSString *name in keys) {
        id value = sourceProperty(source, (__bridge CFStringRef)keys[name]);
        if (value) record[name] = value;
    }
    return record;
}

static NSDictionary *preferences(CFStringRef host) {
    CFDictionaryRef values = CFPreferencesCopyMultiple(NULL, CFSTR("com.apple.HIToolbox"), kCFPreferencesCurrentUser, host);
    return values ? CFBridgingRelease(values) : @{};
}

static TISInputSourceRef findSource(NSString *identifier) {
    NSArray *sources = CFBridgingRelease(TISCreateInputSourceList(NULL, true));
    for (id value in sources) {
        TISInputSourceRef source = (__bridge TISInputSourceRef)value;
        if ([sourceProperty(source, kTISPropertyInputSourceID) isEqual:identifier]) {
            CFRetain(source);
            return source;
        }
    }
    return NULL;
}

static BOOL guard(pid_t expectedPID, NSString *expectedSource) {
    pid_t front = NSWorkspace.sharedWorkspace.frontmostApplication.processIdentifier;
    TISInputSourceRef current = TISCopyCurrentKeyboardInputSource();
    BOOL unchanged = current && [sourceProperty(current, kTISPropertyInputSourceID) isEqual:expectedSource];
    if (current) CFRelease(current);
    if (front != expectedPID || !unchanged) {
        fprintf(stderr, "foreground or selected source changed; refusing mutation\n");
        return NO;
    }
    return YES;
}

static int mutate(int argc, const char *argv[]) {
    if (argc != 5) return 2;
    NSString *operation = @(argv[1]), *identifier = @(argv[2]);
    pid_t pid = (pid_t)strtol(argv[3], NULL, 10);
    if (pid <= 0 || !guard(pid, @(argv[4]))) return 3;
    TISInputSourceRef source = findSource(identifier);
    if (!source) { fprintf(stderr, "input source absent\n"); return 1; }
    OSStatus status = paramErr;
    if ([operation isEqual:@"--enable"]) status = TISEnableInputSource(source);
    if ([operation isEqual:@"--disable"]) status = TISDisableInputSource(source);
    if ([operation isEqual:@"--select"]) status = TISSelectInputSource(source);
    CFRelease(source);
    if (status != noErr) fprintf(stderr, "TIS operation failed: %d\n", (int)status);
    return status == noErr ? 0 : 1;
}

static int restorePreferences(const char *path, const char *expectedPath, pid_t pid, NSString *selected) {
    if (!guard(pid, selected)) return 3;
    NSDictionary *baseline = [NSDictionary dictionaryWithContentsOfFile:@(path)];
    if (![baseline[@"format"] isEqual:@1]) return 2;
    NSDictionary *expected = [NSDictionary dictionaryWithContentsOfFile:@(expectedPath)];
    NSArray *names = @[@"preferencesAnyHost", @"preferencesCurrentHost"];
    NSMutableArray *plans = [NSMutableArray array];
    for (NSString *name in names) {
        CFStringRef host = [name isEqual:names[0]] ? kCFPreferencesAnyHost : kCFPreferencesCurrentHost;
        NSDictionary *before = baseline[name], *current = preferences(host);
        if (!before || ![current isEqual:expected[name]]) {
            fprintf(stderr, "preferences changed independently; refusing restoration\n");
            return 3;
        }
        NSSet *sourceKeys = [NSSet setWithArray:@[@"AppleEnabledInputSources", @"AppleSelectedInputSources",
            @"AppleCurrentKeyboardLayoutInputSourceID", @"AppleInputSourceHistory", @"AppleInputSourceUpdateTime"]];
        NSMutableSet *keys = [NSMutableSet setWithArray:before.allKeys];
        [keys addObjectsFromArray:current.allKeys];
        NSMutableDictionary *restore = [NSMutableDictionary dictionary];
        NSMutableArray *removed = [NSMutableArray array];
        for (NSString *key in keys) {
            if ([before[key] isEqual:current[key]]) continue;
            if (![sourceKeys containsObject:key]) {
                fprintf(stderr, "unrecognized preference changed; preserving it and baseline: %s\n", key.UTF8String);
                return 3;
            }
            if (before[key]) restore[key] = before[key]; else [removed addObject:key];
        }
        [plans addObject:@{@"restore": restore, @"remove": removed}];
    }
    // Validate both scopes before writing either; never partially restore after
    // discovering an unknown change in the second scope.
    if (!guard(pid, selected)) return 3;
    for (NSUInteger i = 0; i < names.count; i++) {
        CFStringRef host = i == 0 ? kCFPreferencesAnyHost : kCFPreferencesCurrentHost;
        if (![preferences(host) isEqual:expected[names[i]]]) return 3;
    }
    for (NSUInteger i = 0; i < names.count; i++) {
        CFStringRef host = i == 0 ? kCFPreferencesAnyHost : kCFPreferencesCurrentHost;
        CFPreferencesSetMultiple((__bridge CFDictionaryRef)plans[i][@"restore"], (__bridge CFArrayRef)plans[i][@"remove"],
            CFSTR("com.apple.HIToolbox"), kCFPreferencesCurrentUser, host);
        if (!CFPreferencesSynchronize(CFSTR("com.apple.HIToolbox"), kCFPreferencesCurrentUser, host)) return 1;
        if (![preferences(host) isEqual:baseline[names[i]]]) return 1;
    }
    return 0;
}

int main(int argc, const char *argv[]) {
    @autoreleasepool {
        if (argc == 6 && strcmp(argv[1], "--restore-preferences") == 0)
            return restorePreferences(argv[2], argv[3], (pid_t)strtol(argv[4], NULL, 10), @(argv[5]));
        if (argc > 1 && (strcmp(argv[1], "--enable") == 0 || strcmp(argv[1], "--disable") == 0 || strcmp(argv[1], "--select") == 0))
            return mutate(argc, argv);
        if (argc != 1 && !(argc == 3 && strcmp(argv[1], "--snapshot") == 0) && !(argc == 2 && strcmp(argv[1], "--private-state") == 0)) {
            fprintf(stderr, "usage: input-sources [--snapshot NEW_PRIVATE_PLIST]\n");
            return 2;
        }
        NSArray *sources = CFBridgingRelease(TISCreateInputSourceList(NULL, true));
        NSMutableArray *records = [NSMutableArray array];
        for (id source in sources) [records addObject:sourceRecord((__bridge TISInputSourceRef)source)];
        TISInputSourceRef current = TISCopyCurrentKeyboardInputSource();
        if (!current) { fprintf(stderr, "current keyboard source unavailable\n"); return 1; }
        TISInputSourceRef layout = TISCopyCurrentKeyboardLayoutInputSource();
        NSString *layoutID = layout ? sourceProperty(layout, kTISPropertyInputSourceID) : nil;
        if (!layoutID) { if (layout) CFRelease(layout); CFRelease(current); return 1; }
        NSDictionary *snapshot = @{
            @"format": @1, @"created": [NSDate date],
            @"foregroundPID": @(NSWorkspace.sharedWorkspace.frontmostApplication.processIdentifier),
            @"selected": sourceRecord(current), @"sources": records, @"keyboardLayoutID": layoutID,
            @"preferencesAnyHost": preferences(kCFPreferencesAnyHost),
            @"preferencesCurrentHost": preferences(kCFPreferencesCurrentHost)
        };
        CFRelease(current);
        CFRelease(layout);
        NSError *error = nil;
        if (argc == 2) {
            NSData *data = [NSPropertyListSerialization dataWithPropertyList:snapshot format:NSPropertyListXMLFormat_v1_0 options:0 error:&error];
            if (!data) return 1;
            fwrite(data.bytes, 1, data.length, stdout);
            return 0;
        }
        if (argc == 3) {
            NSData *data = [NSPropertyListSerialization dataWithPropertyList:snapshot format:NSPropertyListXMLFormat_v1_0 options:0 error:&error];
            if (!data) { fprintf(stderr, "%s\n", error.description.UTF8String); return 1; }
            // Never overwrite an earlier restoration baseline.
            int fd = open(argv[2], O_WRONLY | O_CREAT | O_EXCL, 0600);
            if (fd < 0) { perror("snapshot"); return 1; }
            const char *bytes = data.bytes;
            size_t remaining = data.length;
            while (remaining) {
                ssize_t count = write(fd, bytes, remaining);
                if (count <= 0) { perror("write snapshot"); close(fd); return 1; }
                bytes += count; remaining -= (size_t)count;
            }
            int status = fsync(fd);
            close(fd);
            if (status != 0) { perror("sync snapshot"); return 1; }
        }
        // Persisted preferences stay in the private baseline, not console output.
        NSDictionary *inventory = @{@"selected": snapshot[@"selected"], @"sources": records,
            @"foregroundPID": @(NSWorkspace.sharedWorkspace.frontmostApplication.processIdentifier)};
        NSData *json = [NSJSONSerialization dataWithJSONObject:inventory options:NSJSONWritingPrettyPrinted error:&error];
        if (!json) { fprintf(stderr, "%s\n", error.description.UTF8String); return 1; }
        fwrite(json.bytes, 1, json.length, stdout);
        putchar('\n');
        return 0;
    }
}
