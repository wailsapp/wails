#import <XCTest/XCTest.h>
#import <XCUIAutomation/XCUIAutomation.h>
@interface MobileSafariInput : XCTestCase
@property BOOL checkKeyboardVisibility;
@property CGFloat caretInset;
@property CGFloat inputHeight;
@property CGFloat caretHeight;
@end
@implementation MobileSafariInput
- (NSDictionary *)state {
    __block NSDictionary *value;
    XCTestExpectation *response = [self expectationWithDescription:@"Owned telemetry"];
    [[[NSURLSession sharedSession] dataTaskWithURL:[NSURL URLWithString:@"http://127.0.0.1:8849/__audit/latest"] completionHandler:^(NSData *data, NSURLResponse *r, NSError *error) {
        if (data) value = [NSJSONSerialization JSONObjectWithData:data options:0 error:nil];
        [response fulfill];
    }] resume];
    [self waitForExpectations:@[response] timeout:5];
    return value;
}
- (NSDictionary *)widget:(NSString *)identifier state:(NSDictionary *)state {
    for (NSDictionary *w in state[@"widgets"]) if ([w[@"id"] isEqual:identifier]) return w;
    return nil;
}
- (NSDictionary *)wait:(BOOL (^)(NSDictionary *))predicate {
    NSDate *end=[NSDate dateWithTimeIntervalSinceNow:40];
    while ([end timeIntervalSinceNow]>0) {
        NSDictionary *s=[self state]; if (predicate(s)) return s;
        [NSThread sleepForTimeInterval:0.2];
    }
    XCTFail(@"FluidUI model condition timed out");return @{};
}
- (void)capture:(XCUIApplication *)app name:(NSString *)name {
    XCTAttachment *a=[XCTAttachment attachmentWithScreenshot:[XCUIScreen mainScreen].screenshot];a.name=name;a.lifetime=XCTAttachmentLifetimeKeepAlways;[self addAttachment:a];
    XCTAttachment *s=[XCTAttachment attachmentWithString:app.debugDescription];s.name=[name stringByAppendingString:@"-hierarchy"];s.lifetime=XCTAttachmentLifetimeKeepAlways;[self addAttachment:s];
}
- (void)runNativeKeyboardDark:(BOOL)dark lifecycle:(BOOL)lifecycle {
    self.continueAfterFailure=NO;
    XCUIApplication *safari=[[XCUIApplication alloc] initWithBundleIdentifier:@"com.apple.mobilesafari"];
    [safari launch];
    XCTAssertTrue([safari waitForState:XCUIApplicationStateRunningForeground timeout:20]);
    XCUIElement *address=safari.textFields[@"Address"];
    XCTAssertTrue([address waitForExistenceWithTimeout:10]);[address tap];
    [safari typeText:[NSString stringWithFormat:@"http://127.0.0.1:8849/?section=shared-controls&test=1&theme=%@\n",dark?@"dark":@"light"]];
    NSDictionary *ready=[self wait:^BOOL(NSDictionary *s){return [self widget:@"shared-name" state:s]!=nil;}];
    XCTAssertEqual([[self state][@"dark"] boolValue],dark);
    [self capture:safari name:dark?@"fluidui-ios-loaded-dark":@"fluidui-ios-loaded-light"];
    NSLog(@"FLUIDUI_IOS_READY %@",ready);
    XCUIElement *tipClose=safari.popovers.buttons[@"Close"].firstMatch;
    if (tipClose.exists) [tipClose tap];
    XCUIElement *web=safari.otherElements[@"FluidUI · Borealis"].firstMatch;
    XCTAssertTrue(web.exists);
    XCTAssertEqualWithAccuracy(web.frame.size.width,[ready[@"dom"][@"innerWidth"] doubleValue],1);
    XCTAssertEqualWithAccuracy(web.frame.size.height,[ready[@"dom"][@"innerHeight"] doubleValue],1);
    NSDictionary *bounds=[self widget:@"shared-name" state:ready][@"bounds"];
    CGFloat x=[bounds[@"X"] doubleValue]+[bounds[@"W"] doubleValue]*0.75;
    CGFloat y=[bounds[@"Y"] doubleValue]+[bounds[@"H"] doubleValue]*0.5;
    NSLog(@"FLUIDUI_IOS_TAP webFrame=%@ css=%g,%g",NSStringFromCGRect(web.frame),x,y);
    XCUICoordinate *point=[[web coordinateWithNormalizedOffset:CGVectorMake(0,0)] coordinateWithOffset:CGVectorMake(x,y)];
    [point tap];
    NSDictionary *focused=[self wait:^BOOL(NSDictionary *s){return [[self widget:@"shared-name" state:s][@"focused"] boolValue] && [s[@"selection"][1] integerValue]==16;}];
    [self capture:safari name:@"fluidui-ios-focused"];
    XCTAssertTrue([safari.keyboards.firstMatch waitForExistenceWithTimeout:10]);
    XCTAssertEqual([focused[@"selection"][1] integerValue],16);
    [safari typeText:@"\b\b\b\b\b\b\b\b\b\b\b\b\b\b\b\biOS café"];
    NSDictionary *typed=[self wait:^BOOL(NSDictionary *s){return [[self widget:@"shared-name" state:s][@"text"] isEqual:@"iOS café"];}];
    [self capture:safari name:dark?@"fluidui-ios-typed-dark":@"fluidui-ios-typed-light"];
    NSLog(@"FLUIDUI_IOS_INPUT_PASS %@",typed);
    if (self.checkKeyboardVisibility) {
        NSDictionary *input=[self widget:@"shared-name" state:typed];
        self.caretInset=[typed[@"dom"][@"caret"][@"y"] doubleValue]-[input[@"bounds"][@"Y"] doubleValue];
        self.inputHeight=[input[@"bounds"][@"H"] doubleValue];
        self.caretHeight=[typed[@"dom"][@"caret"][@"height"] doubleValue];
        XCTAssertEqual([typed[@"dom"][@"scroll"][1] doubleValue],0);
    }
    if (lifecycle) [self checkLifecycle:safari dark:dark];
    [safari terminate];
}
- (void)testLightNativeKeyboard { [self runNativeKeyboardDark:NO lifecycle:NO]; }
- (void)testDarkNativeKeyboard { [self runNativeKeyboardDark:YES lifecycle:NO]; }
- (NSDictionary *)graphicsCommand:(NSString *)action {
    __block NSDictionary *result;
    XCTestExpectation *response = [self expectationWithDescription:@"Owned graphics command"];
    NSMutableURLRequest *request = [NSMutableURLRequest requestWithURL:[NSURL URLWithString:@"http://127.0.0.1:8849/__audit/graphics"]];
    request.HTTPMethod = @"POST";
    [request setValue:@"application/json" forHTTPHeaderField:@"Content-Type"];
    request.HTTPBody = [NSJSONSerialization dataWithJSONObject:@{@"action":action} options:0 error:nil];
    [[[NSURLSession sharedSession] dataTaskWithRequest:request completionHandler:^(NSData *data, NSURLResponse *r, NSError *error) {
        if (data) result = [NSJSONSerialization JSONObjectWithData:data options:0 error:nil];
        [response fulfill];
    }] resume];
    [self waitForExpectations:@[response] timeout:5];
    XCTAssertNotNil(result[@"id"]);
    return result;
}
- (void)assertRetained:(NSDictionary *)state identity:(NSString *)identity {
    XCTAssertEqualObjects([self widget:@"shared-name" state:state][@"text"], @"iOS café");
    XCTAssertEqualObjects(state[@"graphicsAudit"][@"pageID"], identity);
    XCTAssertEqual([state[@"selection"][0] integerValue], 8);
    XCTAssertEqual([state[@"selection"][1] integerValue], 8);
    XCTAssertEqualObjects(state[@"graphicsAudit"][@"error"], [NSNull null]);
}
- (void)waitForScreenOrientation:(XCUIApplication *)safari landscape:(BOOL)landscape {
    UIDeviceOrientation expected = landscape ? UIDeviceOrientationLandscapeLeft : UIDeviceOrientationPortrait;
    XCTAssertEqual([XCUIDevice sharedDevice].orientation, expected);
    NSDate *deadline = [NSDate dateWithTimeIntervalSinceNow:10];
    NSData *previous;
    while ([deadline timeIntervalSinceNow] > 0) {
        XCUIScreenshot *screen = [XCUIScreen mainScreen].screenshot;
        NSData *pixels = screen.PNGRepresentation;
        if (previous && [pixels isEqualToData:previous]) {
            NSLog(@"FLUIDUI_IOS_SETTLED orientation=%ld frame=%@ imageSize=%@ imageOrientation=%ld", (long)expected,
                  NSStringFromCGRect(safari.frame), NSStringFromCGSize(screen.image.size), (long)screen.image.imageOrientation);
            return;
        }
        previous = pixels;
        [NSThread sleepForTimeInterval:0.1];
    }
    XCTFail(@"Native screen did not settle after requested orientation");
}
- (void)checkLifecycle:(XCUIApplication *)safari dark:(BOOL)dark {
    NSDictionary *initial = [self wait:^BOOL(NSDictionary *s) { return [s[@"graphicsAudit"][@"available"] boolValue]; }];
    NSString *identity = initial[@"graphicsAudit"][@"pageID"];
    NSInteger portraitWidth = [initial[@"dom"][@"innerWidth"] integerValue];
    NSInteger generation = [initial[@"graphicsGeneration"] integerValue];
    [XCUIDevice sharedDevice].orientation = UIDeviceOrientationLandscapeLeft;
    NSDictionary *landscape = [self wait:^BOOL(NSDictionary *s) { return [s[@"dom"][@"innerWidth"] integerValue] > portraitWidth; }];
    [self waitForScreenOrientation:safari landscape:YES];
    NSInteger landscapeSequence = [[self state][@"auditSequence"] integerValue];
    landscape = [self wait:^BOOL(NSDictionary *s) {
        return [s[@"auditSequence"] integerValue] > landscapeSequence && [s[@"dom"][@"innerWidth"] integerValue] > portraitWidth;
    }];
    [self assertRetained:landscape identity:identity];
    [self capture:safari name:dark?@"lifecycle-landscape-dark":@"lifecycle-landscape-light"];
    if (self.checkKeyboardVisibility) [self checkKeyboard:safari state:landscape];
    [XCUIDevice sharedDevice].orientation = UIDeviceOrientationPortrait;
    NSDictionary *portrait = [self wait:^BOOL(NSDictionary *s) { return [s[@"dom"][@"innerWidth"] integerValue] == portraitWidth; }];
    [self waitForScreenOrientation:safari landscape:NO];
    NSInteger portraitSequence = [[self state][@"auditSequence"] integerValue];
    portrait = [self wait:^BOOL(NSDictionary *s) {
        return [s[@"auditSequence"] integerValue] > portraitSequence && [s[@"dom"][@"innerWidth"] integerValue] == portraitWidth;
    }];
    [self assertRetained:portrait identity:identity];
    for (NSInteger cycle = 1; cycle <= 2; cycle++) {
        NSInteger loss = [[self graphicsCommand:@"lose"][@"id"] integerValue];
        [self wait:^BOOL(NSDictionary *s) {
            return [s[@"graphicsAudit"][@"ack"] integerValue] == loss && [s[@"graphicsAudit"][@"lost"] integerValue] == cycle;
        }];
        NSInteger restore = [[self graphicsCommand:@"restore"][@"id"] integerValue];
        NSDictionary *restored = [self wait:^BOOL(NSDictionary *s) {
            return [s[@"graphicsAudit"][@"ack"] integerValue] == restore && [s[@"graphicsGeneration"] integerValue] == generation + cycle;
        }];
        [self assertRetained:restored identity:identity];
        [self capture:safari name:[NSString stringWithFormat:@"lifecycle-restored-%@-%ld", dark?@"dark":@"light", (long)cycle]];
    }
    XCTAssertTrue(safari.keyboards.firstMatch.exists);
    [safari typeText:@"!"];
    NSDictionary *edited = [self wait:^BOOL(NSDictionary *s) { return [[self widget:@"shared-name" state:s][@"text"] isEqual:@"iOS café!"]; }];
    XCTAssertEqualObjects(edited[@"graphicsAudit"][@"pageID"], identity);
    NSLog(@"FLUIDUI_IOS_LIFECYCLE_PASS %@", edited);
    if (self.checkKeyboardVisibility) {
        XCUIElement *done=safari.toolbars.buttons[@"Done"].firstMatch;
        XCTAssertTrue(done.exists); [done tap];
        NSDictionary *dismissed=[self wait:^BOOL(NSDictionary *s){
            return [s[@"dom"][@"viewport"][@"height"] doubleValue]==[s[@"dom"][@"innerHeight"] doubleValue] &&
                ![s[@"dom"][@"active"] isEqual:@"TEXTAREA"];
        }];
        XCTAssertEqualObjects([self widget:@"shared-name" state:dismissed][@"text"],@"iOS café!");
        NSLog(@"FLUIDUI_IOS_KEYBOARD_DISMISSED %@",dismissed);
        [self capture:safari name:@"keyboard-dismissed"];
    }
}
// The portrait measurement supplies the text inset; DOM caret positions after
// pan cannot be subtracted from unshifted widget bounds. Native AX geometry
// independently locates the rendered editor for the post-pan edge hit.
- (void)tapInput:(XCUIApplication *)safari state:(NSDictionary *)state start:(BOOL)start topEdge:(BOOL)topEdge {
    NSDictionary *bounds=[self widget:@"shared-name" state:state][@"bounds"];
    NSDictionary *caret=state[@"dom"][@"caret"];
    XCTAssertEqualWithAccuracy([bounds[@"H"] doubleValue],self.inputHeight,0.01);
    XCTAssertEqualWithAccuracy([caret[@"height"] doubleValue],self.caretHeight,0.01);
    XCUIElement *editor=safari.textViews.firstMatch;
    XCTAssertTrue(editor.exists);
    CGRect frame=editor.frame;
    CGFloat x=frame.origin.x+[bounds[@"X"] doubleValue]-[caret[@"x"] doubleValue];
    x+=start?12:[bounds[@"W"] doubleValue]-12;
    CGFloat y=topEdge?frame.origin.y-self.caretInset+2:frame.origin.y+self.caretHeight/2;
    NSLog(@"FLUIDUI_IOS_INPUT_TAP editor=%@ point=%g,%g edge=%d",NSStringFromCGRect(frame),x,y,topEdge);
    [[[safari coordinateWithNormalizedOffset:CGVectorMake(0,0)] coordinateWithOffset:CGVectorMake(x,y)] tap];
}
- (void)checkKeyboard:(XCUIApplication *)safari state:(NSDictionary *)landscape {
    NSDictionary *editor=landscape[@"dom"][@"editor"], *viewport=landscape[@"dom"][@"viewport"];
    XCTAssertEqualWithAccuracy([viewport[@"scale"] doubleValue],1,0.001);
    XCTAssertGreaterThanOrEqual([editor[@"top"] doubleValue],[viewport[@"offsetTop"] doubleValue]);
    XCTAssertLessThanOrEqual([editor[@"top"] doubleValue]+self.caretHeight,
        [viewport[@"offsetTop"] doubleValue]+[viewport[@"height"] doubleValue]+0.5);
    [self tapInput:safari state:landscape start:YES topEdge:NO];
    [self wait:^BOOL(NSDictionary *s){ return [[self widget:@"shared-name" state:s][@"focused"] boolValue] &&
        [s[@"selection"][0] integerValue]==0 && [s[@"selection"][1] integerValue]==0; }];
    [safari typeText:@"Z"];
    [self wait:^BOOL(NSDictionary *s){ return [[self widget:@"shared-name" state:s][@"text"] isEqual:@"ZiOS café"]; }];
    [safari typeText:@"\b"];
    [self wait:^BOOL(NSDictionary *s){ return [[self widget:@"shared-name" state:s][@"text"] isEqual:@"iOS café"]; }];
    [self capture:safari name:@"keyboard-after-edit"];
    NSDictionary *afterEdit=[self state];
    [self tapInput:safari state:afterEdit start:NO topEdge:YES];
    NSDictionary *retapped=[self wait:^BOOL(NSDictionary *s){ return [[self widget:@"shared-name" state:s][@"focused"] boolValue] &&
        [s[@"selection"][0] integerValue]==8 && [s[@"selection"][1] integerValue]==8; }];
    NSLog(@"FLUIDUI_IOS_KEYBOARD_EDGE_PASS %@",retapped);
}
- (void)testLightKeyboardVisibility { self.checkKeyboardVisibility=YES; [self runNativeKeyboardDark:NO lifecycle:YES]; }
- (void)testDarkKeyboardVisibility { self.checkKeyboardVisibility=YES; [self runNativeKeyboardDark:YES lifecycle:YES]; }
- (void)testLightLifecycle { [self runNativeKeyboardDark:NO lifecycle:YES]; }
- (void)testDarkLifecycle { [self runNativeKeyboardDark:YES lifecycle:YES]; }
- (void)testEngineProtocol {
    self.continueAfterFailure=NO;
    XCUIApplication *safari=[[XCUIApplication alloc] initWithBundleIdentifier:@"com.apple.mobilesafari"];
    [safari launch];
    XCTAssertTrue([safari waitForState:XCUIApplicationStateRunningForeground timeout:20]);
    XCUIElement *address=safari.textFields[@"Address"];
    XCTAssertTrue([address waitForExistenceWithTimeout:10]);[address tap];
    [safari typeText:@"http://127.0.0.1:8849/engine-tests\n"];
    NSDictionary *report=[self wait:^BOOL(NSDictionary *s){return [s[@"engineProtocol"] boolValue];}];
    NSLog(@"FLUIDUI_IOS_ENGINE_PROTOCOL_RESULT %@",report);
    XCTAssertEqual([report[@"exit"] integerValue],0);
    XCTAssertTrue([report[@"coarse"] boolValue]);
    NSLog(@"FLUIDUI_IOS_ENGINE_PROTOCOL %@",report);
    [self capture:safari name:@"fluidui-ios-engine-protocol"];
    [safari terminate];
}
@end
