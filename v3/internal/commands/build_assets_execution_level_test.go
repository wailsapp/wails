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
	"github.com/tc-hib/winres"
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
		"only a level":     {`<requestedExecutionLevel level="requireAdministrator"/>`, admin},
		"escaped value":    {`<requestedExecutionLevel level="a&quot;&lt;b" uiAccess="false"/>`, `<requestedExecutionLevel level="a&#34;&lt;b" uiAccess="false"/>`},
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

	for name, change := range map[string]func(string) string{
		"byte order mark":        func(manifest string) string { return "\ufeff" + manifest },
		"comment after the root": func(manifest string) string { return manifest + "\n<!-- end -->\n" },
	} {
		t.Run(name, func(t *testing.T) {
			dir, path, generated := setup(t)
			want := strings.Replace(generated, standard, admin, 1)
			old := change(want)
			require.NotEqual(t, want, old)
			require.NoError(t, os.WriteFile(path, []byte(old), 0o644))
			require.NoError(t, update(dir))
			got, err := os.ReadFile(path)
			require.NoError(t, err)
			assert.Equal(t, want, string(got))
		})
	}
	// The new manifest gives the executable the level that the old one gave.
	t.Run("same level in the executable", func(t *testing.T) {
		for name, element := range map[string]string{
			"one":       admin,
			"two":       `<requestedExecutionLevel level="highestAvailable" uiAccess="true"/>` + admin,
			"attribute": `<requestedExecutionLevel level="asInvoker" level="requireAdministrator" uiAccess="true"/>`,
			"case":      `<requestedExecutionLevel level=" RequireAdministrator " uiAccess="TRUE"/>`,
			"unknown":   `<requestedExecutionLevel level="other"/>`,
		} {
			dir, path, generated := setup(t)
			old := []byte(strings.Replace(generated, standard, element, 1))
			require.NoError(t, os.WriteFile(path, old, 0o644))
			want, err := winres.AppManifestFromXML(old)
			require.NoError(t, err, name)
			require.NoError(t, update(dir))
			content, err := os.ReadFile(path)
			require.NoError(t, err)
			got, err := winres.AppManifestFromXML(content)
			require.NoError(t, err, name)
			assert.Equal(t, want.ExecutionLevel, got.ExecutionLevel, name)
			assert.Equal(t, want.UIAccess, got.UIAccess, name)
		}
	})
	// A quote in the identifier does not damage the new manifest.
	t.Run("quote in the identifier", func(t *testing.T) {
		dir := t.TempDir()
		for range 2 {
			require.NoError(t, UpdateBuildAssets(&UpdateBuildAssetsOptions{Dir: dir, Name: "Level", ProductIdentifier: `com."a".b`, ProductVersion: "1.2.3", Silent: true}))
		}
		content, err := os.ReadFile(filepath.Join(dir, "windows", "wails.exe.manifest"))
		require.NoError(t, err)
		manifest, err := winres.AppManifestFromXML(content)
		require.NoError(t, err)
		assert.Equal(t, `com."a".b`, manifest.Identity.Name)
	})

	// Windows and winres ignore an element of that name in another place.
	t.Run("another place", func(t *testing.T) {
		dir, path, generated := setup(t)
		other := strings.Replace(generated, "<dependency>", admin+"\n    <dependency>", 1)
		require.NotEqual(t, generated, other)
		require.NoError(t, os.WriteFile(path, []byte(other), 0o644))
		require.NoError(t, update(dir))
		got, err := os.ReadFile(path)
		require.NoError(t, err)
		assert.Equal(t, generated, string(got))
	})
	t.Run("a plist that cannot be merged", func(t *testing.T) {
		dir, path, generated := setup(t)
		want := strings.Replace(generated, standard, admin, 1)
		require.NoError(t, os.WriteFile(path, []byte(want), 0o644))
		plist := filepath.Join(dir, "darwin", "Info.plist")
		require.NoError(t, os.WriteFile(plist, []byte("<plist><dict>"), 0o644))
		assert.Error(t, update(dir))
		got, err := os.ReadFile(path)
		require.NoError(t, err)
		assert.Equal(t, want, string(got))
	})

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
	for name, content := range map[string]string{
		"empty manifest":            "",
		"damaged manifest":          "<assembly><security>",
		"damaged after the element": "<assembly><trustInfo><security><requestedPrivileges>" + admin + "</requestedPrivileges></security></trustInfo>",
		"another encoding":          `<?xml version="1.0" encoding="ISO-8859-1"?><assembly></assembly>`,
	} {
		t.Run(name, func(t *testing.T) {
			dir, path, _ := setup(t)
			require.NoError(t, os.WriteFile(path, []byte(content), 0o644))
			stops(t, dir, path)
		})
	}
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
