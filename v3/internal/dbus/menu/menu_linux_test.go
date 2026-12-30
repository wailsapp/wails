//go:build linux && !android

package menu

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

const menuPath = dbus.ObjectPath("/StatusNotifierMenu")

type props = struct {
	V0 int32
	V1 map[string]dbus.Variant
}

type removed = struct {
	V0 int32
	V1 []string
}

type event = struct {
	V0 int32
	V1 string
	V2 dbus.Variant
	V3 uint32
}

type properties map[string]any

func (p properties) Get(iface, name string) (dbus.Variant, *dbus.Error) {
	if value, ok := p[name]; ok && iface == InterfaceDbusmenu {
		return dbus.MakeVariant(value), nil
	}
	return dbus.Variant{}, dbus.NewError("test.Unknown", []any{iface + "." + name})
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

type partial struct{ UnimplementedDbusmenu }

func (partial) AboutToShow(id int32) (bool, *dbus.Error) { return id == 4, nil }

func TestUnimplementedMethodsAndProperties(t *testing.T) {
	server, client := connect(t), connect(t)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	require.NoError(t, ExportDbusmenu(server, menuPath, &partial{}))
	require.NoError(t, server.Export(properties{
		"Version": uint32(3), "TextDirection": "ltr", "Status": "normal", "IconThemePath": []string{"/theme"},
	}, menuPath, "org.freedesktop.DBus.Properties"))
	remote := NewDbusmenu(client.Object(server.Names()[0], menuPath))

	unknown := func(err error) {
		t.Helper()
		require.Error(t, err)
		assert.Equal(t, dbus.ErrMsgUnknownMethod.Name, err.(dbus.Error).Name)
	}
	_, _, err := remote.GetLayout(ctx, 0, -1, nil)
	unknown(err)
	_, err = remote.GetGroupProperties(ctx, []int32{1}, nil)
	unknown(err)
	_, err = remote.GetProperty(ctx, 1, "label")
	unknown(err)
	unknown(remote.Event(ctx, 1, "clicked", dbus.MakeVariant(""), 0))
	_, err = remote.EventGroup(ctx, []event{{1, "clicked", dbus.MakeVariant(""), 0}})
	unknown(err)
	_, _, err = remote.AboutToShowGroup(ctx, []int32{1})
	unknown(err)
	needUpdate, err := remote.AboutToShow(ctx, 4)
	require.NoError(t, err)
	assert.True(t, needUpdate)

	version, err := remote.GetVersion(ctx)
	require.NoError(t, err)
	assert.Equal(t, uint32(3), version)
	direction, err := remote.GetTextDirection(ctx)
	require.NoError(t, err)
	assert.Equal(t, "ltr", direction)
	status, err := remote.GetStatus(ctx)
	require.NoError(t, err)
	assert.Equal(t, "normal", status)
	themes, err := remote.GetIconThemePath(ctx)
	require.NoError(t, err)
	assert.Equal(t, []string{"/theme"}, themes)

	require.NoError(t, UnexportDbusmenu(server, menuPath))
	_, err = remote.AboutToShow(ctx, 4)
	assert.Error(t, err)
	assert.Equal(t, InterfaceDbusmenu, (&UnimplementedDbusmenu{}).iface())
}

func TestSignalsRoundTrip(t *testing.T) {
	sender, receiver := connect(t), connect(t)
	received := make(chan *dbus.Signal, 8)
	receiver.Signal(received)
	signals := []Signal{
		&Dbusmenu_ItemsPropertiesUpdatedSignal{Path: menuPath, Body: &Dbusmenu_ItemsPropertiesUpdatedSignalBody{
			UpdatedProps: []props{{1, map[string]dbus.Variant{"label": dbus.MakeVariant("x")}}},
			RemovedProps: []removed{{2, []string{"enabled"}}},
		}},
		&Dbusmenu_LayoutUpdatedSignal{Path: menuPath, Body: &Dbusmenu_LayoutUpdatedSignalBody{Revision: 7, Parent: 1}},
		&Dbusmenu_ItemActivationRequestedSignal{Path: menuPath, Body: &Dbusmenu_ItemActivationRequestedSignalBody{Id: 3, Timestamp: 9}},
	}
	names := []string{"ItemsPropertiesUpdated", "LayoutUpdated", "ItemActivationRequested"}
	for i, signal := range signals {
		assert.Equal(t, names[i], signal.Name())
		assert.Equal(t, "com.canonical.dbusmenu", signal.Interface())
		assert.Empty(t, signal.Sender())
		require.NoError(t, AddMatchSignal(receiver, signal))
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
			if i == 0 {
				// Current behaviour: godbus delivers a(ia{sv}) as [][]interface{}, so the
				// struct-slice assertion never matches a signal received off the wire.
				assert.EqualError(t, err, "prop .UpdatedProps is [][]interface {}, not []struct {V0 int32;V1 map[string]dbus.Variant}")
				break
			}
			require.NoError(t, err)
			assert.Equal(t, reflect.TypeOf(signal), reflect.TypeOf(typed))
			assert.Equal(t, sender.Names()[0], typed.Sender())
			assert.Equal(t, menuPath, typed.path())
			assert.Equal(t, fmt.Sprint(signal.values()), fmt.Sprint(typed.values()))
			break
		}
		require.NoError(t, RemoveMatchSignal(receiver, signal))
	}
}

func TestLookupSignal(t *testing.T) {
	lookup := func(member string, body ...any) (Signal, error) {
		return LookupSignal(&dbus.Signal{Name: InterfaceDbusmenu + "." + member, Body: body})
	}
	_, err := lookup("Other")
	assert.ErrorIs(t, err, ErrUnknownSignal)

	typed, err := lookup("ItemsPropertiesUpdated", []props{{V0: 1}}, []removed{{V0: 2}})
	require.NoError(t, err)
	assert.Equal(t, []any{[]props{{V0: 1}}, []removed{{V0: 2}}}, typed.values())

	for _, tc := range []struct {
		member, message string
		body            []any
	}{
		{"ItemsPropertiesUpdated", "prop .UpdatedProps is int, not []struct {V0 int32;V1 map[string]dbus.Variant}", []any{1, 1}},
		{"ItemsPropertiesUpdated", "prop .RemovedProps is int, not []struct {V0 int32;V1 []string}", []any{[]props{}, 1}},
		{"LayoutUpdated", "prop .Revision is int, not uint32", []any{1, int32(1)}},
		{"LayoutUpdated", "prop .Parent is int, not int32", []any{uint32(1), 1}},
		{"ItemActivationRequested", "prop .Id is int, not int32", []any{1, uint32(1)}},
		{"ItemActivationRequested", "prop .Timestamp is int, not uint32", []any{int32(1), 1}},
	} {
		_, err := lookup(tc.member, tc.body...)
		assert.EqualError(t, err, tc.message)
	}
}
