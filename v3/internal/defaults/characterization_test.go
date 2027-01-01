package defaults

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"
)

// The key names are a file format users hand-edit and a JSON contract with the
// setup UI, so every one of them is pinned.
func TestSerialisedKeysSnapshot(t *testing.T) {
	data, err := json.MarshalIndent(Default(), "", "  ")
	require.NoError(t, err)
	assertGolden(t, "default.json", string(data)+"\n")

	full := Default()
	full.Author = AuthorDefaults{Name: "A", Company: "C"}
	full.Project.Framework, full.Project.Language, full.Project.UseInterfaces = "react", "TypeScript", false
	full.Signing = SigningDefaults{
		Darwin:  DarwinSigningDefaults{"identity", "team", "profile", "entitlements", "p12", "apikey", "keyid", "issuer"},
		Windows: WindowsSigningDefaults{"certificate", "thumbprint", "timestamp", "provider", "cloudkey"},
		Linux:   LinuxSigningDefaults{"gpgkey", "gpgid", "role"},
	}
	encoded, err := yaml.Marshal(full)
	require.NoError(t, err)
	assertGolden(t, "full.yaml", string(encoded))
	var decoded GlobalDefaults
	require.NoError(t, yaml.Unmarshal(encoded, &decoded))
	assert.Equal(t, full, decoded)
}
