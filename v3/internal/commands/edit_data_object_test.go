package commands

import (
	"context"
	"os"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/wailsapp/wails/v3/internal/viewgen"
)

// A locale the application could not write numbers in is refused by the CLI and the
// tool alike, saying which it can, and nothing is written; so is a call that changes
// nothing.
func TestAnObjectsLocaleIsOneTheApplicationKnows(t *testing.T) {
	server, root := dataMCPProject(t)
	_, err := newObject(root, "product", []viewgen.FieldSpec{{Name: "Price", Type: "money"}})
	require.NoError(t, err)
	before := viewFiles(t, root)
	auth := mcpAuthInput{Token: "test"}
	_, _, err = server.dataSetObject(context.Background(), nil, mcpDataSetObjectInput{mcpAuthInput: auth, Object: "product", Locale: strPtr("xx-YY")})
	require.ErrorContains(t, err, "de-DE")
	_, _, err = server.dataSetObject(context.Background(), nil, mcpDataSetObjectInput{mcpAuthInput: auth, Object: "product"})
	require.ErrorContains(t, err, "say what changes")
	_, _, err = server.dataSetObject(context.Background(), nil, mcpDataSetObjectInput{Object: "product", Locale: strPtr("de-DE")})
	require.Error(t, err, "a change needs the token")

	working, err := os.Getwd()
	require.NoError(t, err)
	t.Cleanup(func() { _ = os.Chdir(working) })
	require.NoError(t, os.Chdir(root))
	for _, options := range []EditDataSetObjectOptions{{Locale: "klingon"}, {Locale: "de-DE", NoLocale: true}, {}} {
		require.Error(t, EditDataSetObject(&options, "product"), "%+v", options)
	}
	_, err = setObject(".", "product", strPtr("klingon"))
	require.ErrorContains(t, err, "not a locale")
	_, err = (&EditDataSetObjectOptions{Locale: "de-DE", NoLocale: true}).locale()
	require.ErrorContains(t, err, "not both")
	_, err = (&EditDataSetObjectOptions{}).locale()
	require.ErrorContains(t, err, "--locale")
	require.Equal(t, before, viewFiles(t, root))
}
