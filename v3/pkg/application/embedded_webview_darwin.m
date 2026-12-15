//go:build darwin && !ios && !server && !gpuview
#include "embedded_webview_native.h"
#import <Cocoa/Cocoa.h>
#import <QuartzCore/QuartzCore.h>
#import <WebKit/WebKit.h>

@interface FluidUIEmbeddedBrowser : NSView <WKNavigationDelegate, WKUIDelegate>
@property(nonatomic, retain) WKWebView *browser;
@property(nonatomic, retain) NSArray<NSValue *> *regions;
@property(nonatomic) uintptr_t owner;
@property(nonatomic) double radius;
@end
@implementation FluidUIEmbeddedBrowser
- (BOOL)isFlipped {
  return YES;
}
- (NSView *)hitTest:(NSPoint)point {
  NSPoint local = [self convertPoint:point fromView:self.superview];
  if (self.hidden || !NSPointInRect(local, self.bounds))
    return nil;
  BOOL inside = NO;
  for (NSValue *value in self.regions)
    if (NSPointInRect(local, value.rectValue)) {
      inside = YES;
      break;
    }
  if (!inside)
    return nil;
  NSBezierPath *round = [NSBezierPath bezierPathWithRoundedRect:self.bounds
                                                        xRadius:self.radius
                                                        yRadius:self.radius];
  return [round containsPoint:local] ? [super hitTest:point] : nil;
}
- (void)webView:(WKWebView *)view
    decidePolicyForNavigationAction:(WKNavigationAction *)action
                    decisionHandler:(void (^)(WKNavigationActionPolicy))decide {
  BOOL allowed =
      self.owner &&
      fluiduiWebNavigation(self.owner,
                          (char *)action.request.URL.absoluteString.UTF8String);
  decide(allowed ? WKNavigationActionPolicyAllow
                 : WKNavigationActionPolicyCancel);
}
- (void)webView:(WKWebView *)view
    decidePolicyForNavigationResponse:(WKNavigationResponse *)response
                      decisionHandler:
                          (void (^)(WKNavigationResponsePolicy))decide {
  decide(response.canShowMIMEType ? WKNavigationResponsePolicyAllow
                                  : WKNavigationResponsePolicyCancel);
}
- (void)webView:(WKWebView *)view
    didFinishNavigation:(WKNavigation *)navigation {
  if (self.owner)
    fluiduiWebLoaded(self.owner, NULL);
}
- (void)webView:(WKWebView *)view
    didFailNavigation:(WKNavigation *)navigation
            withError:(NSError *)error {
  if (self.owner)
    fluiduiWebLoaded(self.owner, (char *)error.localizedDescription.UTF8String);
}
- (void)webView:(WKWebView *)view
    didFailProvisionalNavigation:(WKNavigation *)navigation
                       withError:(NSError *)error {
  if (self.owner && error.code != NSURLErrorCancelled)
    fluiduiWebLoaded(self.owner, (char *)error.localizedDescription.UTF8String);
}
- (WKWebView *)webView:(WKWebView *)view
    createWebViewWithConfiguration:(WKWebViewConfiguration *)config
               forNavigationAction:(WKNavigationAction *)action
                    windowFeatures:(WKWindowFeatures *)features {
  return nil;
}
- (void)webView:(WKWebView *)view
    runJavaScriptAlertPanelWithMessage:(NSString *)message
                      initiatedByFrame:(WKFrameInfo *)frame
                     completionHandler:(void (^)(void))completion {
  completion();
}
- (void)webView:(WKWebView *)view
    runJavaScriptConfirmPanelWithMessage:(NSString *)message
                        initiatedByFrame:(WKFrameInfo *)frame
                       completionHandler:(void (^)(BOOL))completion {
  completion(NO);
}
- (void)webView:(WKWebView *)view
    runJavaScriptTextInputPanelWithPrompt:(NSString *)prompt
                              defaultText:(NSString *)text
                         initiatedByFrame:(WKFrameInfo *)frame
                        completionHandler:(void (^)(NSString *))completion {
  completion(nil);
}
- (void)webView:(WKWebView *)view
    runOpenPanelWithParameters:(WKOpenPanelParameters *)params
              initiatedByFrame:(WKFrameInfo *)frame
             completionHandler:(void (^)(NSArray<NSURL *> *))completion {
  completion(nil);
}
- (void)webView:(WKWebView *)view
    requestMediaCapturePermissionForOrigin:(WKSecurityOrigin *)origin
                          initiatedByFrame:(WKFrameInfo *)frame
                                      type:(WKMediaCaptureType)type
                           decisionHandler:
                               (void (^)(WKPermissionDecision))decision
    API_AVAILABLE(macos(12.0)) {
  decision(WKPermissionDecisionDeny);
}
- (void)webView:(WKWebView *)view
    requestDeviceOrientationAndMotionPermissionForOrigin:
        (WKSecurityOrigin *)origin
                                        initiatedByFrame:(WKFrameInfo *)frame
                                         decisionHandler:
                                             (void (^)(WKPermissionDecision))
                                                 decision
    API_AVAILABLE(macos(12.0)) {
  decision(WKPermissionDecisionDeny);
}
- (void)webView:(WKWebView *)view
    requestGeolocationPermissionForOrigin:(WKSecurityOrigin *)origin
                         initiatedByFrame:(WKFrameInfo *)frame
                          decisionHandler:
                              (void (^)(WKPermissionDecision))decision
    API_AVAILABLE(macos(12.0)) {
  decision(WKPermissionDecisionDeny);
}
- (void)dealloc {
  [_browser release];
  [_regions release];
  [super dealloc];
}
@end

void *fluidui_web_new(void *window, uintptr_t owner, int javascript) {
  NSView *parent = [(NSWindow *)window contentView];
  FluidUIEmbeddedBrowser *container =
      [[FluidUIEmbeddedBrowser alloc] initWithFrame:NSMakeRect(0, 0, 1, 1)];
  container.owner = owner;
  container.hidden = YES;
  container.wantsLayer = YES;
  WKWebViewConfiguration *config = [[WKWebViewConfiguration alloc] init];
  config.websiteDataStore = [WKWebsiteDataStore nonPersistentDataStore];
  config.preferences.javaScriptEnabled = javascript != 0;
  config.preferences.javaScriptCanOpenWindowsAutomatically = NO;
  WKWebView *browser = [[WKWebView alloc] initWithFrame:container.bounds
                                          configuration:config];
  [config release];
  browser.navigationDelegate = container;
  browser.UIDelegate = container;
  browser.autoresizingMask = NSViewWidthSizable | NSViewHeightSizable;
  container.browser = browser;
  [container addSubview:browser];
  [browser release];
  [parent addSubview:container];
  return container;
}
void fluidui_web_layout(void *view, FluidUIWebRect bounds, FluidUIWebRect *clips,
                       int count, double radius) {
  FluidUIEmbeddedBrowser *v = view;
  NSView *parent = v.superview;
  double y = parent.isFlipped
                 ? bounds.y
                 : parent.bounds.size.height - bounds.y - bounds.height;
  v.frame =
      NSMakeRect(bounds.x, y, MAX(0, bounds.width), MAX(0, bounds.height));
  v.radius = MAX(0, MIN(radius, MIN(bounds.width, bounds.height) / 2.0));
  NSMutableArray *regions = [NSMutableArray arrayWithCapacity:count];
  CGMutablePathRef path = CGPathCreateMutable();
  for (int i = 0; i < count; i++) {
    NSRect r =
        NSMakeRect(clips[i].x, clips[i].y, clips[i].width, clips[i].height);
    [regions addObject:[NSValue valueWithRect:r]];
    CGPathAddRect(path, NULL, r);
  }
  v.regions = regions;
  CAShapeLayer *mask = [CAShapeLayer layer];
  mask.path = path;
  CGPathRelease(path);
  v.layer.mask = mask;
  v.browser.wantsLayer = YES;
  v.browser.layer.cornerRadius = v.radius;
  v.browser.layer.masksToBounds = YES;
  v.hidden = count == 0 || bounds.width <= 0 || bounds.height <= 0;
}
void fluidui_web_navigate(void *view, const char *url) {
  FluidUIEmbeddedBrowser *v = view;
  [v.browser
      loadRequest:[NSURLRequest
                      requestWithURL:
                          [NSURL URLWithString:[NSString
                                                   stringWithUTF8String:url]]]];
}
void fluidui_web_html(void *view, const char *html) {
  FluidUIEmbeddedBrowser *v = view;
  [v.browser loadHTMLString:[NSString stringWithUTF8String:html] baseURL:nil];
}
void fluidui_web_focus(void *view) {
  FluidUIEmbeddedBrowser *v = view;
  if (!v.hidden)
    [v.window makeFirstResponder:v.browser];
}
void fluidui_web_evaluate(void *view, const char *script, uintptr_t request) {
  FluidUIEmbeddedBrowser *v = view;
  [v.browser
      evaluateJavaScript:[NSString stringWithUTF8String:script]
       completionHandler:^(id result, NSError *error) {
         if (error) {
           fluiduiWebEvaluated(request, NULL,
                              (char *)error.localizedDescription.UTF8String);
           return;
         }
         if (!result || result == [NSNull null]) {
           fluiduiWebEvaluated(request, "null", NULL);
           return;
         }
         NSData *data = [NSJSONSerialization
             dataWithJSONObject:result
                        options:NSJSONWritingFragmentsAllowed
                          error:&error];
         NSString *json =
             data ? [[[NSString alloc] initWithData:data
                                           encoding:NSUTF8StringEncoding]
                        autorelease]
                  : nil;
         fluiduiWebEvaluated(
             request, (char *)json.UTF8String,
             error ? (char *)error.localizedDescription.UTF8String : NULL);
       }];
}
void fluidui_web_close(void *view) {
  FluidUIEmbeddedBrowser *v = view;
  v.owner = 0;
  v.browser.navigationDelegate = nil;
  v.browser.UIDelegate = nil;
  [v.browser stopLoading];
  [v removeFromSuperview];
  [v release];
}
