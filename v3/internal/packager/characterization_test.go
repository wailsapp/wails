package packager

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPackagingErrorsLeaveOutputUntouched(t *testing.T) {
	dir := t.TempDir()
	write := func(name, data string) string {
		path := filepath.Join(dir, name)
		require.NoError(t, os.WriteFile(path, []byte(data), 0o644))
		return path
	}
	valid := write("nfpm.yaml", "name: demo\narch: amd64\nversion: 1.0.0\nmaintainer: a <a@example.invalid>\ndescription: demo\n")
	broken := write("broken.yaml", "name: demo\narch: amd64\nversion: 1.0.0\ncontents:\n  - src: ./definitely-absent\n    dst: /x\n")
	malformed := write("malformed.yaml", ":\tnope")
	output := write("out.deb", "previous")

	for _, tc := range []struct {
		kind          PackageType
		config, error string
	}{
		{DEB, filepath.Join(dir, "absent.yaml"), "error parsing config file: "},
		{DEB, malformed, "error parsing config file: "},
		{"bogus", valid, "error getting packager: "},
		{DEB, broken, "error "},
	} {
		assert.ErrorContains(t, CreatePackageFromConfig(tc.kind, tc.config, output), tc.error)
		var buffer bytes.Buffer
		assert.ErrorContains(t, CreatePackageFromConfigWriter(tc.kind, tc.config, &buffer), tc.error)
	}
	data, err := os.ReadFile(output)
	require.NoError(t, err)
	assert.Equal(t, "previous", string(data))

	assert.ErrorContains(t, CreatePackageFromConfig(DEB, valid, filepath.Join(dir, "absent", "x.deb")), "error creating package staging directory: ")
	assert.ErrorContains(t, CreatePackageFromConfig(DEB, valid, dir), "error replacing output package: ")
	entries, err := os.ReadDir(dir)
	require.NoError(t, err)
	for _, entry := range entries {
		assert.NotContains(t, entry.Name(), ".wails-package-")
	}

	for _, kind := range []PackageType{DEB, RPM, APK, IPK, ARCH} {
		var buffer bytes.Buffer
		require.NoError(t, CreatePackageFromConfigWriter(kind, valid, &buffer), kind)
		assert.NotZero(t, buffer.Len(), kind)
	}
}
