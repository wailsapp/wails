package stage

import "errors"

var ErrMotionPreferenceUnavailable = errors.New("system motion preference unavailable")

// SystemReducedMotion reads the platform's accessibility preference. Call on
// the main thread during startup, before RunGame, then assign UI.ReducedMotion.
// It does not install a watcher or override an application's explicit choice.
// Linux uses the settings portal through gdbus, with a bounded startup query;
// unavailable tools, portals or settings return an error, not a preference.
func SystemReducedMotion() (bool, error) { return readReducedMotion() }
