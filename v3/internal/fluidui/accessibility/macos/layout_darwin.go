//go:build darwin && !ios

package macos

import "github.com/ebitengine/purego/objc"

// AppKit requires layout notifications to identify the added or changed elements.
// Call after installing the complete hierarchy, never with retired objects.
func postLayoutNotification(view objc.ID, elements []objc.ID) {
	target := unignoredAncestor(view)
	if target == 0 {
		target = view
	}
	array := objc.Send[objc.ID](objc.ID(objc.GetClass("NSMutableArray")), sel("array"))
	for _, element := range elements {
		if element == view {
			element = target
		}
		objc.Send[struct{}](array, sel("addObject:"), element)
	}
	info := objc.Send[objc.ID](objc.ID(objc.GetClass("NSMutableDictionary")), sel("dictionary"))
	objc.Send[struct{}](info, sel("setObject:forKey:"), array, layoutElementsKey)
	postNotificationWithUserInfo(target, nsString("AXLayoutChanged"), info)
}
