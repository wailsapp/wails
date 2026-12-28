//go:build linux && !android

package notifier

import (
	"context"
	"fmt"
	"reflect"
	"testing"
	"time"

	"github.com/godbus/dbus/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const itemPath = dbus.ObjectPath("/StatusNotifierItem")

type properties map[string]any

func (p properties) Get(iface, name string) (dbus.Variant, *dbus.Error) {
	if value, ok := p[name]; ok && iface == InterfaceStatusNotifierItem {
		return dbus.MakeVariant(value), nil
	}
	return dbus.Variant{}, dbus.NewError("test.Unknown", []any{iface + "." + name})
}

type item struct {
	UnimplementedStatusNotifierItem
	calls chan string
}

func (i *item) Activate(x, y int32) *dbus.Error {
	i.calls <- fmt.Sprint("activate ", x, y)
	return nil
}
func (i *item) Scroll(delta int32, orientation string) *dbus.Error {
	i.calls <- fmt.Sprint("scroll ", delta, orientation)
	return nil
}

func connect(t *testing.T) *dbus.Conn {
	t.Helper()
	if privateBusAddress == "" {
		t.Skip("dbus-daemon is not available")
	}
	conn, err := dbus.Connect(privateBusAddress)
	require.NoError(t, err)
	t.Cleanup(func() { _ = conn.Close() })
	return conn
}

type pixmap = struct {
	V0 int32
	V1 int32
	V2 []byte
}

func TestMethodsAndProperties(t *testing.T) {
	server, client := connect(t), connect(t)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	implementation := &item{calls: make(chan string, 4)}
	require.NoError(t, ExportStatusNotifierItem(server, itemPath, implementation))
	images := []pixmap{{1, 2, []byte{3}}}
	tooltip := struct {
		V0 string
		V1 []pixmap
		V2 string
		V3 string
	}{"icon", images, "title", "body"}
	require.NoError(t, server.Export(properties{
		"Category": "ApplicationStatus", "Id": "id", "Title": "title", "Status": "Active", "WindowId": int32(5),
		"IconThemePath": "/theme", "Menu": dbus.ObjectPath("/menu"), "ItemIsMenu": true, "IconName": "icon",
		"IconPixmap": images, "OverlayIconName": "overlay", "OverlayIconPixmap": images,
		"AttentionIconName": "attention", "AttentionIconPixmap": images, "AttentionMovieName": "movie",
		"ToolTip": tooltip,
	}, itemPath, "org.freedesktop.DBus.Properties"))
	remote := NewStatusNotifierItem(client.Object(server.Names()[0], itemPath))

	require.NoError(t, remote.Activate(ctx, 1, 2))
	assert.Equal(t, "activate 1 2", <-implementation.calls)
	require.NoError(t, remote.Scroll(ctx, -3, "vertical"))
	assert.Equal(t, "scroll -3vertical", <-implementation.calls)
	for _, err := range []error{remote.ContextMenu(ctx, 0, 0), remote.SecondaryActivate(ctx, 0, 0)} {
		assert.Equal(t, dbus.ErrMsgUnknownMethod.Name, err.(dbus.Error).Name)
	}

	get := func(value any, err error) any {
		require.NoError(t, err)
		return value
	}
	assert.Equal(t, "ApplicationStatus", get(remote.GetCategory(ctx)))
	assert.Equal(t, "id", get(remote.GetId(ctx)))
	assert.Equal(t, "title", get(remote.GetTitle(ctx)))
	assert.Equal(t, "Active", get(remote.GetStatus(ctx)))
	assert.Equal(t, int32(5), get(remote.GetWindowId(ctx)))
	assert.Equal(t, "/theme", get(remote.GetIconThemePath(ctx)))
	assert.Equal(t, dbus.ObjectPath("/menu"), get(remote.GetMenu(ctx)))
	assert.Equal(t, true, get(remote.GetItemIsMenu(ctx)))
	assert.Equal(t, "icon", get(remote.GetIconName(ctx)))
	assert.Equal(t, "overlay", get(remote.GetOverlayIconName(ctx)))
	assert.Equal(t, "attention", get(remote.GetAttentionIconName(ctx)))
	assert.Equal(t, "movie", get(remote.GetAttentionMovieName(ctx)))
	want := fmt.Sprint(images)
	assert.Equal(t, want, fmt.Sprint(get(remote.GetIconPixmap(ctx))))
	assert.Equal(t, want, fmt.Sprint(get(remote.GetOverlayIconPixmap(ctx))))
	assert.Equal(t, want, fmt.Sprint(get(remote.GetAttentionIconPixmap(ctx))))
	assert.Equal(t, fmt.Sprint(tooltip), fmt.Sprint(get(remote.GetToolTip(ctx))))

	require.NoError(t, UnexportStatusNotifierItem(server, itemPath))
	assert.Error(t, remote.Activate(ctx, 1, 2))
}

func TestSignalsRoundTrip(t *testing.T) {
	sender, receiver := connect(t), connect(t)
	received := make(chan *dbus.Signal, 32)
	receiver.Signal(received)
	signals := []Signal{
		&StatusNotifierItem_NewTitleSignal{Path: itemPath},
		&StatusNotifierItem_NewIconSignal{Path: itemPath},
		&StatusNotifierItem_NewAttentionIconSignal{Path: itemPath},
		&StatusNotifierItem_NewOverlayIconSignal{Path: itemPath},
		&StatusNotifierItem_NewStatusSignal{Path: itemPath, Body: &StatusNotifierItem_NewStatusSignalBody{Status: "Passive"}},
		&StatusNotifierItem_NewIconThemePathSignal{Path: itemPath, Body: &StatusNotifierItem_NewIconThemePathSignalBody{IconThemePath: "/theme"}},
		&StatusNotifierItem_NewMenuSignal{Path: itemPath},
	}
	names := []string{"NewTitle", "NewIcon", "NewAttentionIcon", "NewOverlayIcon", "NewStatus", "NewIconThemePath", "NewMenu"}
	for i, signal := range signals {
		assert.Equal(t, names[i], signal.Name())
		assert.Equal(t, "org.kde.StatusNotifierItem", signal.Interface())
		assert.Empty(t, signal.Sender())
		require.NoError(t, AddMatchSignal(receiver, signal, dbus.WithMatchObjectPath(itemPath)))
		require.NoError(t, Emit(sender, signal))
		for {
			var raw *dbus.Signal
			select {
			case raw = <-received:
			case <-time.After(5 * time.Second):
				t.Fatal("signal not delivered: " + names[i])
			}
			if raw.Name == "org.freedesktop.DBus.NameAcquired" {
				continue
			}
			typed, err := LookupSignal(raw)
			require.NoError(t, err)
			assert.Equal(t, reflect.TypeOf(signal), reflect.TypeOf(typed))
			assert.Equal(t, sender.Names()[0], typed.Sender())
			assert.Equal(t, itemPath, typed.path())
			assert.Equal(t, fmt.Sprint(valuesOf(signal)), fmt.Sprint(valuesOf(typed)))
			break
		}
		require.NoError(t, RemoveMatchSignal(receiver, signal, dbus.WithMatchObjectPath(itemPath)))
	}
}

// valuesOf tolerates the nil bodies of signals that carry no arguments.
func valuesOf(s Signal) []any { return s.values() }

func TestLookupSignalRejections(t *testing.T) {
	_, err := LookupSignal(&dbus.Signal{Name: "org.kde.StatusNotifierItem.Other"})
	assert.ErrorIs(t, err, ErrUnknownSignal)
	for name, message := range map[string]string{
		"NewStatus":        "prop .Status is int, not string",
		"NewIconThemePath": "prop .IconThemePath is int, not string",
	} {
		_, err := LookupSignal(&dbus.Signal{Name: InterfaceStatusNotifierItem + "." + name, Body: []any{1}})
		assert.EqualError(t, err, message)
	}
	assert.Equal(t, InterfaceStatusNotifierItem, (&UnimplementedStatusNotifierItem{}).iface())
}
