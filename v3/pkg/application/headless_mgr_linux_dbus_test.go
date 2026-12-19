//go:build linux && !android && !server

package application

import (
	"net/http"
	"path/filepath"
	"testing"
)

// Without a session bus New carries on without single instance. The bus address
// is redirected so that the user's real bus is never contacted.
func TestHeadlessMgrNewWithoutSessionBus(t *testing.T) {
	t.Setenv("DBUS_SESSION_BUS_ADDRESS", "unix:path="+filepath.Join(t.TempDir(), "none"))
	app := mgrNew(t, Options{
		Transport:      nullTransport{},
		Assets:         AssetOptions{Handler: http.NotFoundHandler()},
		SingleInstance: &SingleInstanceOptions{UniqueID: "com.example.headlessmgr"},
	})
	if app.singleInstanceManager != nil {
		t.Error("manager kept without a bus")
	}
}
