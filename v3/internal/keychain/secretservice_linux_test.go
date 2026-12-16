//go:build linux && !android

package keychain

import (
	"sync"
	"testing"

	"github.com/godbus/dbus/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type secret struct {
	Session     dbus.ObjectPath
	Parameters  []byte
	Value       []byte
	ContentType string
}

// vault is a minimal unlocked Secret Service on the private bus.
type vault struct {
	mu     sync.Mutex
	conn   *dbus.Conn
	values map[string][]byte
}

const (
	sessionPath    = dbus.ObjectPath("/org/freedesktop/secrets/session")
	collectionPath = dbus.ObjectPath("/org/freedesktop/secrets/collection/test")
)

func (v *vault) OpenSession(string, dbus.Variant) (dbus.Variant, dbus.ObjectPath, *dbus.Error) {
	return dbus.MakeVariant(""), sessionPath, nil
}
func (v *vault) ReadAlias(string) (dbus.ObjectPath, *dbus.Error) { return collectionPath, nil }

func itemPath(key string) dbus.ObjectPath {
	path := "/org/freedesktop/secrets/item/"
	for _, c := range []byte(key) {
		path += string(rune('a'+c>>4)) + string(rune('a'+c&15))
	}
	return dbus.ObjectPath(path)
}

type collection struct{ v *vault }

func (c collection) SearchItems(attributes map[string]string) ([]dbus.ObjectPath, *dbus.Error) {
	c.v.mu.Lock()
	defer c.v.mu.Unlock()
	key := attributes["service"] + "/" + attributes["username"]
	if _, ok := c.v.values[key]; !ok {
		return []dbus.ObjectPath{}, nil
	}
	return []dbus.ObjectPath{itemPath(key)}, nil
}

func (c collection) CreateItem(properties map[string]dbus.Variant, s secret, replace bool) (dbus.ObjectPath, dbus.ObjectPath, *dbus.Error) {
	attributes := properties["org.freedesktop.Secret.Item.Attributes"].Value().(map[string]string)
	key := attributes["service"] + "/" + attributes["username"]
	c.v.mu.Lock()
	c.v.values[key] = s.Value
	c.v.mu.Unlock()
	path := itemPath(key)
	_ = c.v.conn.Export(item{c.v, key}, path, "org.freedesktop.Secret.Item")
	_ = c.v.conn.Export(unlocked{}, path, "org.freedesktop.DBus.Properties")
	return path, "/", nil
}

type item struct {
	v   *vault
	key string
}

func (i item) GetSecret(session dbus.ObjectPath) (secret, *dbus.Error) {
	i.v.mu.Lock()
	defer i.v.mu.Unlock()
	return secret{session, []byte{}, i.v.values[i.key], "text/plain"}, nil
}
func (i item) Delete() (dbus.ObjectPath, *dbus.Error) {
	i.v.mu.Lock()
	defer i.v.mu.Unlock()
	delete(i.v.values, i.key)
	return "/", nil
}

type unlocked struct{}

func (unlocked) Get(string, string) (dbus.Variant, *dbus.Error) { return dbus.MakeVariant(false), nil }

func startVault(t *testing.T) *vault {
	t.Helper()
	if privateBusAddress == "" {
		t.Skip("dbus-daemon is not available")
	}
	conn, err := dbus.Connect(privateBusAddress)
	require.NoError(t, err)
	t.Cleanup(func() { _ = conn.Close() })
	v := &vault{conn: conn, values: map[string][]byte{}}
	require.NoError(t, conn.Export(v, "/org/freedesktop/secrets", "org.freedesktop.Secret.Service"))
	require.NoError(t, conn.Export(collection{v}, collectionPath, "org.freedesktop.Secret.Collection"))
	require.NoError(t, conn.Export(unlocked{}, collectionPath, "org.freedesktop.DBus.Properties"))
	reply, err := conn.RequestName("org.freedesktop.secrets", dbus.NameFlagDoNotQueue)
	require.NoError(t, err)
	require.Equal(t, dbus.RequestNameReplyPrimaryOwner, reply)
	return v
}

func TestVaultRoundTrip(t *testing.T) {
	v := startVault(t)
	t.Setenv("WAILS_PGP_PASSWORD", "")
	const key = KeyPGPPassword
	assert.False(t, Exists(key))
	_, err := Get(key)
	assert.EqualError(t, err, `credential "pgp-password" not found in keychain (set with: wails3 setup signing, or set env var WAILS_PGP_PASSWORD)`)
	require.NoError(t, Delete(key), "deleting an absent credential succeeds")

	require.NoError(t, Set(key, "s3cret"))
	v.mu.Lock()
	assert.Equal(t, map[string][]byte{"wails/pgp-password": []byte("s3cret")}, v.values)
	v.mu.Unlock()
	value, err := Get(key)
	require.NoError(t, err)
	assert.Equal(t, "s3cret", value)
	assert.True(t, Exists(key))
	require.NoError(t, Delete(key))
	assert.False(t, Exists(key))
}

func TestVaultUnavailable(t *testing.T) {
	t.Setenv("DBUS_SESSION_BUS_ADDRESS", "unix:path=/nonexistent/wails-test-bus")
	t.Setenv("WAILS_PGP_PASSWORD", "")
	assert.ErrorContains(t, Set(KeyPGPPassword, "v"), "failed to store credential in keychain: ")
	_, err := Get(KeyPGPPassword)
	assert.ErrorContains(t, err, "failed to retrieve credential from keychain: ")
	assert.ErrorContains(t, Delete(KeyPGPPassword), "failed to delete credential from keychain: ")
	assert.False(t, Exists(KeyPGPPassword))
	assert.Equal(t, "WINDOWS_CERT_PASSWORD", toEnvName(KeyWindowsCertPassword))
	assert.Equal(t, "A_B9.C", toEnvName("a-B9.c"))
}
