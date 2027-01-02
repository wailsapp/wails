//go:build js

package dock

import (
	"context"
	"errors"

	"github.com/wailsapp/wails/v3/pkg/application"
)

var errNotInBrowser = errors.New("badges are not available in the browser")

type jsDock struct{}

// New creates a dock service, which has no dock to work with in a web page.
func New() *DockService { return &DockService{impl: jsDock{}} }

// NewWithOptions creates a dock service. A web page has no use for the options.
func NewWithOptions(BadgeOptions) *DockService { return New() }

func (jsDock) Startup(context.Context, application.ServiceOptions) error { return nil }
func (jsDock) Shutdown() error                                           { return nil }
func (jsDock) HideAppIcon()                                              {}
func (jsDock) ShowAppIcon()                                              {}
func (jsDock) SetBadge(string) error                                     { return errNotInBrowser }
func (jsDock) SetCustomBadge(string, BadgeOptions) error                 { return errNotInBrowser }
func (jsDock) RemoveBadge() error                                        { return errNotInBrowser }
func (jsDock) GetBadge() *string                                         { return nil }
