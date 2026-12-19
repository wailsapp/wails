package application

// Construction of platform implementations goes through the functions below so
// that headless tests can substitute recording mocks. Every override is nil in
// a real application, where each function simply calls the platform
// constructor. They are assigned by tests only and are deliberately unexported:
// this is not part of the public API.
var platformOverrides struct {
	app            func(*App) platformApp
	window         func(*WebviewWindow) webviewWindowImpl
	menu           func(*Menu) menuImpl
	systemTray     func(*SystemTray) systemTrayImpl
	messageDialog  func(*MessageDialog) messageDialogImpl
	openFileDialog func(*OpenFileDialogStruct) openFileDialogImpl
	saveFileDialog func(*SaveFileDialogStruct) saveFileDialogImpl
}

func makePlatformApp(a *App) platformApp {
	if platformOverrides.app != nil {
		return platformOverrides.app(a)
	}
	return newPlatformApp(a)
}

func makeWindowImpl(w *WebviewWindow) webviewWindowImpl {
	if platformOverrides.window != nil {
		return platformOverrides.window(w)
	}
	return newWindowImpl(w)
}

func makeMenuImpl(m *Menu) menuImpl {
	if platformOverrides.menu != nil {
		return platformOverrides.menu(m)
	}
	return newMenuImpl(m)
}

func makeSystemTrayImpl(s *SystemTray) systemTrayImpl {
	if platformOverrides.systemTray != nil {
		return platformOverrides.systemTray(s)
	}
	return newSystemTrayImpl(s)
}

func makeMessageDialogImpl(d *MessageDialog) messageDialogImpl {
	if platformOverrides.messageDialog != nil {
		return platformOverrides.messageDialog(d)
	}
	return newDialogImpl(d)
}

func makeOpenFileDialogImpl(d *OpenFileDialogStruct) openFileDialogImpl {
	if platformOverrides.openFileDialog != nil {
		return platformOverrides.openFileDialog(d)
	}
	return newOpenFileDialogImpl(d)
}

func makeSaveFileDialogImpl(d *SaveFileDialogStruct) saveFileDialogImpl {
	if platformOverrides.saveFileDialog != nil {
		return platformOverrides.saveFileDialog(d)
	}
	return newSaveFileDialogImpl(d)
}
