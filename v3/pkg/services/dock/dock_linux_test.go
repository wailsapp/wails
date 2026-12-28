//go:build linux && !android

package dock

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/wailsapp/wails/v3/pkg/application"
)

func TestLinuxDockIsInert(t *testing.T) {
	for _, service := range []*DockService{New(), NewWithOptions(BadgeOptions{FontSize: 3})} {
		assert.NoError(t, service.ServiceStartup(context.Background(), application.ServiceOptions{}))
		service.HideAppIcon()
		service.ShowAppIcon()
		assert.NoError(t, service.SetBadge("1"))
		assert.NoError(t, service.SetCustomBadge("1", BadgeOptions{}))
		assert.Nil(t, service.GetBadge())
		assert.NoError(t, service.RemoveBadge())
		assert.NoError(t, service.ServiceShutdown())
	}
}
