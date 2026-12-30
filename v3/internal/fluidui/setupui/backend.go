// Package setupui is the native window of wails3 setup: the web setup wizard's
// pages, drawn with the toolkit, on the same backend. The backend is
// setupwizard.Wizard, called in this process; the HTTP server that answers the
// web wizard is not started.
package setupui

import (
	"time"

	"github.com/wailsapp/wails/v3/internal/setupwizard"
)

// Backend is what the wizard asks of setupwizard.Wizard. Each method matches one
// of the web wizard's API routes, which call the same method.
type Backend interface {
	State() setupwizard.WizardState
	CheckDependencies() []setupwizard.DependencyStatus
	CheckMobileDependencies(ios, android bool) []setupwizard.DependencyStatus
	InstallDependency(command string) setupwizard.InstallResponse
	Docker() setupwizard.DockerStatus
	DockerProgress() setupwizard.DockerStatus
	StartDockerPull()
	DockerLogs() string
	Defaults() (setupwizard.GlobalDefaults, error)
	SaveDefaults(setupwizard.GlobalDefaults) (string, error)
	SigningStatus() setupwizard.SigningStatus
	Signing() (setupwizard.SigningDefaults, error)
	SaveSigning(setupwizard.SigningDefaults) error
	CreateNotarizationProfile(profileName, appleID, teamID string) setupwizard.NotarizeResult
	NotarizationStatus() setupwizard.NotarizeStatus
	CancelNotarization()
	CreateGPGKey(name, email, passphrase string) setupwizard.KeyResult
	ExportGPGKey(keyID, passphrase string) setupwizard.KeyResult
	CreateWindowsCert(commonName, password string) setupwizard.CertResult
	Complete() (dockerBuilding bool, duration time.Duration)
	BugReport(step string) (url, body string)
}

var _ Backend = (*setupwizard.Wizard)(nil)

// Platform is what the window's host does for the wizard.
type Platform struct {
	// OpenURL opens a page in the user's browser.
	OpenURL func(url string) error
	// CopyText puts text on the clipboard.
	CopyText func(text string) error
	// SetDark shows the window light or dark, as the sidebar's button asks.
	SetDark func(dark bool)
	// Shown is told once, when the window has first been drawn.
	Shown func()
}
