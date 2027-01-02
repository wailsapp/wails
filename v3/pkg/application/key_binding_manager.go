package application

// KeyBindingManager manages all key binding operations
type KeyBindingManager struct {
	app          *App
	menuBindings map[string]*MenuItem
}

// newKeyBindingManager creates a new KeyBindingManager instance
func newKeyBindingManager(app *App) *KeyBindingManager {
	return &KeyBindingManager{
		app:          app,
		menuBindings: make(map[string]*MenuItem),
	}
}

// Add adds a key binding ignoring case so "Ctrl-X", "ctrl-x" etc are the same.
func (kbm *KeyBindingManager) Add(accelerator string, callback func(window Window)) {
	if a, err := parseAccelerator(accelerator); err != nil {
		globalApplication.error("invalid accelerator: %w", err)
		return
	} else {
		accelerator = a.String() // use the normalised format
	}
	kbm.app.keyBindingsLock.Lock()
	defer kbm.app.keyBindingsLock.Unlock()
	kbm.app.keyBindings[accelerator] = callback
}

// addMenuBinding keeps native menu shortcuts separate from user key bindings.
func (kbm *KeyBindingManager) addMenuBinding(item *MenuItem) {
	kbm.app.keyBindingsLock.Lock()
	defer kbm.app.keyBindingsLock.Unlock()
	kbm.menuBindings[item.accelerator.String()] = item
}

func (kbm *KeyBindingManager) removeMenuBinding(item *MenuItem) {
	kbm.app.keyBindingsLock.Lock()
	defer kbm.app.keyBindingsLock.Unlock()
	if key := item.accelerator.String(); kbm.menuBindings[key] == item {
		delete(kbm.menuBindings, key)
	}
}

// Remove removes a key binding
func (kbm *KeyBindingManager) Remove(accelerator string) {
	if a, err := parseAccelerator(accelerator); err == nil {
		accelerator = a.String() // normalised to match KeyBindingManager.Add()
	}
	kbm.app.keyBindingsLock.Lock()
	defer kbm.app.keyBindingsLock.Unlock()
	delete(kbm.app.keyBindings, accelerator)
	delete(kbm.menuBindings, accelerator)
}

// Process processes a key binding and returns true if handled
func (kbm *KeyBindingManager) Process(accelerator string, window Window) bool {
	if a, err := parseAccelerator(accelerator); err == nil {
		accelerator = a.String()
	}
	kbm.app.keyBindingsLock.RLock()
	callback, exists := kbm.app.keyBindings[accelerator]
	item := kbm.menuBindings[accelerator]
	kbm.app.keyBindingsLock.RUnlock()

	if exists && callback != nil {
		callback(window)
		return true
	}
	if item != nil && !suppressesApplicationMenuItem(window, kbm.app.applicationMenu, item) {
		item.handleClick()
		return true
	}
	return false
}

// stored returns the spelling a binding for canonical was added under: Add keeps what it
// is given, and a person may have written "ctrl+k" for what a platform reports as "Ctrl+K".
func (kbm *KeyBindingManager) stored(canonical string) string {
	kbm.app.keyBindingsLock.RLock()
	defer kbm.app.keyBindingsLock.RUnlock()
	if _, exact := kbm.app.keyBindings[canonical]; exact {
		return canonical
	}
	for accelerator := range kbm.app.keyBindings {
		if parsed, err := parseAccelerator(accelerator); err == nil && parsed.String() == canonical {
			return accelerator
		}
	}
	return canonical
}

// bound reports whether Process would do anything with accelerator in window.
func (kbm *KeyBindingManager) bound(accelerator string, window Window) bool {
	kbm.app.keyBindingsLock.RLock()
	callback := kbm.app.keyBindings[accelerator]
	item := kbm.menuBindings[accelerator]
	kbm.app.keyBindingsLock.RUnlock()
	return callback != nil || item != nil && !suppressesApplicationMenuItem(window, kbm.app.applicationMenu, item)
}

// KeyBinding represents a key binding with its accelerator and callback
type KeyBinding struct {
	Accelerator string
	Callback    func(window Window)
}

// GetAll returns all registered key bindings as a slice
func (kbm *KeyBindingManager) GetAll() []*KeyBinding {
	kbm.app.keyBindingsLock.RLock()
	defer kbm.app.keyBindingsLock.RUnlock()

	result := make([]*KeyBinding, 0, len(kbm.app.keyBindings)+len(kbm.menuBindings))
	for accelerator, callback := range kbm.app.keyBindings {
		result = append(result, &KeyBinding{
			Accelerator: accelerator,
			Callback:    callback,
		})
	}
	for accelerator, item := range kbm.menuBindings {
		if _, exists := kbm.app.keyBindings[accelerator]; exists {
			continue
		}
		result = append(result, &KeyBinding{
			Accelerator: accelerator,
			Callback: func(window Window) {
				if !suppressesApplicationMenuItem(window, kbm.app.applicationMenu, item) {
					item.handleClick()
				}
			},
		})
	}
	return result
}

// HandleWindowKeyEvent handles window key events (internal use)
func (kbm *KeyBindingManager) handleWindowKeyEvent(event *windowKeyEvent) {
	kbm.app.handleWindowKeyEvent(event)
}
