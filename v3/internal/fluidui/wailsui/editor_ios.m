//go:build ios

#import <QuartzCore/QuartzCore.h>
#import <UIKit/UIKit.h>

#include <stdbool.h>

#include "editor_ios.h"
#include "surface_ios.h"

// Go side, in editor_ios.go and surface_ios.go.
extern bool wailsuiEditReplace(uintptr_t handle, uint64_t field, long start, long end, char *text);
extern bool wailsuiEditSelect(uintptr_t handle, uint64_t field, long anchor, long caret);
extern bool wailsuiEditCompose(uintptr_t handle, uint64_t field, char *text, long start, long end);
extern bool wailsuiEditCommit(uintptr_t handle, uint64_t field);
extern void wailsuiEditKey(uintptr_t handle, long usage);
extern void wailsuiEditBlur(uintptr_t handle, uint64_t field);
extern void wailsuiKey(uintptr_t handle, long usage, bool down);
extern void wailsuiPointer(uintptr_t handle, double x, double y);
extern void wailsuiScroll(uintptr_t handle, double dx, double dy, uintptr_t phase, double timestamp);

// The content draws a text field's text, and UIKit edits it: WailsuiEditor is a view
// over the focused field, with nothing of its own to show, that tells UIKit what the
// text is and where each character is. UIKit gives it the caret, the selection and its
// handles, the magnifier, the menu and the keyboard that every other text on the
// device has. The content keeps the text. What UIKit does to it goes there first, and
// the view holds what came back.

@interface WailsuiTextPosition : UITextPosition <NSCopying>
@property(nonatomic) NSInteger offset;
@end

@implementation WailsuiTextPosition
+ (instancetype)at:(NSInteger)offset {
	WailsuiTextPosition *p = [WailsuiTextPosition new];
	p.offset = offset;
	return p;
}
- (id)copyWithZone:(NSZone *)zone {
	return [WailsuiTextPosition at:self.offset];
}
- (BOOL)isEqual:(id)other {
	return [other isKindOfClass:[WailsuiTextPosition class]] && ((WailsuiTextPosition *)other).offset == self.offset;
}
- (NSUInteger)hash {
	return (NSUInteger)self.offset;
}
@end

@interface WailsuiTextRange : UITextRange <NSCopying>
@property(nonatomic) NSRange range;
@end

@implementation WailsuiTextRange
+ (instancetype)of:(NSRange)range {
	WailsuiTextRange *r = [WailsuiTextRange new];
	r.range = range;
	return r;
}
- (UITextPosition *)start {
	return [WailsuiTextPosition at:(NSInteger)self.range.location];
}
- (UITextPosition *)end {
	return [WailsuiTextPosition at:(NSInteger)NSMaxRange(self.range)];
}
- (BOOL)isEmpty {
	return self.range.length == 0;
}
- (id)copyWithZone:(NSZone *)zone {
	return [WailsuiTextRange of:self.range];
}
- (BOOL)isEqual:(id)other {
	return [other isKindOfClass:[WailsuiTextRange class]] && NSEqualRanges(((WailsuiTextRange *)other).range, self.range);
}
- (NSUInteger)hash {
	return self.range.location * 31 + self.range.length;
}
@end

@interface WailsuiSelectionRect : UITextSelectionRect
@property(nonatomic) CGRect box;
@property(nonatomic) BOOL first, last;
@end

@implementation WailsuiSelectionRect
- (CGRect)rect {
	return self.box;
}
- (NSWritingDirection)writingDirection {
	return NSWritingDirectionLeftToRight;
}
- (BOOL)containsStart {
	return self.first;
}
- (BOOL)containsEnd {
	return self.last;
}
- (BOOL)isVertical {
	return NO;
}
@end

// A row of the field's text. x has a caret's place before each UTF-16 unit, and after
// the last, in the content view's points.
@interface WailsuiTextRow : NSObject
@property(nonatomic) NSInteger start, end;
@property(nonatomic, copy) NSArray<NSNumber *> *x;
@property(nonatomic) CGFloat y, h, caretY, caretH;
@end

@implementation WailsuiTextRow
- (CGFloat)at:(NSInteger)offset {
	NSInteger i = MAX(0, MIN((NSInteger)self.x.count - 1, offset - self.start));
	return i < (NSInteger)self.x.count ? self.x[(NSUInteger)i].doubleValue : 0;
}
@end

@interface WailsuiEditor : UIView <UITextInput, UIGestureRecognizerDelegate, UIEditMenuInteractionDelegate>
@property(nonatomic) uintptr_t handle;
@property(nonatomic) uint64_t field;
@property(nonatomic, copy) NSString *value;
@property(nonatomic) NSRange selection, marked;
@property(nonatomic, copy) NSArray<WailsuiTextRow *> *rows;
@property(nonatomic) BOOL multiline, readOnly;
// The view is going away, or UIKit is being told what it did itself.
@property(nonatomic) BOOL leaving;
@property(nonatomic) NSInteger editing;
@property(nonatomic, strong) UITextInteraction *interaction;
@property(nonatomic, strong) UITextInputStringTokenizer *words;
@property(nonatomic, strong) UIView *noKeyboard;
@property(nonatomic, strong) UIPanGestureRecognizer *pan;
@property(nonatomic, strong) UITapGestureRecognizer *tap;
// The menu for a tap on the caret, and what decides that it is wanted: the selection
// as a touch began, when it began, and when UIKit last opened its own.
@property(nonatomic, strong) id ownMenu;
@property(nonatomic) NSRange touched;
@property(nonatomic) NSTimeInterval touchedAt, menuAt;

// UITextInput and UITextInputTraits.
@property(nonatomic, weak) id<UITextInputDelegate> inputDelegate;
@property(nonatomic, copy) NSDictionary<NSAttributedStringKey, id> *markedTextStyle;
@property(nonatomic) UITextAutocapitalizationType autocapitalizationType;
@property(nonatomic) UITextAutocorrectionType autocorrectionType;
@property(nonatomic) UITextSpellCheckingType spellCheckingType;
@property(nonatomic, getter=isSecureTextEntry) BOOL secureTextEntry;
@end

@implementation WailsuiEditor

- (instancetype)initWithFrame:(CGRect)frame {
	self = [super initWithFrame:frame];
	if (self) {
		_value = @"";
		_rows = @[];
		_marked = NSMakeRange(NSNotFound, 0);
		_autocapitalizationType = UITextAutocapitalizationTypeNone;
		_interaction = [UITextInteraction textInteractionForMode:UITextInteractionModeEditable];
		_interaction.textInput = self;
		[self addInteraction:_interaction];
		// A finger that drags over the field scrolls what the field is in, or its own
		// text, when it is not the selection that it moves.
		_pan = [[UIPanGestureRecognizer alloc] initWithTarget:self action:@selector(panned:)];
		_pan.maximumNumberOfTouches = 1;
		_pan.delegate = self;
		[self addGestureRecognizer:_pan];
		_tap = [[UITapGestureRecognizer alloc] initWithTarget:self action:@selector(tapped:)];
		_tap.delegate = self;
		_tap.cancelsTouchesInView = NO;
		_tap.delaysTouchesEnded = NO;
		[self addGestureRecognizer:_tap];
	}
	return self;
}

// MARK: What the content says

// show takes the field as the content has it. UIKit hears of what it did not do.
- (void)show:(NSDictionary *)field {
	uint64_t identity = [field[@"id"] unsignedLongLongValue];
	BOOL another = identity != self.field;
	NSString *value = field[@"text"];
	NSInteger start = [field[@"start"] integerValue], end = [field[@"end"] integerValue];
	NSInteger markedStart = [field[@"markedStart"] integerValue], markedEnd = [field[@"markedEnd"] integerValue];
	NSRange selection = NSMakeRange((NSUInteger)start, (NSUInteger)(end - start));
	NSRange marked = markedEnd > markedStart ? NSMakeRange((NSUInteger)markedStart, (NSUInteger)(markedEnd - markedStart)) : NSMakeRange(NSNotFound, 0);

	NSMutableArray<WailsuiTextRow *> *rows = [NSMutableArray array];
	for (NSDictionary *r in field[@"rows"]) {
		WailsuiTextRow *row = [WailsuiTextRow new];
		row.start = [r[@"start"] integerValue];
		row.end = [r[@"end"] integerValue];
		row.x = r[@"x"];
		row.y = [r[@"y"] doubleValue];
		row.h = [r[@"h"] doubleValue];
		row.caretY = [r[@"caretY"] doubleValue];
		row.caretH = [r[@"caretH"] doubleValue];
		[rows addObject:row];
	}

	// While UIKit waits for what it asked for, the result is its own to read.
	BOOL tell = self.editing == 0;
	BOOL textChanged = another || ![value isEqualToString:self.value];
	BOOL selectionChanged = another || !NSEqualRanges(selection, self.selection);
	if (tell && textChanged) {
		[self.inputDelegate textWillChange:self];
	}
	if (tell && selectionChanged) {
		[self.inputDelegate selectionWillChange:self];
	}
	self.field = identity;
	self.value = value;
	self.selection = selection;
	self.marked = marked;
	self.rows = rows;
	self.multiline = [field[@"multiline"] boolValue];
	self.frame = CGRectMake([field[@"x"] doubleValue], [field[@"y"] doubleValue], [field[@"w"] doubleValue], [field[@"h"] doubleValue]);
	BOOL secure = [field[@"password"] boolValue], readOnly = [field[@"readOnly"] boolValue];
	BOOL traits = another || secure != self.secureTextEntry || readOnly != self.readOnly;
	self.secureTextEntry = secure;
	self.readOnly = readOnly;
	UITextAutocorrectionType correction = secure ? UITextAutocorrectionTypeNo : UITextAutocorrectionTypeDefault;
	self.autocorrectionType = correction;
	self.spellCheckingType = secure ? UITextSpellCheckingTypeNo : UITextSpellCheckingTypeDefault;
	if (tell && selectionChanged) {
		[self.inputDelegate selectionDidChange:self];
	}
	if (tell && textChanged) {
		[self.inputDelegate textDidChange:self];
	}
	if (traits && self.isFirstResponder) {
		[self reloadInputViews];
	}
	[self showSelection];
}

// showSelection has UIKit draw the caret and the selection where the text now is.
- (void)showSelection {
	if (@available(iOS 17.0, *)) {
		for (id<UIInteraction> i in self.interactions) {
			if ([i isKindOfClass:[UITextSelectionDisplayInteraction class]]) {
				UITextSelectionDisplayInteraction *display = (UITextSelectionDisplayInteraction *)i;
				// A field that took focus from a tap of the content's, or from the
				// keyboard, has had no gesture that shows its caret.
				if (self.isFirstResponder && !display.activated) {
					display.activated = YES;
				}
				[display setNeedsSelectionUpdate];
			}
		}
	}
}

// MARK: What UIKit does

// replace edits the text, as the content then has it.
- (void)replace:(NSRange)range with:(NSString *)text {
	if (self.readOnly || self.handle == 0) {
		return;
	}
	self.editing++;
	wailsuiEditReplace(self.handle, self.field, (long)range.location, (long)NSMaxRange(range), (char *)text.UTF8String);
	self.editing--;
}

// changed is for an edit that a menu or the application makes, of which UIKit's
// keyboard has to be told.
- (void)change:(void (^)(void))edit {
	[self.inputDelegate textWillChange:self];
	[self.inputDelegate selectionWillChange:self];
	edit();
	[self.inputDelegate selectionDidChange:self];
	[self.inputDelegate textDidChange:self];
}

- (BOOL)hasText {
	return self.value.length > 0;
}

- (void)insertText:(NSString *)text {
	if ([text isEqualToString:@"\n"] && self.marked.location == NSNotFound) {
		// What Return does is the content's to say: a new line, or an action.
		wailsuiEditKey(self.handle, UIKeyboardHIDUsageKeyboardReturnOrEnter);
		return;
	}
	[self replace:self.marked.location != NSNotFound ? self.marked : self.selection with:text];
}

- (void)deleteBackward {
	NSRange range = self.selection;
	if (self.marked.location != NSNotFound && range.length == 0 && NSMaxRange(range) == self.marked.location) {
		return;
	}
	if (range.length == 0) {
		if (range.location == 0) {
			// Nothing is before the caret: the content may have something to do.
			wailsuiEditKey(self.handle, UIKeyboardHIDUsageKeyboardDeleteOrBackspace);
			return;
		}
		range = [self.value rangeOfComposedCharacterSequenceAtIndex:range.location - 1];
	}
	[self replace:range with:@""];
}

- (NSString *)textInRange:(UITextRange *)range {
	NSRange r = [self within:((WailsuiTextRange *)range).range];
	return [self.value substringWithRange:r];
}

- (NSRange)within:(NSRange)range {
	NSUInteger start = MIN(range.location, self.value.length);
	return NSMakeRange(start, MIN(range.length, self.value.length - start));
}

- (void)replaceRange:(UITextRange *)range withText:(NSString *)text {
	[self replace:[self within:((WailsuiTextRange *)range).range] with:text];
}

- (UITextRange *)selectedTextRange {
	return [WailsuiTextRange of:self.selection];
}

- (void)setSelectedTextRange:(UITextRange *)range {
	if (!range || self.handle == 0) {
		return;
	}
	NSRange next = [self within:((WailsuiTextRange *)range).range];
	if (NSEqualRanges(next, self.selection)) {
		return;
	}
	// The end that moved is the caret, which the field keeps in view.
	long anchor = (long)next.location, caret = (long)NSMaxRange(next);
	if (NSMaxRange(next) == NSMaxRange(self.selection) && next.location != self.selection.location) {
		anchor = (long)NSMaxRange(next);
		caret = (long)next.location;
	}
	self.editing++;
	wailsuiEditSelect(self.handle, self.field, anchor, caret);
	self.editing--;
}

- (UITextRange *)markedTextRange {
	return self.marked.location == NSNotFound ? nil : [WailsuiTextRange of:self.marked];
}

- (void)setMarkedText:(NSString *)text selectedRange:(NSRange)selected {
	if (self.readOnly || self.handle == 0) {
		return;
	}
	text = text ?: @"";
	self.editing++;
	wailsuiEditCompose(self.handle, self.field, (char *)text.UTF8String, (long)selected.location, (long)NSMaxRange(selected));
	self.editing--;
}

- (void)unmarkText {
	if (self.marked.location == NSNotFound || self.handle == 0) {
		return;
	}
	self.editing++;
	wailsuiEditCommit(self.handle, self.field);
	self.editing--;
}

// MARK: Positions

- (UITextPosition *)beginningOfDocument {
	return [WailsuiTextPosition at:0];
}

- (UITextPosition *)endOfDocument {
	return [WailsuiTextPosition at:(NSInteger)self.value.length];
}

static NSInteger offsetOf(UITextPosition *position) {
	return ((WailsuiTextPosition *)position).offset;
}

- (UITextRange *)textRangeFromPosition:(UITextPosition *)from toPosition:(UITextPosition *)to {
	NSInteger a = offsetOf(from), b = offsetOf(to);
	return [WailsuiTextRange of:NSMakeRange((NSUInteger)MIN(a, b), (NSUInteger)labs(a - b))];
}

- (UITextPosition *)positionFromPosition:(UITextPosition *)position offset:(NSInteger)offset {
	NSInteger to = offsetOf(position) + offset;
	return to < 0 || to > (NSInteger)self.value.length ? nil : [WailsuiTextPosition at:to];
}

- (UITextPosition *)positionFromPosition:(UITextPosition *)position inDirection:(UITextLayoutDirection)direction offset:(NSInteger)offset {
	NSInteger at = offsetOf(position), length = (NSInteger)self.value.length;
	for (NSInteger i = 0; i < offset; i++) {
		switch (direction) {
		case UITextLayoutDirectionLeft:
			at = at > 0 ? (NSInteger)[self.value rangeOfComposedCharacterSequenceAtIndex:(NSUInteger)at - 1].location : 0;
			break;
		case UITextLayoutDirectionRight:
			at = at < length ? (NSInteger)NSMaxRange([self.value rangeOfComposedCharacterSequenceAtIndex:(NSUInteger)at]) : length;
			break;
		case UITextLayoutDirectionUp:
		case UITextLayoutDirectionDown: {
			NSInteger row = [self rowOf:at], next = row + (direction == UITextLayoutDirectionUp ? -1 : 1);
			if (row < 0 || next < 0) {
				at = 0;
			} else if (next >= (NSInteger)self.rows.count) {
				at = length;
			} else {
				at = [self closestTo:[self.rows[(NSUInteger)row] at:at] in:self.rows[(NSUInteger)next]];
			}
			break;
		}
		}
	}
	return [WailsuiTextPosition at:at];
}

- (NSComparisonResult)comparePosition:(UITextPosition *)a toPosition:(UITextPosition *)b {
	return offsetOf(a) < offsetOf(b) ? NSOrderedAscending : offsetOf(a) > offsetOf(b) ? NSOrderedDescending : NSOrderedSame;
}

- (NSInteger)offsetFromPosition:(UITextPosition *)from toPosition:(UITextPosition *)to {
	return offsetOf(to) - offsetOf(from);
}

- (id<UITextInputTokenizer>)tokenizer {
	if (!self.words) {
		self.words = [[UITextInputStringTokenizer alloc] initWithTextInput:self];
	}
	return self.words;
}

- (UITextPosition *)positionWithinRange:(UITextRange *)range farthestInDirection:(UITextLayoutDirection)direction {
	return direction == UITextLayoutDirectionLeft || direction == UITextLayoutDirectionUp ? range.start : range.end;
}

- (UITextRange *)characterRangeByExtendingPosition:(UITextPosition *)position inDirection:(UITextLayoutDirection)direction {
	return [self textRangeFromPosition:position toPosition:[self positionFromPosition:position inDirection:direction offset:1]];
}

- (NSWritingDirection)baseWritingDirectionForPosition:(UITextPosition *)position inDirection:(UITextStorageDirection)direction {
	return NSWritingDirectionLeftToRight;
}

- (void)setBaseWritingDirection:(NSWritingDirection)direction forRange:(UITextRange *)range {
}

// MARK: Geometry

// The content's geometry is in the view this one is in.
- (CGPoint)origin {
	return self.frame.origin;
}

// rowOf is the row a caret at offset is in, of those the content gave, or -1 without
// any. A row that wraps ends where the next begins, and the caret is in the next.
- (NSInteger)rowOf:(NSInteger)offset {
	NSInteger count = (NSInteger)self.rows.count;
	for (NSInteger i = 0; i < count; i++) {
		WailsuiTextRow *row = self.rows[(NSUInteger)i];
		BOOL wraps = i + 1 < count && self.rows[(NSUInteger)i + 1].start == row.end;
		if (offset < row.end || (offset == row.end && !wraps)) {
			return i;
		}
	}
	return count - 1;
}

- (CGRect)caretRectForPosition:(UITextPosition *)position {
	NSInteger offset = offsetOf(position), index = [self rowOf:offset];
	if (index < 0) {
		return CGRectMake(0, 0, 2, MAX(1, self.bounds.size.height));
	}
	WailsuiTextRow *row = self.rows[(NSUInteger)index];
	CGPoint o = self.origin;
	return CGRectMake([row at:offset] - o.x - 1, row.caretY - o.y, 2, row.caretH);
}

- (NSArray<UITextSelectionRect *> *)selectionRectsForRange:(UITextRange *)range {
	NSRange r = [self within:((WailsuiTextRange *)range).range];
	NSInteger start = (NSInteger)r.location, end = (NSInteger)NSMaxRange(r);
	NSMutableArray<UITextSelectionRect *> *rects = [NSMutableArray array];
	if (r.length == 0) {
		return rects;
	}
	CGPoint o = self.origin;
	for (WailsuiTextRow *row in self.rows) {
		NSInteger a = MAX(start, row.start), b = MIN(end, row.end);
		if (a > b || (a == b && !(start <= row.end && end > row.end))) {
			continue;
		}
		CGFloat left = [row at:a], right = [row at:b];
		if (end > row.end) {
			right += 4; // a selected line break shows
		}
		// What is scrolled out of the field is not over its neighbours.
		CGRect box = CGRectIntersection(CGRectMake(left - o.x, row.y - o.y, MAX(1, right - left), row.h), CGRectInset(self.bounds, 0, -row.h));
		if (CGRectIsNull(box)) {
			continue;
		}
		WailsuiSelectionRect *rect = [WailsuiSelectionRect new];
		rect.box = box;
		rect.first = start >= row.start && start <= row.end;
		rect.last = end >= row.start && end <= row.end;
		[rects addObject:rect];
	}
	return rects;
}

- (CGRect)firstRectForRange:(UITextRange *)range {
	NSArray<UITextSelectionRect *> *rects = [self selectionRectsForRange:range];
	return rects.count > 0 ? rects.firstObject.rect : [self caretRectForPosition:range.start];
}

// closestTo is the caret's offset nearest x in a row, between whole characters.
- (NSInteger)closestTo:(CGFloat)x in:(WailsuiTextRow *)row {
	NSInteger at = row.start;
	while (at < row.end) {
		NSInteger next = MIN(row.end, (NSInteger)NSMaxRange([self.value rangeOfComposedCharacterSequenceAtIndex:(NSUInteger)at]));
		if (x < ([row at:at] + [row at:next]) / 2) {
			return at;
		}
		at = next;
	}
	return row.end;
}

- (WailsuiTextRow *)rowAt:(CGPoint)point {
	WailsuiTextRow *found = self.rows.firstObject;
	CGFloat y = point.y + self.origin.y;
	for (WailsuiTextRow *row in self.rows) {
		if (y >= row.y) {
			found = row;
		}
	}
	return found;
}

- (UITextPosition *)closestPositionToPoint:(CGPoint)point {
	WailsuiTextRow *row = [self rowAt:point];
	return [WailsuiTextPosition at:row ? [self closestTo:point.x + self.origin.x in:row] : 0];
}

- (UITextPosition *)closestPositionToPoint:(CGPoint)point withinRange:(UITextRange *)range {
	NSInteger offset = offsetOf([self closestPositionToPoint:point]);
	return [WailsuiTextPosition at:MAX(offsetOf(range.start), MIN(offsetOf(range.end), offset))];
}

- (UITextRange *)characterRangeAtPoint:(CGPoint)point {
	WailsuiTextRow *row = [self rowAt:point];
	CGFloat x = point.x + self.origin.x;
	for (NSInteger at = row.start; row && at < row.end;) {
		NSRange character = [self.value rangeOfComposedCharacterSequenceAtIndex:(NSUInteger)at];
		NSInteger next = (NSInteger)NSMaxRange(character);
		if (x >= [row at:at] && x < [row at:next]) {
			return [WailsuiTextRange of:character];
		}
		at = next;
	}
	return nil;
}

// MARK: Menu

- (BOOL)canPerformAction:(SEL)action withSender:(id)sender {
	BOOL selected = self.selection.length > 0;
	if (action == @selector(copy:)) {
		return selected && !self.secureTextEntry;
	}
	if (action == @selector(cut:)) {
		return selected && !self.secureTextEntry && !self.readOnly;
	}
	if (action == @selector(paste:)) {
		return !self.readOnly && UIPasteboard.generalPasteboard.hasStrings;
	}
	if (action == @selector(delete:)) {
		return NO;
	}
	if (action == @selector(select:)) {
		return !selected && self.hasText;
	}
	if (action == @selector(selectAll:)) {
		return self.hasText && self.selection.length < self.value.length;
	}
	return [super canPerformAction:action withSender:sender];
}

- (void)copy:(id)sender {
	if (self.selection.length > 0 && !self.secureTextEntry) {
		UIPasteboard.generalPasteboard.string = [self.value substringWithRange:[self within:self.selection]];
	}
}

- (void)cut:(id)sender {
	[self copy:sender];
	[self change:^{
		[self replace:self.selection with:@""];
	}];
}

- (void)paste:(id)sender {
	NSString *text = UIPasteboard.generalPasteboard.string;
	if (text.length > 0) {
		[self change:^{
			[self replace:self.selection with:text];
		}];
	}
}

- (void)selectWithin:(NSRange)range {
	[self.inputDelegate selectionWillChange:self];
	self.selectedTextRange = [WailsuiTextRange of:range];
	[self.inputDelegate selectionDidChange:self];
}

- (void)select:(id)sender {
	UITextPosition *at = [WailsuiTextPosition at:(NSInteger)self.selection.location];
	UITextRange *word = [self.tokenizer rangeEnclosingPosition:at withGranularity:UITextGranularityWord inDirection:UITextStorageDirectionBackward]
		?: [self.tokenizer rangeEnclosingPosition:at withGranularity:UITextGranularityWord inDirection:UITextStorageDirectionForward];
	if (word) {
		[self selectWithin:((WailsuiTextRange *)word).range];
		[self openMenuUnlessOpenedSince:CACurrentMediaTime()];
	}
}

- (void)selectAll:(id)sender {
	[self selectWithin:NSMakeRange(0, self.value.length)];
	[self openMenuUnlessOpenedSince:CACurrentMediaTime()];
}

// UIKit is about to open its menu.
- (UIMenu *)editMenuForTextRange:(UITextRange *)range suggestedActions:(NSArray<UIMenuElement *> *)actions API_AVAILABLE(ios(16.0)) {
	self.menuAt = CACurrentMediaTime();
	return nil; // as suggested
}

- (CGRect)editMenuInteraction:(UIEditMenuInteraction *)interaction targetRectForConfiguration:(UIEditMenuConfiguration *)configuration API_AVAILABLE(ios(16.0)) {
	return [self menuRect];
}

- (CGRect)menuRect {
	NSArray<UITextSelectionRect *> *rects = [self selectionRectsForRange:self.selectedTextRange];
	if (rects.count == 0) {
		return [self caretRectForPosition:[WailsuiTextPosition at:(NSInteger)self.selection.location]];
	}
	CGRect all = CGRectNull;
	for (UITextSelectionRect *r in rects) {
		all = CGRectUnion(all, r.rect);
	}
	return all;
}

// UITextInteraction opens the menu for a tap beside the caret. A tap on the caret is the
// start of a drag to it, which a text view follows with the menu when nothing was
// dragged, and this does here.
- (void)openMenuUnlessOpenedSince:(NSTimeInterval)since {
	if (self.handle == 0 || !self.isFirstResponder || self.menuAt > since) {
		return;
	}
	if (@available(iOS 16.0, *)) {
		if (!self.ownMenu) {
			UIEditMenuInteraction *menu = [[UIEditMenuInteraction alloc] initWithDelegate:self];
			[self addInteraction:menu];
			self.ownMenu = menu;
		}
		CGRect at = [self menuRect];
		[(UIEditMenuInteraction *)self.ownMenu presentEditMenuWithConfiguration:
			[UIEditMenuConfiguration configurationWithIdentifier:nil sourcePoint:CGPointMake(CGRectGetMidX(at), CGRectGetMidY(at))]];
	} else {
		[[UIMenuController sharedMenuController] showMenuFromView:self rect:[self menuRect]];
	}
}

// How long a second tap has to follow a first, after which a tap was a single one.
static const NSTimeInterval wailsuiTapSettles = 0.4;

- (void)tapped:(UITapGestureRecognizer *)gesture {
	NSRange before = self.touched;
	NSTimeInterval began = self.touchedAt;
	__weak WailsuiEditor *weak = self;
	dispatch_after(dispatch_time(DISPATCH_TIME_NOW, (int64_t)(wailsuiTapSettles * NSEC_PER_SEC)), dispatch_get_main_queue(), ^{
		WailsuiEditor *editor = weak;
		if (editor && editor.touchedAt == began && editor.selection.length == 0 && NSEqualRanges(editor.selection, before)) {
			[editor openMenuUnlessOpenedSince:began];
		}
	});
}

// MARK: Keyboard

- (BOOL)canBecomeFirstResponder {
	return YES;
}

// A field that cannot be edited is selected and copied without a keyboard.
- (UIView *)inputView {
	if (!self.readOnly) {
		return nil;
	}
	if (!self.noKeyboard) {
		self.noKeyboard = [UIView new];
	}
	return self.noKeyboard;
}

// The person put the keyboard away.
- (BOOL)resignFirstResponder {
	BOOL resigned = [super resignFirstResponder];
	if (resigned && !self.leaving && self.handle != 0) {
		wailsuiEditBlur(self.handle, self.field);
	}
	return resigned;
}

// A hardware key edits the text, unless it is one the content acts on.
- (BOOL)contentTakes:(UIPress *)press {
	if (!press.key || self.marked.location != NSNotFound) {
		return NO;
	}
	switch (press.key.keyCode) {
	case UIKeyboardHIDUsageKeyboardTab:
	case UIKeyboardHIDUsageKeyboardEscape:
	case UIKeyboardHIDUsageKeyboardPageUp:
	case UIKeyboardHIDUsageKeyboardPageDown:
		return YES;
	case UIKeyboardHIDUsageKeyboardUpArrow:
	case UIKeyboardHIDUsageKeyboardDownArrow:
		return !self.multiline;
	case UIKeyboardHIDUsageKeyboardA:
	case UIKeyboardHIDUsageKeyboardC:
	case UIKeyboardHIDUsageKeyboardV:
	case UIKeyboardHIDUsageKeyboardX:
		return NO;
	default:
		return (press.key.modifierFlags & UIKeyModifierCommand) != 0 && press.key.charactersIgnoringModifiers.length == 1;
	}
}

- (void)presses:(NSSet<UIPress *> *)presses down:(bool)down rest:(void (^)(NSSet<UIPress *> *))rest {
	NSMutableSet<UIPress *> *others = [NSMutableSet set];
	for (UIPress *press in presses) {
		if (press.key && (press.key.keyCode >= UIKeyboardHIDUsageKeyboardLeftControl || [self contentTakes:press])) {
			wailsuiKey(self.handle, (long)press.key.keyCode, down);
		}
		if (![self contentTakes:press]) {
			[others addObject:press];
		}
	}
	if (others.count > 0) {
		rest(others);
	}
}

- (void)pressesBegan:(NSSet<UIPress *> *)presses withEvent:(UIPressesEvent *)event {
	[self presses:presses down:true rest:^(NSSet<UIPress *> *others) {
		[super pressesBegan:others withEvent:event];
	}];
}

- (void)pressesEnded:(NSSet<UIPress *> *)presses withEvent:(UIPressesEvent *)event {
	[self presses:presses down:false rest:^(NSSet<UIPress *> *others) {
		[super pressesEnded:others withEvent:event];
	}];
}

- (void)pressesCancelled:(NSSet<UIPress *> *)presses withEvent:(UIPressesEvent *)event {
	[self presses:presses down:false rest:^(NSSet<UIPress *> *others) {
		[super pressesCancelled:others withEvent:event];
	}];
}

// The view the field is in reports presses that reach it, so they end here.
- (UIResponder *)nextResponder {
	return self.superview.nextResponder;
}

// MARK: Touches

// The field's touches are UIKit's. What drags over it scrolls.
- (void)panned:(UIPanGestureRecognizer *)gesture {
	if (self.handle == 0) {
		return;
	}
	CGPoint at = [gesture locationInView:self.superview], moved = [gesture translationInView:self.superview];
	[gesture setTranslation:CGPointZero inView:self.superview];
	uintptr_t phase = wailsuiScrollChanged;
	switch (gesture.state) {
	case UIGestureRecognizerStateBegan:
		phase = wailsuiScrollBegan;
		break;
	case UIGestureRecognizerStateEnded:
		phase = wailsuiScrollEnded;
		break;
	case UIGestureRecognizerStateCancelled:
	case UIGestureRecognizerStateFailed:
		phase = wailsuiScrollCancelled;
		break;
	default:
		break;
	}
	wailsuiPointer(self.handle, at.x, at.y);
	wailsuiScroll(self.handle, moved.x, moved.y, phase, CACurrentMediaTime());
}

- (BOOL)gestureRecognizerShouldBegin:(UIGestureRecognizer *)gesture {
	if (gesture != self.pan) {
		return [super gestureRecognizerShouldBegin:gesture];
	}
	return ![self handleAt:[gesture locationInView:self]];
}

- (BOOL)gestureRecognizer:(UIGestureRecognizer *)gesture shouldReceiveTouch:(UITouch *)touch {
	if (gesture == self.tap) {
		self.touched = self.selection;
		self.touchedAt = CACurrentMediaTime();
	}
	return YES;
}

// The tap only watches: it neither takes a touch from UIKit's gestures nor waits for them.
- (BOOL)gestureRecognizer:(UIGestureRecognizer *)gesture shouldRecognizeSimultaneouslyWithGestureRecognizer:(UIGestureRecognizer *)other {
	return gesture == self.tap;
}

// handleAt reports whether a point is on a handle of the selection.
- (BOOL)handleAt:(CGPoint)point {
	if (self.selection.length == 0) {
		return NO;
	}
	UITextRange *range = self.selectedTextRange;
	for (UITextPosition *end in @[range.start, range.end]) {
		if (CGRectContainsPoint(CGRectInset([self caretRectForPosition:end], -22, -22), point)) {
			return YES;
		}
	}
	return NO;
}

// A handle is above or below its line, which can be outside the field.
- (BOOL)pointInside:(CGPoint)point withEvent:(UIEvent *)event {
	return [super pointInside:point withEvent:event] || [self handleAt:point];
}

@end

static WailsuiEditor *editorIn(UIView *view) {
	for (UIView *child in view.subviews) {
		if ([child isKindOfClass:[WailsuiEditor class]]) {
			return (WailsuiEditor *)child;
		}
	}
	return nil;
}

void wailsuiViewSetEditor(void *ptr, uintptr_t handle, const char *json) {
	UIView *view = (__bridge UIView *)ptr;
	WailsuiEditor *editor = editorIn(view);
	if (!json) {
		if (editor) {
			editor.leaving = YES;
			editor.handle = 0;
			[editor resignFirstResponder];
			[editor removeFromSuperview];
			// A hardware keyboard's keys go to the content again.
			if ([view respondsToSelector:@selector(takeKeyboard)]) {
				[view performSelector:@selector(takeKeyboard)];
			}
		}
		return;
	}
	NSDictionary *field = [NSJSONSerialization JSONObjectWithData:[NSData dataWithBytes:json length:strlen(json)] options:0 error:nil];
	if (![field isKindOfClass:[NSDictionary class]]) {
		return;
	}
	BOOL first = editor == nil;
	if (first) {
		editor = [[WailsuiEditor alloc] initWithFrame:CGRectZero];
		[view addSubview:editor];
	}
	editor.handle = handle;
	[editor show:field];
	if (first && [editor becomeFirstResponder]) {
		[editor showSelection];
	}
}
