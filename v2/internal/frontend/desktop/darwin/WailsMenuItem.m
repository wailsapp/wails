//go:build darwin
//
//  WailsMenuItem.m
//  test
//
//  Created by Lea Anthony on 27/10/21.
//

#import <Foundation/Foundation.h>

#import "WailsMenuItem.h"
#include "message.h"


@implementation WailsMenuItem

- (void) handleClick {
    processCallback(self.menuItemID);
}

// Tells Go that the ID is no longer in use. This goes through the same queue as
// clicks, so a click on this item that came before is still handled first.
- (void) dealloc {
    processMenuItemFreed(self.menuItemID);
    [super dealloc];
}

@end
