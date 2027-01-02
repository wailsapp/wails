package events

type ApplicationEventType uint
type WindowEventType uint

var Common = newCommonEvents()

type commonEvents struct {
	ApplicationOpenedWithFile  ApplicationEventType
	ApplicationStarted         ApplicationEventType
	ApplicationLaunchedWithUrl ApplicationEventType
	ThemeChanged               ApplicationEventType
	SystemDidWake              ApplicationEventType
	SystemWillSleep            ApplicationEventType
	WindowClosing              WindowEventType
	WindowDidMove              WindowEventType
	WindowDidResize            WindowEventType
	WindowDPIChanged           WindowEventType
	WindowFilesDropped         WindowEventType
	WindowFocus                WindowEventType
	WindowFullscreen           WindowEventType
	WindowHide                 WindowEventType
	WindowLostFocus            WindowEventType
	WindowMaximise             WindowEventType
	WindowMinimise             WindowEventType
	WindowToggleFrameless      WindowEventType
	WindowRestore              WindowEventType
	WindowRuntimeReady         WindowEventType
	WindowShow                 WindowEventType
	WindowUnFullscreen         WindowEventType
	WindowUnMaximise           WindowEventType
	WindowUnMinimise           WindowEventType
	WindowZoom                 WindowEventType
	WindowZoomIn               WindowEventType
	WindowZoomOut              WindowEventType
	WindowZoomReset            WindowEventType
	BatteryChanged             ApplicationEventType
	NetworkChanged             ApplicationEventType
	ScreenLocked               ApplicationEventType
	ScreenUnlocked             ApplicationEventType
	LowMemory                  ApplicationEventType
}

func newCommonEvents() commonEvents {
	return commonEvents{
		ApplicationOpenedWithFile:  1024,
		ApplicationStarted:         1025,
		ApplicationLaunchedWithUrl: 1026,
		ThemeChanged:               1027,
		SystemDidWake:              1028,
		SystemWillSleep:            1029,
		WindowClosing:              1030,
		WindowDidMove:              1031,
		WindowDidResize:            1032,
		WindowDPIChanged:           1033,
		WindowFilesDropped:         1034,
		WindowFocus:                1035,
		WindowFullscreen:           1036,
		WindowHide:                 1037,
		WindowLostFocus:            1038,
		WindowMaximise:             1039,
		WindowMinimise:             1040,
		WindowToggleFrameless:      1041,
		WindowRestore:              1042,
		WindowRuntimeReady:         1043,
		WindowShow:                 1044,
		WindowUnFullscreen:         1045,
		WindowUnMaximise:           1046,
		WindowUnMinimise:           1047,
		WindowZoom:                 1048,
		WindowZoomIn:               1049,
		WindowZoomOut:              1050,
		WindowZoomReset:            1051,
		BatteryChanged:             1287,
		NetworkChanged:             1288,
		ScreenLocked:               1289,
		ScreenUnlocked:             1290,
		LowMemory:                  1291,
	}
}

var Linux = newLinuxEvents()

type linuxEvents struct {
	ApplicationStartup   ApplicationEventType
	SystemDidWake        ApplicationEventType
	SystemThemeChanged   ApplicationEventType
	SystemWillSleep      ApplicationEventType
	WindowDeleteEvent    WindowEventType
	WindowDidMove        WindowEventType
	WindowDidResize      WindowEventType
	WindowFocusIn        WindowEventType
	WindowFocusOut       WindowEventType
	WindowLoadStarted    WindowEventType
	WindowLoadRedirected WindowEventType
	WindowLoadCommitted  WindowEventType
	WindowLoadFinished   WindowEventType
}

func newLinuxEvents() linuxEvents {
	return linuxEvents{
		ApplicationStartup:   1052,
		SystemDidWake:        1053,
		SystemThemeChanged:   1054,
		SystemWillSleep:      1055,
		WindowDeleteEvent:    1056,
		WindowDidMove:        1057,
		WindowDidResize:      1058,
		WindowFocusIn:        1059,
		WindowFocusOut:       1060,
		WindowLoadStarted:    1061,
		WindowLoadRedirected: 1062,
		WindowLoadCommitted:  1063,
		WindowLoadFinished:   1064,
	}
}

var Mac = newMacEvents()

type macEvents struct {
	ApplicationDidBecomeActive                              ApplicationEventType
	ApplicationDidChangeBackingProperties                   ApplicationEventType
	ApplicationDidChangeEffectiveAppearance                 ApplicationEventType
	ApplicationDidChangeIcon                                ApplicationEventType
	ApplicationDidChangeOcclusionState                      ApplicationEventType
	ApplicationDidChangeScreenParameters                    ApplicationEventType
	ApplicationDidChangeStatusBarFrame                      ApplicationEventType
	ApplicationDidChangeStatusBarOrientation                ApplicationEventType
	ApplicationDidChangeTheme                               ApplicationEventType
	ApplicationDidFinishLaunching                           ApplicationEventType
	ApplicationDidHide                                      ApplicationEventType
	ApplicationDidResignActive                              ApplicationEventType
	ApplicationDidUnhide                                    ApplicationEventType
	ApplicationDidUpdate                                    ApplicationEventType
	ApplicationDidWake                                      ApplicationEventType
	ApplicationScreensDidSleep                              ApplicationEventType
	ApplicationScreensDidWake                               ApplicationEventType
	ApplicationShouldHandleReopen                           ApplicationEventType
	ApplicationWillBecomeActive                             ApplicationEventType
	ApplicationWillFinishLaunching                          ApplicationEventType
	ApplicationWillHide                                     ApplicationEventType
	ApplicationWillResignActive                             ApplicationEventType
	ApplicationWillSleep                                    ApplicationEventType
	ApplicationWillTerminate                                ApplicationEventType
	ApplicationWillUnhide                                   ApplicationEventType
	ApplicationWillUpdate                                   ApplicationEventType
	MenuDidAddItem                                          ApplicationEventType
	MenuDidBeginTracking                                    ApplicationEventType
	MenuDidClose                                            ApplicationEventType
	MenuDidDisplayItem                                      ApplicationEventType
	MenuDidEndTracking                                      ApplicationEventType
	MenuDidHighlightItem                                    ApplicationEventType
	MenuDidOpen                                             ApplicationEventType
	MenuDidPopUp                                            ApplicationEventType
	MenuDidRemoveItem                                       ApplicationEventType
	MenuDidSendAction                                       ApplicationEventType
	MenuDidSendActionToItem                                 ApplicationEventType
	MenuDidUpdate                                           ApplicationEventType
	MenuWillAddItem                                         ApplicationEventType
	MenuWillBeginTracking                                   ApplicationEventType
	MenuWillDisplayItem                                     ApplicationEventType
	MenuWillEndTracking                                     ApplicationEventType
	MenuWillHighlightItem                                   ApplicationEventType
	MenuWillOpen                                            ApplicationEventType
	MenuWillPopUp                                           ApplicationEventType
	MenuWillRemoveItem                                      ApplicationEventType
	MenuWillSendAction                                      ApplicationEventType
	MenuWillSendActionToItem                                ApplicationEventType
	MenuWillUpdate                                          ApplicationEventType
	WebViewDidCommitNavigation                              WindowEventType
	WebViewDidFinishNavigation                              WindowEventType
	WebViewDidReceiveServerRedirectForProvisionalNavigation WindowEventType
	WebViewDidStartProvisionalNavigation                    WindowEventType
	WindowDidBecomeKey                                      WindowEventType
	WindowDidBecomeMain                                     WindowEventType
	WindowDidBeginSheet                                     WindowEventType
	WindowDidChangeAlpha                                    WindowEventType
	WindowDidChangeBackingLocation                          WindowEventType
	WindowDidChangeBackingProperties                        WindowEventType
	WindowDidChangeCollectionBehavior                       WindowEventType
	WindowDidChangeEffectiveAppearance                      WindowEventType
	WindowDidChangeOcclusionState                           WindowEventType
	WindowDidChangeOrderingMode                             WindowEventType
	WindowDidChangeScreen                                   WindowEventType
	WindowDidChangeScreenParameters                         WindowEventType
	WindowDidChangeScreenProfile                            WindowEventType
	WindowDidChangeScreenSpace                              WindowEventType
	WindowDidChangeScreenSpaceProperties                    WindowEventType
	WindowDidChangeSharingType                              WindowEventType
	WindowDidChangeSpace                                    WindowEventType
	WindowDidChangeSpaceOrderingMode                        WindowEventType
	WindowDidChangeTitle                                    WindowEventType
	WindowDidChangeToolbar                                  WindowEventType
	WindowDidDeminiaturize                                  WindowEventType
	WindowDidEndSheet                                       WindowEventType
	WindowDidEnterFullScreen                                WindowEventType
	WindowDidEnterVersionBrowser                            WindowEventType
	WindowDidExitFullScreen                                 WindowEventType
	WindowDidExitVersionBrowser                             WindowEventType
	WindowDidExpose                                         WindowEventType
	WindowDidFocus                                          WindowEventType
	WindowDidMiniaturize                                    WindowEventType
	WindowDidMove                                           WindowEventType
	WindowDidOrderOffScreen                                 WindowEventType
	WindowDidOrderOnScreen                                  WindowEventType
	WindowDidResignKey                                      WindowEventType
	WindowDidResignMain                                     WindowEventType
	WindowDidResize                                         WindowEventType
	WindowDidUpdate                                         WindowEventType
	WindowDidUpdateAlpha                                    WindowEventType
	WindowDidUpdateCollectionBehavior                       WindowEventType
	WindowDidUpdateCollectionProperties                     WindowEventType
	WindowDidUpdateShadow                                   WindowEventType
	WindowDidUpdateTitle                                    WindowEventType
	WindowDidUpdateToolbar                                  WindowEventType
	WindowDidZoom                                           WindowEventType
	WindowFileDraggingEntered                               WindowEventType
	WindowFileDraggingExited                                WindowEventType
	WindowFileDraggingPerformed                             WindowEventType
	WindowHide                                              WindowEventType
	WindowMaximise                                          WindowEventType
	WindowUnMaximise                                        WindowEventType
	WindowMinimise                                          WindowEventType
	WindowUnMinimise                                        WindowEventType
	WindowShouldClose                                       WindowEventType
	WindowShow                                              WindowEventType
	WindowWillBecomeKey                                     WindowEventType
	WindowWillBecomeMain                                    WindowEventType
	WindowWillBeginSheet                                    WindowEventType
	WindowWillChangeOrderingMode                            WindowEventType
	WindowWillClose                                         WindowEventType
	WindowWillDeminiaturize                                 WindowEventType
	WindowWillEnterFullScreen                               WindowEventType
	WindowWillEnterVersionBrowser                           WindowEventType
	WindowWillExitFullScreen                                WindowEventType
	WindowWillExitVersionBrowser                            WindowEventType
	WindowWillFocus                                         WindowEventType
	WindowWillMiniaturize                                   WindowEventType
	WindowWillMove                                          WindowEventType
	WindowWillOrderOffScreen                                WindowEventType
	WindowWillOrderOnScreen                                 WindowEventType
	WindowWillResignMain                                    WindowEventType
	WindowWillResize                                        WindowEventType
	WindowWillUnfocus                                       WindowEventType
	WindowWillUpdate                                        WindowEventType
	WindowWillUpdateAlpha                                   WindowEventType
	WindowWillUpdateCollectionBehavior                      WindowEventType
	WindowWillUpdateCollectionProperties                    WindowEventType
	WindowWillUpdateShadow                                  WindowEventType
	WindowWillUpdateTitle                                   WindowEventType
	WindowWillUpdateToolbar                                 WindowEventType
	WindowWillUpdateVisibility                              WindowEventType
	WindowWillUseStandardFrame                              WindowEventType
	WindowZoomIn                                            WindowEventType
	WindowZoomOut                                           WindowEventType
	WindowZoomReset                                         WindowEventType
	WebViewWebContentProcessDidTerminate                    WindowEventType
}

func newMacEvents() macEvents {
	return macEvents{
		ApplicationDidBecomeActive:               1065,
		ApplicationDidChangeBackingProperties:    1066,
		ApplicationDidChangeEffectiveAppearance:  1067,
		ApplicationDidChangeIcon:                 1068,
		ApplicationDidChangeOcclusionState:       1069,
		ApplicationDidChangeScreenParameters:     1070,
		ApplicationDidChangeStatusBarFrame:       1071,
		ApplicationDidChangeStatusBarOrientation: 1072,
		ApplicationDidChangeTheme:                1073,
		ApplicationDidFinishLaunching:            1074,
		ApplicationDidHide:                       1075,
		ApplicationDidResignActive:               1076,
		ApplicationDidUnhide:                     1077,
		ApplicationDidUpdate:                     1078,
		ApplicationDidWake:                       1079,
		ApplicationScreensDidSleep:               1080,
		ApplicationScreensDidWake:                1081,
		ApplicationShouldHandleReopen:            1082,
		ApplicationWillBecomeActive:              1083,
		ApplicationWillFinishLaunching:           1084,
		ApplicationWillHide:                      1085,
		ApplicationWillResignActive:              1086,
		ApplicationWillSleep:                     1087,
		ApplicationWillTerminate:                 1088,
		ApplicationWillUnhide:                    1089,
		ApplicationWillUpdate:                    1090,
		MenuDidAddItem:                           1091,
		MenuDidBeginTracking:                     1092,
		MenuDidClose:                             1093,
		MenuDidDisplayItem:                       1094,
		MenuDidEndTracking:                       1095,
		MenuDidHighlightItem:                     1096,
		MenuDidOpen:                              1097,
		MenuDidPopUp:                             1098,
		MenuDidRemoveItem:                        1099,
		MenuDidSendAction:                        1100,
		MenuDidSendActionToItem:                  1101,
		MenuDidUpdate:                            1102,
		MenuWillAddItem:                          1103,
		MenuWillBeginTracking:                    1104,
		MenuWillDisplayItem:                      1105,
		MenuWillEndTracking:                      1106,
		MenuWillHighlightItem:                    1107,
		MenuWillOpen:                             1108,
		MenuWillPopUp:                            1109,
		MenuWillRemoveItem:                       1110,
		MenuWillSendAction:                       1111,
		MenuWillSendActionToItem:                 1112,
		MenuWillUpdate:                           1113,
		WebViewDidCommitNavigation:               1114,
		WebViewDidFinishNavigation:               1115,
		WebViewDidReceiveServerRedirectForProvisionalNavigation: 1116,
		WebViewDidStartProvisionalNavigation:                    1117,
		WindowDidBecomeKey:                                      1118,
		WindowDidBecomeMain:                                     1119,
		WindowDidBeginSheet:                                     1120,
		WindowDidChangeAlpha:                                    1121,
		WindowDidChangeBackingLocation:                          1122,
		WindowDidChangeBackingProperties:                        1123,
		WindowDidChangeCollectionBehavior:                       1124,
		WindowDidChangeEffectiveAppearance:                      1125,
		WindowDidChangeOcclusionState:                           1126,
		WindowDidChangeOrderingMode:                             1127,
		WindowDidChangeScreen:                                   1128,
		WindowDidChangeScreenParameters:                         1129,
		WindowDidChangeScreenProfile:                            1130,
		WindowDidChangeScreenSpace:                              1131,
		WindowDidChangeScreenSpaceProperties:                    1132,
		WindowDidChangeSharingType:                              1133,
		WindowDidChangeSpace:                                    1134,
		WindowDidChangeSpaceOrderingMode:                        1135,
		WindowDidChangeTitle:                                    1136,
		WindowDidChangeToolbar:                                  1137,
		WindowDidDeminiaturize:                                  1138,
		WindowDidEndSheet:                                       1139,
		WindowDidEnterFullScreen:                                1140,
		WindowDidEnterVersionBrowser:                            1141,
		WindowDidExitFullScreen:                                 1142,
		WindowDidExitVersionBrowser:                             1143,
		WindowDidExpose:                                         1144,
		WindowDidFocus:                                          1145,
		WindowDidMiniaturize:                                    1146,
		WindowDidMove:                                           1147,
		WindowDidOrderOffScreen:                                 1148,
		WindowDidOrderOnScreen:                                  1149,
		WindowDidResignKey:                                      1150,
		WindowDidResignMain:                                     1151,
		WindowDidResize:                                         1152,
		WindowDidUpdate:                                         1153,
		WindowDidUpdateAlpha:                                    1154,
		WindowDidUpdateCollectionBehavior:                       1155,
		WindowDidUpdateCollectionProperties:                     1156,
		WindowDidUpdateShadow:                                   1157,
		WindowDidUpdateTitle:                                    1158,
		WindowDidUpdateToolbar:                                  1159,
		WindowDidZoom:                                           1160,
		WindowFileDraggingEntered:                               1161,
		WindowFileDraggingExited:                                1162,
		WindowFileDraggingPerformed:                             1163,
		WindowHide:                                              1164,
		WindowMaximise:                                          1165,
		WindowUnMaximise:                                        1166,
		WindowMinimise:                                          1167,
		WindowUnMinimise:                                        1168,
		WindowShouldClose:                                       1169,
		WindowShow:                                              1170,
		WindowWillBecomeKey:                                     1171,
		WindowWillBecomeMain:                                    1172,
		WindowWillBeginSheet:                                    1173,
		WindowWillChangeOrderingMode:                            1174,
		WindowWillClose:                                         1175,
		WindowWillDeminiaturize:                                 1176,
		WindowWillEnterFullScreen:                               1177,
		WindowWillEnterVersionBrowser:                           1178,
		WindowWillExitFullScreen:                                1179,
		WindowWillExitVersionBrowser:                            1180,
		WindowWillFocus:                                         1181,
		WindowWillMiniaturize:                                   1182,
		WindowWillMove:                                          1183,
		WindowWillOrderOffScreen:                                1184,
		WindowWillOrderOnScreen:                                 1185,
		WindowWillResignMain:                                    1186,
		WindowWillResize:                                        1187,
		WindowWillUnfocus:                                       1188,
		WindowWillUpdate:                                        1189,
		WindowWillUpdateAlpha:                                   1190,
		WindowWillUpdateCollectionBehavior:                      1191,
		WindowWillUpdateCollectionProperties:                    1192,
		WindowWillUpdateShadow:                                  1193,
		WindowWillUpdateTitle:                                   1194,
		WindowWillUpdateToolbar:                                 1195,
		WindowWillUpdateVisibility:                              1196,
		WindowWillUseStandardFrame:                              1197,
		WindowZoomIn:                                            1198,
		WindowZoomOut:                                           1199,
		WindowZoomReset:                                         1200,
		WebViewWebContentProcessDidTerminate:                    1267,
	}
}

var Windows = newWindowsEvents()

type windowsEvents struct {
	APMPowerSettingChange      ApplicationEventType
	APMPowerStatusChange       ApplicationEventType
	APMResumeAutomatic         ApplicationEventType
	APMResumeSuspend           ApplicationEventType
	APMSuspend                 ApplicationEventType
	ApplicationStarted         ApplicationEventType
	SystemThemeChanged         ApplicationEventType
	WebViewNavigationCompleted WindowEventType
	WindowActive               WindowEventType
	WindowBackgroundErase      WindowEventType
	WindowClickActive          WindowEventType
	WindowClosing              WindowEventType
	WindowDidMove              WindowEventType
	WindowDidResize            WindowEventType
	WindowDPIChanged           WindowEventType
	WindowDragDrop             WindowEventType
	WindowDragEnter            WindowEventType
	WindowDragLeave            WindowEventType
	WindowDragOver             WindowEventType
	WindowEndMove              WindowEventType
	WindowEndResize            WindowEventType
	WindowFullscreen           WindowEventType
	WindowHide                 WindowEventType
	WindowInactive             WindowEventType
	WindowKeyDown              WindowEventType
	WindowKeyUp                WindowEventType
	WindowKillFocus            WindowEventType
	WindowNonClientHit         WindowEventType
	WindowNonClientMouseDown   WindowEventType
	WindowNonClientMouseLeave  WindowEventType
	WindowNonClientMouseMove   WindowEventType
	WindowNonClientMouseUp     WindowEventType
	WindowPaint                WindowEventType
	WindowRestore              WindowEventType
	WindowSetFocus             WindowEventType
	WindowShow                 WindowEventType
	WindowStartMove            WindowEventType
	WindowStartResize          WindowEventType
	WindowUnFullscreen         WindowEventType
	WindowZOrderChanged        WindowEventType
	WindowMinimise             WindowEventType
	WindowUnMinimise           WindowEventType
	WindowMaximise             WindowEventType
	WindowUnMaximise           WindowEventType
}

func newWindowsEvents() windowsEvents {
	return windowsEvents{
		APMPowerSettingChange:      1201,
		APMPowerStatusChange:       1202,
		APMResumeAutomatic:         1203,
		APMResumeSuspend:           1204,
		APMSuspend:                 1205,
		ApplicationStarted:         1206,
		SystemThemeChanged:         1207,
		WebViewNavigationCompleted: 1208,
		WindowActive:               1209,
		WindowBackgroundErase:      1210,
		WindowClickActive:          1211,
		WindowClosing:              1212,
		WindowDidMove:              1213,
		WindowDidResize:            1214,
		WindowDPIChanged:           1215,
		WindowDragDrop:             1216,
		WindowDragEnter:            1217,
		WindowDragLeave:            1218,
		WindowDragOver:             1219,
		WindowEndMove:              1220,
		WindowEndResize:            1221,
		WindowFullscreen:           1222,
		WindowHide:                 1223,
		WindowInactive:             1224,
		WindowKeyDown:              1225,
		WindowKeyUp:                1226,
		WindowKillFocus:            1227,
		WindowNonClientHit:         1228,
		WindowNonClientMouseDown:   1229,
		WindowNonClientMouseLeave:  1230,
		WindowNonClientMouseMove:   1231,
		WindowNonClientMouseUp:     1232,
		WindowPaint:                1233,
		WindowRestore:              1234,
		WindowSetFocus:             1235,
		WindowShow:                 1236,
		WindowStartMove:            1237,
		WindowStartResize:          1238,
		WindowUnFullscreen:         1239,
		WindowZOrderChanged:        1240,
		WindowMinimise:             1241,
		WindowUnMinimise:           1242,
		WindowMaximise:             1243,
		WindowUnMaximise:           1244,
	}
}

var IOS = newIOSEvents()

type iosEvents struct {
	ApplicationDidBecomeActive             ApplicationEventType
	ApplicationDidEnterBackground          ApplicationEventType
	ApplicationDidFinishLaunching          ApplicationEventType
	ApplicationDidReceiveMemoryWarning     ApplicationEventType
	ApplicationWillEnterForeground         ApplicationEventType
	ApplicationWillResignActive            ApplicationEventType
	ApplicationWillTerminate               ApplicationEventType
	WindowDidLoad                          WindowEventType
	WindowWillAppear                       WindowEventType
	WindowDidAppear                        WindowEventType
	WindowWillDisappear                    WindowEventType
	WindowDidDisappear                     WindowEventType
	WindowSafeAreaInsetsChanged            WindowEventType
	WindowOrientationChanged               WindowEventType
	WindowTouchBegan                       WindowEventType
	WindowTouchMoved                       WindowEventType
	WindowTouchEnded                       WindowEventType
	WindowTouchCancelled                   WindowEventType
	WebViewDidStartNavigation              WindowEventType
	WebViewDidFinishNavigation             WindowEventType
	WebViewDidFailNavigation               WindowEventType
	WebViewDecidePolicyForNavigationAction WindowEventType
	BatteryChanged                         ApplicationEventType
	NetworkChanged                         ApplicationEventType
	ThemeChanged                           ApplicationEventType
	ScreenLocked                           ApplicationEventType
	ScreenUnlocked                         ApplicationEventType
}

func newIOSEvents() iosEvents {
	return iosEvents{
		ApplicationDidBecomeActive:             1245,
		ApplicationDidEnterBackground:          1246,
		ApplicationDidFinishLaunching:          1247,
		ApplicationDidReceiveMemoryWarning:     1248,
		ApplicationWillEnterForeground:         1249,
		ApplicationWillResignActive:            1250,
		ApplicationWillTerminate:               1251,
		WindowDidLoad:                          1252,
		WindowWillAppear:                       1253,
		WindowDidAppear:                        1254,
		WindowWillDisappear:                    1255,
		WindowDidDisappear:                     1256,
		WindowSafeAreaInsetsChanged:            1257,
		WindowOrientationChanged:               1258,
		WindowTouchBegan:                       1259,
		WindowTouchMoved:                       1260,
		WindowTouchEnded:                       1261,
		WindowTouchCancelled:                   1262,
		WebViewDidStartNavigation:              1263,
		WebViewDidFinishNavigation:             1264,
		WebViewDidFailNavigation:               1265,
		WebViewDecidePolicyForNavigationAction: 1266,
		BatteryChanged:                         1277,
		NetworkChanged:                         1278,
		ThemeChanged:                           1279,
		ScreenLocked:                           1280,
		ScreenUnlocked:                         1281,
	}
}

var Android = newAndroidEvents()

type androidEvents struct {
	ActivityCreated      ApplicationEventType
	ActivityStarted      ApplicationEventType
	ActivityResumed      ApplicationEventType
	ActivityPaused       ApplicationEventType
	ActivityStopped      ApplicationEventType
	ActivityDestroyed    ApplicationEventType
	ApplicationLowMemory ApplicationEventType
	WebViewPageStarted   WindowEventType
	WebViewPageFinished  WindowEventType
	BatteryChanged       ApplicationEventType
	NetworkChanged       ApplicationEventType
	ThemeChanged         ApplicationEventType
	ScreenLocked         ApplicationEventType
	ScreenUnlocked       ApplicationEventType
}

func newAndroidEvents() androidEvents {
	return androidEvents{
		ActivityCreated:      1268,
		ActivityStarted:      1269,
		ActivityResumed:      1270,
		ActivityPaused:       1271,
		ActivityStopped:      1272,
		ActivityDestroyed:    1273,
		ApplicationLowMemory: 1274,
		WebViewPageStarted:   1275,
		WebViewPageFinished:  1276,
		BatteryChanged:       1282,
		NetworkChanged:       1283,
		ThemeChanged:         1284,
		ScreenLocked:         1285,
		ScreenUnlocked:       1286,
	}
}

const eventToJSBase = 1024

func JSEvent(event uint) string {
	if event < eventToJSBase || event-eventToJSBase >= uint(len(eventToJS)) {
		return ""
	}
	return eventToJS[event-eventToJSBase]
}

var eventToJS = [...]string{
	"common:ApplicationOpenedWithFile",
	"common:ApplicationStarted",
	"common:ApplicationLaunchedWithUrl",
	"common:ThemeChanged",
	"common:SystemDidWake",
	"common:SystemWillSleep",
	"common:WindowClosing",
	"common:WindowDidMove",
	"common:WindowDidResize",
	"common:WindowDPIChanged",
	"common:WindowFilesDropped",
	"common:WindowFocus",
	"common:WindowFullscreen",
	"common:WindowHide",
	"common:WindowLostFocus",
	"common:WindowMaximise",
	"common:WindowMinimise",
	"common:WindowToggleFrameless",
	"common:WindowRestore",
	"common:WindowRuntimeReady",
	"common:WindowShow",
	"common:WindowUnFullscreen",
	"common:WindowUnMaximise",
	"common:WindowUnMinimise",
	"common:WindowZoom",
	"common:WindowZoomIn",
	"common:WindowZoomOut",
	"common:WindowZoomReset",
	"linux:ApplicationStartup",
	"linux:SystemDidWake",
	"linux:SystemThemeChanged",
	"linux:SystemWillSleep",
	"linux:WindowDeleteEvent",
	"linux:WindowDidMove",
	"linux:WindowDidResize",
	"linux:WindowFocusIn",
	"linux:WindowFocusOut",
	"linux:WindowLoadStarted",
	"linux:WindowLoadRedirected",
	"linux:WindowLoadCommitted",
	"linux:WindowLoadFinished",
	"mac:ApplicationDidBecomeActive",
	"mac:ApplicationDidChangeBackingProperties",
	"mac:ApplicationDidChangeEffectiveAppearance",
	"mac:ApplicationDidChangeIcon",
	"mac:ApplicationDidChangeOcclusionState",
	"mac:ApplicationDidChangeScreenParameters",
	"mac:ApplicationDidChangeStatusBarFrame",
	"mac:ApplicationDidChangeStatusBarOrientation",
	"mac:ApplicationDidChangeTheme",
	"mac:ApplicationDidFinishLaunching",
	"mac:ApplicationDidHide",
	"mac:ApplicationDidResignActive",
	"mac:ApplicationDidUnhide",
	"mac:ApplicationDidUpdate",
	"mac:ApplicationDidWake",
	"mac:ApplicationScreensDidSleep",
	"mac:ApplicationScreensDidWake",
	"mac:ApplicationShouldHandleReopen",
	"mac:ApplicationWillBecomeActive",
	"mac:ApplicationWillFinishLaunching",
	"mac:ApplicationWillHide",
	"mac:ApplicationWillResignActive",
	"mac:ApplicationWillSleep",
	"mac:ApplicationWillTerminate",
	"mac:ApplicationWillUnhide",
	"mac:ApplicationWillUpdate",
	"mac:MenuDidAddItem",
	"mac:MenuDidBeginTracking",
	"mac:MenuDidClose",
	"mac:MenuDidDisplayItem",
	"mac:MenuDidEndTracking",
	"mac:MenuDidHighlightItem",
	"mac:MenuDidOpen",
	"mac:MenuDidPopUp",
	"mac:MenuDidRemoveItem",
	"mac:MenuDidSendAction",
	"mac:MenuDidSendActionToItem",
	"mac:MenuDidUpdate",
	"mac:MenuWillAddItem",
	"mac:MenuWillBeginTracking",
	"mac:MenuWillDisplayItem",
	"mac:MenuWillEndTracking",
	"mac:MenuWillHighlightItem",
	"mac:MenuWillOpen",
	"mac:MenuWillPopUp",
	"mac:MenuWillRemoveItem",
	"mac:MenuWillSendAction",
	"mac:MenuWillSendActionToItem",
	"mac:MenuWillUpdate",
	"mac:WebViewDidCommitNavigation",
	"mac:WebViewDidFinishNavigation",
	"mac:WebViewDidReceiveServerRedirectForProvisionalNavigation",
	"mac:WebViewDidStartProvisionalNavigation",
	"mac:WindowDidBecomeKey",
	"mac:WindowDidBecomeMain",
	"mac:WindowDidBeginSheet",
	"mac:WindowDidChangeAlpha",
	"mac:WindowDidChangeBackingLocation",
	"mac:WindowDidChangeBackingProperties",
	"mac:WindowDidChangeCollectionBehavior",
	"mac:WindowDidChangeEffectiveAppearance",
	"mac:WindowDidChangeOcclusionState",
	"mac:WindowDidChangeOrderingMode",
	"mac:WindowDidChangeScreen",
	"mac:WindowDidChangeScreenParameters",
	"mac:WindowDidChangeScreenProfile",
	"mac:WindowDidChangeScreenSpace",
	"mac:WindowDidChangeScreenSpaceProperties",
	"mac:WindowDidChangeSharingType",
	"mac:WindowDidChangeSpace",
	"mac:WindowDidChangeSpaceOrderingMode",
	"mac:WindowDidChangeTitle",
	"mac:WindowDidChangeToolbar",
	"mac:WindowDidDeminiaturize",
	"mac:WindowDidEndSheet",
	"mac:WindowDidEnterFullScreen",
	"mac:WindowDidEnterVersionBrowser",
	"mac:WindowDidExitFullScreen",
	"mac:WindowDidExitVersionBrowser",
	"mac:WindowDidExpose",
	"mac:WindowDidFocus",
	"mac:WindowDidMiniaturize",
	"mac:WindowDidMove",
	"mac:WindowDidOrderOffScreen",
	"mac:WindowDidOrderOnScreen",
	"mac:WindowDidResignKey",
	"mac:WindowDidResignMain",
	"mac:WindowDidResize",
	"mac:WindowDidUpdate",
	"mac:WindowDidUpdateAlpha",
	"mac:WindowDidUpdateCollectionBehavior",
	"mac:WindowDidUpdateCollectionProperties",
	"mac:WindowDidUpdateShadow",
	"mac:WindowDidUpdateTitle",
	"mac:WindowDidUpdateToolbar",
	"mac:WindowDidZoom",
	"mac:WindowFileDraggingEntered",
	"mac:WindowFileDraggingExited",
	"mac:WindowFileDraggingPerformed",
	"mac:WindowHide",
	"mac:WindowMaximise",
	"mac:WindowUnMaximise",
	"mac:WindowMinimise",
	"mac:WindowUnMinimise",
	"mac:WindowShouldClose",
	"mac:WindowShow",
	"mac:WindowWillBecomeKey",
	"mac:WindowWillBecomeMain",
	"mac:WindowWillBeginSheet",
	"mac:WindowWillChangeOrderingMode",
	"mac:WindowWillClose",
	"mac:WindowWillDeminiaturize",
	"mac:WindowWillEnterFullScreen",
	"mac:WindowWillEnterVersionBrowser",
	"mac:WindowWillExitFullScreen",
	"mac:WindowWillExitVersionBrowser",
	"mac:WindowWillFocus",
	"mac:WindowWillMiniaturize",
	"mac:WindowWillMove",
	"mac:WindowWillOrderOffScreen",
	"mac:WindowWillOrderOnScreen",
	"mac:WindowWillResignMain",
	"mac:WindowWillResize",
	"mac:WindowWillUnfocus",
	"mac:WindowWillUpdate",
	"mac:WindowWillUpdateAlpha",
	"mac:WindowWillUpdateCollectionBehavior",
	"mac:WindowWillUpdateCollectionProperties",
	"mac:WindowWillUpdateShadow",
	"mac:WindowWillUpdateTitle",
	"mac:WindowWillUpdateToolbar",
	"mac:WindowWillUpdateVisibility",
	"mac:WindowWillUseStandardFrame",
	"mac:WindowZoomIn",
	"mac:WindowZoomOut",
	"mac:WindowZoomReset",
	"windows:APMPowerSettingChange",
	"windows:APMPowerStatusChange",
	"windows:APMResumeAutomatic",
	"windows:APMResumeSuspend",
	"windows:APMSuspend",
	"windows:ApplicationStarted",
	"windows:SystemThemeChanged",
	"windows:WebViewNavigationCompleted",
	"windows:WindowActive",
	"windows:WindowBackgroundErase",
	"windows:WindowClickActive",
	"windows:WindowClosing",
	"windows:WindowDidMove",
	"windows:WindowDidResize",
	"windows:WindowDPIChanged",
	"windows:WindowDragDrop",
	"windows:WindowDragEnter",
	"windows:WindowDragLeave",
	"windows:WindowDragOver",
	"windows:WindowEndMove",
	"windows:WindowEndResize",
	"windows:WindowFullscreen",
	"windows:WindowHide",
	"windows:WindowInactive",
	"windows:WindowKeyDown",
	"windows:WindowKeyUp",
	"windows:WindowKillFocus",
	"windows:WindowNonClientHit",
	"windows:WindowNonClientMouseDown",
	"windows:WindowNonClientMouseLeave",
	"windows:WindowNonClientMouseMove",
	"windows:WindowNonClientMouseUp",
	"windows:WindowPaint",
	"windows:WindowRestore",
	"windows:WindowSetFocus",
	"windows:WindowShow",
	"windows:WindowStartMove",
	"windows:WindowStartResize",
	"windows:WindowUnFullscreen",
	"windows:WindowZOrderChanged",
	"windows:WindowMinimise",
	"windows:WindowUnMinimise",
	"windows:WindowMaximise",
	"windows:WindowUnMaximise",
	"ios:ApplicationDidBecomeActive",
	"ios:ApplicationDidEnterBackground",
	"ios:ApplicationDidFinishLaunching",
	"ios:ApplicationDidReceiveMemoryWarning",
	"ios:ApplicationWillEnterForeground",
	"ios:ApplicationWillResignActive",
	"ios:ApplicationWillTerminate",
	"ios:WindowDidLoad",
	"ios:WindowWillAppear",
	"ios:WindowDidAppear",
	"ios:WindowWillDisappear",
	"ios:WindowDidDisappear",
	"ios:WindowSafeAreaInsetsChanged",
	"ios:WindowOrientationChanged",
	"ios:WindowTouchBegan",
	"ios:WindowTouchMoved",
	"ios:WindowTouchEnded",
	"ios:WindowTouchCancelled",
	"ios:WebViewDidStartNavigation",
	"ios:WebViewDidFinishNavigation",
	"ios:WebViewDidFailNavigation",
	"ios:WebViewDecidePolicyForNavigationAction",
	"mac:WebViewWebContentProcessDidTerminate",
	"android:ActivityCreated",
	"android:ActivityStarted",
	"android:ActivityResumed",
	"android:ActivityPaused",
	"android:ActivityStopped",
	"android:ActivityDestroyed",
	"android:ApplicationLowMemory",
	"android:WebViewPageStarted",
	"android:WebViewPageFinished",
	"ios:BatteryChanged",
	"ios:NetworkChanged",
	"ios:ThemeChanged",
	"ios:ScreenLocked",
	"ios:ScreenUnlocked",
	"android:BatteryChanged",
	"android:NetworkChanged",
	"android:ThemeChanged",
	"android:ScreenLocked",
	"android:ScreenUnlocked",
	"common:BatteryChanged",
	"common:NetworkChanged",
	"common:ScreenLocked",
	"common:ScreenUnlocked",
	"common:LowMemory",
}
