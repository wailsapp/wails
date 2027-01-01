//go:build (!darwin && !linux && !windows && !js) || ios || android

package stage

func readReducedMotion() (bool, error) { return false, ErrMotionPreferenceUnavailable }
