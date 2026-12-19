package commands

import (
	"encoding/xml"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUpdateBuildAssetsKeepsExecutionLevel(t *testing.T) {
	const standard = `<requestedExecutionLevel level="asInvoker" uiAccess="false"/>`
	const admin = `<requestedExecutionLevel level="requireAdministrator" uiAccess="false"/>`
	update := func(dir string) error {
		return UpdateBuildAssets(&UpdateBuildAssetsOptions{Dir: dir, Name: "Level", ProductVersion: "1.2.3", Silent: true})
	}
	// setup returns a generated build folder and its manifest.
	setup := func(t *testing.T) (dir, path, generated string) {
		t.Helper()
		dir = t.TempDir()
		require.NoError(t, update(dir))
		path = filepath.Join(dir, "windows", "wails.exe.manifest")
		content, err := os.ReadFile(path)
		require.NoError(t, err)
		require.Equal(t, 1, strings.Count(string(content), standard))
		return dir, path, string(content)
	}

	for name, test := range map[string]struct{ element, want string }{
		"unchanged":        {standard, standard},
		"self-closing":     {admin, admin},
		"closing tag":      {`<requestedExecutionLevel level="requireAdministrator" uiAccess="false"></requestedExecutionLevel>`, admin},
		"older comment":    {"<!-- " + standard + " -->\n" + admin, admin},
		"prefix and lines": {"<v3:requestedExecutionLevel xmlns:v3=\"urn:schemas-microsoft-com:asm.v3\"\n level='highestAvailable'\n uiAccess='true' />", `<requestedExecutionLevel level="highestAvailable" uiAccess="true"/>`},
		"no element":       {"", standard},
	} {
		t.Run(name, func(t *testing.T) {
			dir, path, generated := setup(t)
			// The rest of the manifest still gets the values of the template.
			old := strings.Replace(strings.Replace(generated, standard, test.element, 1), `version="1.2.3"`, `version="0.0.1"`, 1)
			require.NoError(t, os.WriteFile(path, []byte(old), 0o644))
			for range 2 {
				require.NoError(t, update(dir))
				got, err := os.ReadFile(path)
				require.NoError(t, err)
				assert.Equal(t, strings.Replace(generated, standard, test.want, 1), string(got))
				assert.NoError(t, xml.Unmarshal(got, new(struct{})))
			}
		})
	}

	// The update stops before it changes a file, and names the manifest.
	stops := func(t *testing.T, dir, path string) {
		t.Helper()
		plist := filepath.Join(dir, "darwin", "Info.plist")
		before, err := os.ReadFile(plist)
		require.NoError(t, err)
		assert.ErrorContains(t, update(dir), path)
		after, err := os.ReadFile(plist)
		require.NoError(t, err)
		assert.Equal(t, string(before), string(after))
		assert.NoFileExists(t, plist+".bak")
	}
	t.Run("damaged manifest", func(t *testing.T) {
		dir, path, _ := setup(t)
		require.NoError(t, os.WriteFile(path, []byte("<assembly><security>"), 0o644))
		stops(t, dir, path)
	})
	t.Run("unreadable manifest", func(t *testing.T) {
		if runtime.GOOS == "windows" || os.Geteuid() == 0 {
			t.Skip("the file mode does not prevent the read")
		}
		dir, path, _ := setup(t)
		require.NoError(t, os.Chmod(path, 0o200))
		stops(t, dir, path)
	})
	t.Run("another manifest", func(t *testing.T) {
		dir, _, generated := setup(t)
		custom := filepath.Join(dir, "windows", "custom.manifest")
		require.NoError(t, os.WriteFile(custom, []byte(generated), 0o444))
		require.NoError(t, update(dir))
		got, err := os.ReadFile(custom)
		require.NoError(t, err)
		assert.Equal(t, generated, string(got))
	})
}
