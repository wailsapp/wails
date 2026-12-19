package dock

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/wailsapp/wails/v3/pkg/application"
)

type recorder struct {
	calls []string
	err   error
	badge *string
}

func (r *recorder) add(format string, args ...any) {
	r.calls = append(r.calls, fmt.Sprintf(format, args...))
}
func (r *recorder) Startup(context.Context, application.ServiceOptions) error {
	r.add("startup")
	return r.err
}
func (r *recorder) Shutdown() error             { r.add("shutdown"); return r.err }
func (r *recorder) HideAppIcon()                { r.add("hide") }
func (r *recorder) ShowAppIcon()                { r.add("show") }
func (r *recorder) SetBadge(label string) error { r.add("set %s", label); return r.err }
func (r *recorder) SetCustomBadge(label string, o BadgeOptions) error {
	r.add("custom %s %s %d", label, o.FontName, o.FontSize)
	return r.err
}
func (r *recorder) RemoveBadge() error { r.add("remove"); return r.err }
func (r *recorder) GetBadge() *string  { r.add("get"); return r.badge }

func TestDockServiceDelegates(t *testing.T) {
	want, badge := errors.New("boom"), "7"
	impl := &recorder{err: want, badge: &badge}
	service := &DockService{impl: impl}
	assert.ErrorIs(t, service.ServiceStartup(context.Background(), application.ServiceOptions{}), want)
	service.HideAppIcon()
	service.ShowAppIcon()
	assert.ErrorIs(t, service.SetBadge("1"), want)
	assert.ErrorIs(t, service.SetCustomBadge("2", BadgeOptions{FontName: "f", FontSize: 9}), want)
	assert.ErrorIs(t, service.RemoveBadge(), want)
	assert.Same(t, &badge, service.GetBadge())
	assert.ErrorIs(t, service.ServiceShutdown(), want)
	assert.Equal(t, []string{"startup", "hide", "show", "set 1", "custom 2 f 9", "remove", "get", "shutdown"}, impl.calls)
	assert.Equal(t, "github.com/wailsapp/wails/v3/pkg/services/dock", service.ServiceName())
}
