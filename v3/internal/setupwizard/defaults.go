package setupwizard

import (
	"sync"

	"github.com/wailsapp/wails/v3/internal/defaults"
)

type GlobalDefaults = defaults.GlobalDefaults
type AuthorDefaults = defaults.AuthorDefaults
type ProjectDefaults = defaults.ProjectDefaults
type SigningDefaults = defaults.SigningDefaults
type DarwinSigningDefaults = defaults.DarwinSigningDefaults
type WindowsSigningDefaults = defaults.WindowsSigningDefaults
type LinuxSigningDefaults = defaults.LinuxSigningDefaults

// DefaultGlobalDefaults returns sensible defaults for first-time users
func DefaultGlobalDefaults() GlobalDefaults {
	return defaults.Default()
}

// GetDefaultsPath returns the path to the defaults.yaml file
func GetDefaultsPath() (string, error) {
	return defaults.GetDefaultsPath()
}

// LoadGlobalDefaults loads the global defaults from the config file
func LoadGlobalDefaults() (GlobalDefaults, error) {
	return defaults.Load()
}

// SaveGlobalDefaults saves the global defaults to the config file
func SaveGlobalDefaults(d GlobalDefaults) error {
	return defaults.Save(d)
}

// defaultsMu serialises changes to the defaults file in this process: the
// wizard saves the form, exports keys and records notarization from different
// goroutines, and each one loads the file, changes a part and saves it.
var defaultsMu sync.Mutex

// loadError is updateDefaults failing to read the file, before changing anything.
type loadError struct{ error }

func (e loadError) Unwrap() error { return e.error }

// updateDefaults loads the defaults file, applies change and saves it, with no
// other update in between, so one writer never puts back what another changed.
func updateDefaults(change func(*GlobalDefaults) error) error {
	defaultsMu.Lock()
	defer defaultsMu.Unlock()
	d, err := LoadGlobalDefaults()
	if err != nil {
		return loadError{err}
	}
	if err := change(&d); err != nil {
		return err
	}
	return SaveGlobalDefaults(d)
}
