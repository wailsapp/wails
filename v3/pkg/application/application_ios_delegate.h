//go:build ios

#ifndef application_ios_delegate_h
#define application_ios_delegate_h

#import <UIKit/UIKit.h>

@class WailsViewController;

@interface WailsAppDelegate : UIResponder <UIApplicationDelegate>
@property (strong, nonatomic) UIWindow *window;
@property (nonatomic, strong) NSMutableArray<WailsViewController *> *viewControllers;
// Creates the main window (on the scene when not nil) and starts the Go runtime once.
- (void)setupWindowForScene:(UIWindowScene *)scene;
@end

// Scene delegate named in the Info.plist UIApplicationSceneManifest.
// iOS 27 requires the UIScene lifecycle.
@interface WailsSceneDelegate : UIResponder <UIWindowSceneDelegate>
@property (strong, nonatomic) UIWindow *window;
@end

#endif /* application_ios_delegate_h */