//go:build ios

#import <QuartzCore/QuartzCore.h>
#import <UIKit/UIKit.h>

#include "editor_ios.h"
#include "surface_ios.h"

// Go side, in surface_ios.go.
extern void wailsuiTouch(uintptr_t handle, uintptr_t touch, int phase, double x, double y);
extern void wailsuiWake(uintptr_t handle);
extern void wailsuiTick(uintptr_t handle);
extern void wailsuiKey(uintptr_t handle, long usage, bool down);
extern void wailsuiPointer(uintptr_t handle, double x, double y);
extern void wailsuiScroll(uintptr_t handle, double dx, double dy, uintptr_t phase, double timestamp);
extern bool wailsuiAccessibilityAction(uintptr_t handle, int32_t node, char *action);
extern bool wailsuiAcceptsFiles(uintptr_t handle);
extern void wailsuiKeyboard(uintptr_t handle, double width, double bottom);
extern void wailsuiDropFiles(uintptr_t handle, char *paths, int length, double x, double y);

// WailsuiAccessibilityElement is a node of the content's semantic tree, as
// VoiceOver reads it. What VoiceOver asks of it goes to the content.
@interface WailsuiAccessibilityElement : UIAccessibilityElement
@property(nonatomic, assign) int32_t nodeID;
@property(nonatomic, assign) uintptr_t handle;
@property(nonatomic, assign) BOOL scrollable;
@end

@implementation WailsuiAccessibilityElement

- (BOOL)request:(const char *)action {
	return self.handle != 0 && wailsuiAccessibilityAction(self.handle, self.nodeID, (char *)action);
}

- (BOOL)accessibilityActivate {
	return [self request:"activate"];
}

- (void)accessibilityIncrement {
	[self request:"scrollForward"];
}

- (void)accessibilityDecrement {
	[self request:"scrollBackward"];
}

// A three-finger swipe up shows what is below, as in a scroll view.
- (BOOL)accessibilityScroll:(UIAccessibilityScrollDirection)direction {
	if (!self.scrollable) {
		return NO;
	}
	BOOL forward = direction == UIAccessibilityScrollDirectionUp || direction == UIAccessibilityScrollDirectionLeft ||
		direction == UIAccessibilityScrollDirectionNext;
	if (![self request:forward ? "scrollForward" : "scrollBackward"]) {
		return NO;
	}
	UIAccessibilityPostNotification(UIAccessibilityPageScrolledNotification, nil);
	return YES;
}

@end

// WailsuiView is the view a GPU window draws in. The renderer adds its Metal layer to
// this view's layer. The view reports touches and size changes, and runs the display
// link that paces frames while something is animating.
@interface WailsuiView : UIView <UIDropInteractionDelegate>
@property(nonatomic, assign) uintptr_t handle;
@property(nonatomic, strong) CADisplayLink *link;
// The content's accessibility elements, in reading order, and by node.
@property(nonatomic, strong) NSArray<WailsuiAccessibilityElement *> *semanticElements;
@property(nonatomic, strong) NSMutableDictionary<NSNumber *, WailsuiAccessibilityElement *> *semanticNodes;
@end

@implementation WailsuiView

- (instancetype)initWithFrame:(CGRect)frame handle:(uintptr_t)handle {
	self = [super initWithFrame:frame];
	if (self) {
		_handle = handle;
		self.multipleTouchEnabled = YES;
		self.autoresizingMask = UIViewAutoresizingFlexibleWidth | UIViewAutoresizingFlexibleHeight;
		NSNotificationCenter *center = [NSNotificationCenter defaultCenter];
		for (NSNotificationName name in @[
			     UIApplicationDidBecomeActiveNotification, UIApplicationWillResignActiveNotification,
			     UIApplicationDidEnterBackgroundNotification, UIApplicationWillEnterForegroundNotification
		     ]) {
			[center addObserver:self selector:@selector(applicationStateChanged:) name:name object:nil];
		}
		[center addObserver:self selector:@selector(keyboardChanged:) name:UIKeyboardWillChangeFrameNotification object:nil];
		// A pointer that hovers moves the content's pointer. A trackpad's or a
		// mouse wheel's scrolling is a scroll, not a drag.
		UIHoverGestureRecognizer *hover = [[UIHoverGestureRecognizer alloc] initWithTarget:self action:@selector(hover:)];
		hover.cancelsTouchesInView = NO;
		[self addGestureRecognizer:hover];
		if (@available(iOS 13.4, *)) {
			UIPanGestureRecognizer *scroll = [[UIPanGestureRecognizer alloc] initWithTarget:self action:@selector(scroll:)];
			scroll.allowedScrollTypesMask = UIScrollTypeMaskAll;
			scroll.allowedTouchTypes = @[];
			scroll.cancelsTouchesInView = NO;
			[self addGestureRecognizer:scroll];
		}
		// Files from other applications, such as from Files on an iPad.
		[self addInteraction:[[UIDropInteraction alloc] initWithDelegate:self]];
		// The text view serving a text field takes the hardware keyboard while
		// the field has focus; the view takes it back when editing ends.
		[center addObserver:self selector:@selector(takeKeyboard) name:UITextViewTextDidEndEditingNotification object:nil];
	}
	return self;
}

- (void)applicationStateChanged:(NSNotification *)notification {
	wailsuiWake(self.handle);
}

// keyboardChanged reports what the software keyboard leaves of the view. One that is
// not across the whole view, such as an iPad's floating one, covers nothing of it.
- (void)keyboardChanged:(NSNotification *)notification {
	if (self.handle == 0 || !self.window) {
		return;
	}
	CGRect frame = [notification.userInfo[UIKeyboardFrameEndUserInfoKey] CGRectValue];
	CGRect keyboard = [self convertRect:[self.window convertRect:frame fromWindow:nil] fromView:self.window];
	CGFloat bottom = self.bounds.size.height;
	if (CGRectIntersectsRect(keyboard, self.bounds) && keyboard.size.width >= self.bounds.size.width) {
		bottom = MAX(0, CGRectGetMinY(keyboard));
	}
	wailsuiKeyboard(self.handle, self.bounds.size.width, bottom);
}

- (void)layoutSubviews {
	[super layoutSubviews];
	wailsuiWake(self.handle);
}

- (void)didMoveToWindow {
	[super didMoveToWindow];
	[self takeKeyboard];
	wailsuiWake(self.handle);
}

// MARK: Dropped files

- (BOOL)dropInteraction:(UIDropInteraction *)interaction canHandleSession:(id<UIDropSession>)session {
	return self.handle != 0 && wailsuiAcceptsFiles(self.handle) && [session hasItemsConformingToTypeIdentifiers:@[@"public.item"]];
}

- (UIDropProposal *)dropInteraction:(UIDropInteraction *)interaction sessionDidUpdate:(id<UIDropSession>)session {
	return [[UIDropProposal alloc] initWithDropOperation:UIDropOperationCopy];
}

// A dropped item's file lasts only while it is read, so each is copied into a
// folder of the drop's own in the temporary directory, whose paths the content
// is given once every item has arrived.
- (void)dropInteraction:(UIDropInteraction *)interaction performDrop:(id<UIDropSession>)session {
	CGPoint at = [session locationInView:self];
	NSString *folder = [NSTemporaryDirectory() stringByAppendingPathComponent:[@"wails-drops" stringByAppendingPathComponent:[NSUUID UUID].UUIDString]];
	[[NSFileManager defaultManager] createDirectoryAtPath:folder withIntermediateDirectories:YES attributes:nil error:nil];
	NSMutableArray<NSString *> *paths = [NSMutableArray array];
	dispatch_group_t group = dispatch_group_create();
	NSUInteger index = 0;
	for (UIDragItem *item in session.items) {
		NSItemProvider *provider = item.itemProvider;
		NSUInteger number = index++;
		NSString *type = provider.registeredTypeIdentifiers.firstObject;
		if (!type) {
			continue;
		}
		dispatch_group_enter(group);
		[provider loadFileRepresentationForTypeIdentifier:type completionHandler:^(NSURL *url, NSError *error) {
			if (url) {
				NSString *name = provider.suggestedName.length > 0 ? provider.suggestedName : url.lastPathComponent;
				if (url.pathExtension.length > 0 && name.pathExtension.length == 0) {
					name = [name stringByAppendingPathExtension:url.pathExtension];
				}
				NSString *path = [folder stringByAppendingPathComponent:[NSString stringWithFormat:@"%lu-%@", (unsigned long)number, name]];
				if ([[NSFileManager defaultManager] copyItemAtPath:url.path toPath:path error:nil]) {
					@synchronized(paths) {
						[paths addObject:path];
					}
				}
			}
			dispatch_group_leave(group);
		}];
	}
	dispatch_group_notify(group, dispatch_get_main_queue(), ^{
		if (self.handle == 0 || paths.count == 0) {
			return;
		}
		NSData *joined = [[paths componentsJoinedByString:[NSString stringWithFormat:@"%C", (unichar)0]] dataUsingEncoding:NSUTF8StringEncoding];
		wailsuiDropFiles(self.handle, (char *)joined.bytes, (int)joined.length, at.x, at.y);
	});
}

// MARK: Screen reader

// The view is not an element itself: VoiceOver reads the content's elements.
- (BOOL)isAccessibilityElement {
	return NO;
}

- (NSArray *)accessibilityElements {
	return self.semanticElements;
}

// MARK: Pointer

- (void)hover:(UIHoverGestureRecognizer *)gesture {
	CGPoint p = [gesture locationInView:self];
	wailsuiPointer(self.handle, p.x, p.y);
}

// scroll reports the scroll since the last, with the phase AppKit would give it,
// so that the content follows a trackpad's gesture as it does on a Mac.
- (void)scroll:(UIPanGestureRecognizer *)gesture {
	CGPoint p = [gesture locationInView:self];
	wailsuiPointer(self.handle, p.x, p.y);
	CGPoint t = [gesture translationInView:self];
	[gesture setTranslation:CGPointZero inView:self];
	uintptr_t phase = 0;
	switch (gesture.state) {
	case UIGestureRecognizerStateBegan:
		phase = wailsuiScrollBegan;
		break;
	case UIGestureRecognizerStateChanged:
		phase = wailsuiScrollChanged;
		break;
	case UIGestureRecognizerStateEnded:
		phase = wailsuiScrollEnded;
		break;
	case UIGestureRecognizerStateCancelled:
	case UIGestureRecognizerStateFailed:
		phase = wailsuiScrollCancelled;
		break;
	default:
		return;
	}
	wailsuiScroll(self.handle, t.x, t.y, phase, CACurrentMediaTime());
}

// MARK: Hardware keyboard

- (BOOL)canBecomeFirstResponder {
	return YES;
}

// takeKeyboard makes the view the first responder, so that a hardware
// keyboard's keys reach the content, unless a text view in it has them.
- (void)takeKeyboard {
	dispatch_async(dispatch_get_main_queue(), ^{
		if (!self.window || self.isFirstResponder) {
			return;
		}
		for (UIView *view in self.subviews) {
			if (view.isFirstResponder) {
				return;
			}
		}
		[self becomeFirstResponder];
	});
}

// reportPresses reports the keys among presses, and returns the presses that
// are not keys, for the responder chain.
- (NSSet<UIPress *> *)reportPresses:(NSSet<UIPress *> *)presses down:(bool)down {
	NSMutableSet<UIPress *> *rest = nil;
	for (UIPress *press in presses) {
		if (press.key) {
			wailsuiKey(self.handle, (long)press.key.keyCode, down);
			continue;
		}
		if (!rest) {
			rest = [NSMutableSet set];
		}
		[rest addObject:press];
	}
	return rest;
}

- (void)pressesBegan:(NSSet<UIPress *> *)presses withEvent:(UIPressesEvent *)event {
	NSSet<UIPress *> *rest = [self reportPresses:presses down:true];
	if (rest) {
		[super pressesBegan:rest withEvent:event];
	}
}

- (void)pressesEnded:(NSSet<UIPress *> *)presses withEvent:(UIPressesEvent *)event {
	NSSet<UIPress *> *rest = [self reportPresses:presses down:false];
	if (rest) {
		[super pressesEnded:rest withEvent:event];
	}
}

- (void)pressesCancelled:(NSSet<UIPress *> *)presses withEvent:(UIPressesEvent *)event {
	NSSet<UIPress *> *rest = [self reportPresses:presses down:false];
	if (rest) {
		[super pressesCancelled:rest withEvent:event];
	}
}

- (void)report:(NSSet<UITouch *> *)touches phase:(int)phase {
	for (UITouch *touch in touches) {
		CGPoint p = [touch locationInView:self];
		wailsuiTouch(self.handle, (uintptr_t)(__bridge void *)touch, phase, p.x, p.y);
	}
}

- (void)touchesBegan:(NSSet<UITouch *> *)touches withEvent:(UIEvent *)event {
	[self takeKeyboard];
	[self report:touches phase:wailsuiTouchDown];
}

- (void)touchesMoved:(NSSet<UITouch *> *)touches withEvent:(UIEvent *)event {
	[self report:touches phase:wailsuiTouchMoved];
}

- (void)touchesEnded:(NSSet<UITouch *> *)touches withEvent:(UIEvent *)event {
	[self report:touches phase:wailsuiTouchUp];
}

- (void)touchesCancelled:(NSSet<UITouch *> *)touches withEvent:(UIEvent *)event {
	[self report:touches phase:wailsuiTouchUp];
}

- (void)tick:(CADisplayLink *)link {
	wailsuiTick(self.handle);
}

- (void)setTicking:(BOOL)ticking {
	if (ticking && !self.link) {
		// The link holds its target until it is invalidated, in wailsuiViewRemove.
		self.link = [CADisplayLink displayLinkWithTarget:self selector:@selector(tick:)];
		if (@available(iOS 15.0, *)) {
			float most = (float)self.window.screen.maximumFramesPerSecond;
			self.link.preferredFrameRateRange = CAFrameRateRangeMake(most / 2, most, most);
		}
		[self.link addToRunLoop:[NSRunLoop mainRunLoop] forMode:NSRunLoopCommonModes];
	}
	self.link.paused = !ticking;
}

@end

bool wailsuiOnMainThread(void) {
	return [NSThread isMainThread];
}

void *wailsuiViewNew(void *viewController, uintptr_t handle) {
	UIViewController *controller = (__bridge UIViewController *)viewController;
	// A Wails native-content view controller keeps its content view in the safe area.
	UIView *parent = [controller valueForKey:@"contentView"];
	if (!parent) {
		return NULL;
	}
	WailsuiView *view = [[WailsuiView alloc] initWithFrame:parent.bounds handle:handle];
	view.backgroundColor = parent.superview.backgroundColor;
	[parent addSubview:view];
	return (__bridge void *)view;
}

void wailsuiViewRemove(void *ptr) {
	WailsuiView *view = (__bridge WailsuiView *)ptr;
	// The Go side's handle ends with the view: anything UIKit still delivers to
	// the view, such as a pending layout, reaches no window.
	view.handle = 0;
	for (WailsuiAccessibilityElement *element in view.semanticElements) {
		element.handle = 0;
	}
	wailsuiViewSetEditor(ptr, 0, NULL);
	[[NSNotificationCenter defaultCenter] removeObserver:view];
	[view.link invalidate];
	view.link = nil;
	[view removeFromSuperview];
}

wailsuiViewMetrics wailsuiViewMetricsOf(void *ptr) {
	UIView *view = (__bridge UIView *)ptr;
	UIApplicationState state = [UIApplication sharedApplication].applicationState;
	CGFloat scale = view.window ? view.window.screen.scale : [UIScreen mainScreen].scale;
	wailsuiViewMetrics m = {
		.width = view.bounds.size.width,
		.height = view.bounds.size.height,
		.scale = scale,
		// Metal must not draw in the background: iOS ends an app that does.
		.visible = view.window != nil && state != UIApplicationStateBackground,
		.focused = state == UIApplicationStateActive,
	};
	return m;
}

void wailsuiViewSetTicking(void *ptr, bool ticking) {
	[(__bridge WailsuiView *)ptr setTicking:ticking];
}

double wailsuiViewRefreshRate(void *ptr) {
	UIView *view = (__bridge UIView *)ptr;
	UIScreen *screen = view.window ? view.window.screen : [UIScreen mainScreen];
	return (double)screen.maximumFramesPerSecond;
}

// wailsuiViewSetPage colours what is around the content, such as the safe-area margins
// above and below it, as the content's own page, so the screen reads as one surface.
void wailsuiViewSetPage(void *ptr, double r, double g, double b, double a) {
	UIView *view = (__bridge UIView *)ptr;
	UIColor *colour = [UIColor colorWithRed:r green:g blue:b alpha:a];
	view.backgroundColor = colour;
	view.superview.superview.backgroundColor = colour;
	view.window.backgroundColor = colour;
	// The view controller's status bar is dark or light to show on the page.
	[view.window.rootViewController setNeedsStatusBarAppearanceUpdate];
}

// wailsuiDescribe sets what VoiceOver says of an element and can do with it.
static void wailsuiDescribe(WailsuiAccessibilityElement *element, NSDictionary *node) {
	NSString *role = node[@"role"] ?: @"";
	NSString *name = node[@"name"] ?: @"";
	BOOL editable = [node[@"editable"] boolValue];
	if (editable && name.length == 0) {
		name = node[@"placeholder"] ?: @"";
	}
	element.accessibilityLabel = name;
	element.accessibilityValue = node[@"value"];
	element.accessibilityHint = node[@"description"];
	element.accessibilityFrameInContainerSpace = CGRectMake([node[@"x"] doubleValue], [node[@"y"] doubleValue],
		[node[@"w"] doubleValue], [node[@"h"] doubleValue]);
	element.scrollable = [node[@"scrollable"] boolValue];

	UIAccessibilityTraits traits = UIAccessibilityTraitNone;
	NSString *checked = node[@"checked"];
	if ([@[@"button", @"menu-item", @"menu-bar-item", @"option", @"tab", @"combo-box"] containsObject:role] || [node[@"clickable"] boolValue] && !editable) {
		traits |= UIAccessibilityTraitButton;
	}
	if (checked.length > 0) {
		if (@available(iOS 17.0, *)) {
			traits |= UIAccessibilityTraitToggleButton;
		} else {
			traits |= UIAccessibilityTraitButton;
		}
		if ([checked isEqualToString:@"true"]) {
			traits |= UIAccessibilityTraitSelected;
		}
	}
	if ([role isEqualToString:@"link"]) {
		traits |= UIAccessibilityTraitLink;
	} else if ([role isEqualToString:@"image"]) {
		traits |= UIAccessibilityTraitImage;
	} else if ([role isEqualToString:@"heading"]) {
		// VoiceOver says "heading", and its rotor moves between headings.
		traits |= UIAccessibilityTraitHeader | UIAccessibilityTraitStaticText;
	} else if ([@[@"text", @"status"] containsObject:role]) {
		traits |= UIAccessibilityTraitStaticText;
	}
	if ([node[@"adjustable"] boolValue]) {
		traits |= UIAccessibilityTraitAdjustable;
	}
	if ([node[@"selected"] boolValue]) {
		traits |= UIAccessibilityTraitSelected;
	}
	if ([node[@"disabled"] boolValue]) {
		traits |= UIAccessibilityTraitNotEnabled;
	}
	if ([node[@"busy"] boolValue]) {
		traits |= UIAccessibilityTraitUpdatesFrequently;
	}
	element.accessibilityTraits = traits;
}

// wailsuiViewSetAccessibility gives VoiceOver the content's nodes, encoded as
// JSON in reading order. An element lives as long as its node, so VoiceOver's
// cursor stays where it was. moved moves VoiceOver to the node with the
// content's focus.
void wailsuiViewSetAccessibility(void *ptr, const char *json, bool moved, int32_t focused) {
	WailsuiView *view = (__bridge WailsuiView *)ptr;
	NSData *data = [NSData dataWithBytes:json length:strlen(json)];
	NSArray *nodes = [NSJSONSerialization JSONObjectWithData:data options:0 error:nil];
	if (![nodes isKindOfClass:[NSArray class]]) {
		return;
	}
	NSMutableDictionary<NSNumber *, WailsuiAccessibilityElement *> *byID = [NSMutableDictionary dictionary];
	NSMutableArray<WailsuiAccessibilityElement *> *elements = [NSMutableArray array];
	BOOL changed = nodes.count != view.semanticElements.count;
	for (NSDictionary *node in nodes) {
		if (![node[@"visible"] boolValue]) {
			continue;
		}
		NSNumber *key = node[@"id"];
		WailsuiAccessibilityElement *element = view.semanticNodes[key];
		if (!element) {
			element = [[WailsuiAccessibilityElement alloc] initWithAccessibilityContainer:view];
			element.nodeID = key.intValue;
			changed = YES;
		}
		element.handle = view.handle;
		wailsuiDescribe(element, node);
		byID[key] = element;
		[elements addObject:element];
	}
	view.semanticNodes = byID;
	view.semanticElements = elements;
	WailsuiAccessibilityElement *focus = moved ? byID[@(focused)] : nil;
	if (changed || focus) {
		UIAccessibilityPostNotification(UIAccessibilityLayoutChangedNotification, focus);
	}
}

void wailsuiAnnounce(const char *text) {
	UIAccessibilityPostNotification(UIAccessibilityAnnouncementNotification, [NSString stringWithUTF8String:text]);
}
