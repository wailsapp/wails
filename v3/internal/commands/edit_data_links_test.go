package commands

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/require"
	"github.com/wailsapp/wails/v3/internal/dataobject"
	"github.com/wailsapp/wails/v3/internal/viewgen"
)

// An agent links students and courses through wails3 mcp: the link object it makes
// has a reference to each, and the CLI makes the same file. A link to an object that
// is not there is refused with the objects there are, and nothing is written.
func TestAnAgentLinksTwoObjects(t *testing.T) {
	_, root := dataMCPProject(t)
	for _, name := range []string{"student", "course"} {
		_, err := newObject(root, name, []viewgen.FieldSpec{{Name: "Name", Type: "string"}})
		require.NoError(t, err)
	}
	serverSide, clientSide := mcp.NewInMemoryTransports()
	serving, err := (&mcpServer{root: root, token: "secret"}).protocolServer().Connect(t.Context(), serverSide, nil)
	require.NoError(t, err)
	defer serving.Close()
	client, err := mcp.NewClient(&mcp.Implementation{Name: "test"}, nil).Connect(t.Context(), clientSide, nil)
	require.NoError(t, err)
	defer client.Close()
	call := func(args map[string]any) *mcp.CallToolResult {
		result, err := client.CallTool(t.Context(), &mcp.CallToolParams{Name: "wails_data_add_link", Arguments: args})
		require.NoError(t, err)
		return result
	}
	require.True(t, call(map[string]any{"token": "wrong", "from": "student", "to": "course"}).IsError, "a wrong token is refused")
	before := viewFiles(t, root)
	missing := call(map[string]any{"token": "secret", "from": "student", "to": "class", "name": "enrolment"})
	require.True(t, missing.IsError)
	require.Contains(t, mcpText(missing), "there is no data/class.data.json to link: the objects are course, student")
	require.Equal(t, before, viewFiles(t, root), "nothing is written for a refused link")

	made := call(map[string]any{"token": "secret", "from": "student", "to": "course", "name": "enrolment"})
	require.False(t, made.IsError, "%v", mcpText(made))
	views := filepath.Join(root, viewsDirectory)
	objects := []*dataobject.Object{}
	for _, name := range []string{"student", "course", "enrolment"} {
		object, err := viewgen.LoadObject(views, name)
		require.NoError(t, err)
		objects = append(objects, object)
	}
	link, found := dataobject.LinkNamed(objects, "student", "enrolment")
	require.True(t, found, "%+v", dataobject.Links(objects, "student"))
	require.Equal(t, "course", link.Picked)

	byAgent, err := os.ReadFile(filepath.Join(views, dataobject.Folder, "enrolment"+dataobject.Extension))
	require.NoError(t, err)
	t.Chdir(root)
	require.NoError(t, os.Remove(filepath.Join(views, dataobject.Folder, "enrolment"+dataobject.Extension)))
	require.NoError(t, EditDataLink(&EditDataLinkOptions{Name: "enrolment"}, "student", "course"))
	byCLI, err := os.ReadFile(filepath.Join(views, dataobject.Folder, "enrolment"+dataobject.Extension))
	require.NoError(t, err)
	require.Equal(t, string(byAgent), string(byCLI), "the CLI and the agent make the same link")
}
