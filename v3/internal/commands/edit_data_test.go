package commands

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/wailsapp/wails/v3/internal/features"
	"github.com/wailsapp/wails/v3/internal/viewgen"
)

// dataMCPProject is a project with a view, and a server confined to it. go.mod has no
// toolkit to tidy against, so tidying is left out. FluidUI is on, whatever the
// environment says, so that a refusal a test expects is not the feature being off.
func dataMCPProject(t *testing.T) (*mcpServer, string) {
	t.Helper()
	t.Setenv(features.FluidUIEnv, "1")
	root, err := filepath.EvalSymlinks(t.TempDir())
	require.NoError(t, err)
	views := filepath.Join(root, "views")
	require.NoError(t, os.MkdirAll(views, 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(root, "go.mod"), []byte("module example.com/app\n"), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(views, "home.view.json"), []byte(`{"version": 1, "windows": [{"id": "main", "width": 400, "height": 300, "root": {"id": "root", "type": "page"}}]}`), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(views, "home.go"), []byte("package views\n\ntype Home struct{}\n"), 0o644))
	before := tidyProject
	tidyProject = func(string) error { return nil }
	t.Cleanup(func() { tidyProject = before })
	return &mcpServer{root: root, token: "test"}, root
}

func TestAnAgentCanMakeAndChangeAnObjectWithNoCompile(t *testing.T) {
	server, root := dataMCPProject(t)
	ctx := context.Background()
	auth := mcpAuthInput{Token: "test"}

	_, made, err := server.dataNew(ctx, nil, mcpDataNewInput{mcpAuthInput: auth, Object: "note", Fields: "title!,body:text,done:bool"})
	require.NoError(t, err)
	require.Equal(t, "note", made["object"])
	require.Equal(t, true, made["rebuild"], "the first object brings the database in")
	require.Contains(t, made["why"], "first object")
	require.FileExists(t, filepath.Join(root, "views", "note_gen.go"))

	_, added, err := server.dataAddField(ctx, nil, mcpDataAddFieldInput{mcpAuthInput: auth, Object: "note", Field: "made:time"})
	require.NoError(t, err)
	require.Equal(t, false, added["rebuild"])
	require.Contains(t, added["why"], "straight away")
	source, err := os.ReadFile(filepath.Join(root, "views", "note_gen.go"))
	require.NoError(t, err)
	require.Contains(t, string(source), "Made  time.Time `data:\"made\"`")

	_, renamed, err := server.dataRenameField(ctx, nil, mcpDataRenameFieldInput{mcpAuthInput: auth, Object: "note", Field: "title", Name: "heading"})
	require.NoError(t, err)
	require.Empty(t, renamed["problems"])

	_, read, err := server.dataRead(ctx, nil, mcpDataObjectInput{Object: "note"})
	require.NoError(t, err)
	var object struct {
		Fields []struct{ ID, Name string }
	}
	require.NoError(t, json.Unmarshal([]byte(read["content"].(string)), &object))
	require.Equal(t, "title", object.Fields[1].ID)
	require.Equal(t, "Heading", object.Fields[1].Name)

	_, listed, err := server.dataList(ctx, nil, mcpReadPathInput{})
	require.NoError(t, err)
	require.Len(t, listed["objects"], 1)

	_, scaffold, err := server.dataScaffold(ctx, nil, mcpDataScaffoldInput{mcpAuthInput: auth, Object: "note"})
	require.NoError(t, err)
	require.Contains(t, scaffold["files"], "notes.view.json")

	_, hook, err := server.dataAddHook(ctx, nil, mcpDataHookInput{mcpAuthInput: auth, Object: "note", Hook: "BeforeSave"})
	require.NoError(t, err)
	require.Equal(t, true, hook["rebuild"], "a hook is Go")

	_, _, err = server.dataRemoveField(ctx, nil, mcpDataRemoveFieldInput{mcpAuthInput: auth, Object: "note", Field: "heading"})
	require.Error(t, err)
	require.Contains(t, err.Error(), "Heading is still used by notes.view.json (field-title, bindings.value), notes.view.json (row-title, text)")
	// The scaffold's form picks the day a note was made, so taking the field away
	// needs the person's say-so.
	_, _, err = server.dataRemoveField(ctx, nil, mcpDataRemoveFieldInput{mcpAuthInput: auth, Object: "note", Field: "made"})
	require.ErrorContains(t, err, "Made is still used by notes.view.json (field-made, bindings.value)")
	_, removed, err := server.dataRemoveField(ctx, nil, mcpDataRemoveFieldInput{mcpAuthInput: auth, Object: "note", Field: "made", Force: true})
	require.NoError(t, err)
	require.Equal(t, true, removed["rebuild"], "the object has a hook now, which a type from the file cannot run")
	require.Contains(t, removed["why"], "BeforeSave")
}

func TestDataToolsNeedTheToken(t *testing.T) {
	server, _ := dataMCPProject(t)
	ctx := context.Background()
	_, _, err := server.dataNew(ctx, nil, mcpDataNewInput{Object: "note"})
	require.Error(t, err)
	_, _, err = server.dataAddField(ctx, nil, mcpDataAddFieldInput{Object: "note", Field: "x"})
	require.Error(t, err)
	_, _, err = server.dataRemoveField(ctx, nil, mcpDataRemoveFieldInput{Object: "note", Field: "x"})
	require.Error(t, err)
}

// A rename that leaves Go behind is made, and the result and the exit status both say so.
func TestAToolHearsAboutGoThatStillUsesAnOldName(t *testing.T) {
	server, root := dataMCPProject(t)
	ctx := context.Background()
	auth := mcpAuthInput{Token: "test"}
	_, _, err := server.dataNew(ctx, nil, mcpDataNewInput{mcpAuthInput: auth, Object: "note", Fields: "title"})
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(filepath.Join(root, "main.go"), []byte(`package main

import (
	"example.com/app/views"
	"github.com/wailsapp/wails/v3/pkg/data"
)

func read(db *data.DB) {
	notes, _ := data.Open[views.Note](db)
	_, _ = notes.List(data.OrderBy("Title"))
}
`), 0o644))
	_, renamed, err := server.dataRenameField(ctx, nil, mcpDataRenameFieldInput{mcpAuthInput: auth, Object: "note", Field: "title", Name: "heading"})
	require.NoError(t, err)
	problems := renamed["problems"].([]string)
	require.Len(t, problems, 1)
	require.Contains(t, problems[0], "calls it Heading now")

	_, err = viewgen.Sync(filepath.Join(root, "views"))
	require.Error(t, err)
	require.True(t, strings.Contains(err.Error(), "main.go:10"), err.Error())
}

// The first object brings the database in, however it arrived, and only once.
func TestADataFileBringsTheDatabaseIntoGoMod(t *testing.T) {
	_, root := dataMCPProject(t)
	tidied := 0
	tidyProject = func(string) error {
		tidied++
		return nil
	}
	require.NoError(t, bringInDatabase(root))
	require.Zero(t, tidied, "a project with no data has no business with SQLite")
	require.NoError(t, os.MkdirAll(filepath.Join(root, "views", "data"), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(root, "views", "data", "note.data.json"), []byte("{}"), 0o644))
	require.NoError(t, bringInDatabase(root))
	require.Equal(t, 1, tidied)
	require.NoError(t, os.WriteFile(filepath.Join(root, "go.mod"), []byte("module example.com/app\n\nrequire modernc.org/sqlite v1.44.3 // indirect\n"), 0o644))
	require.NoError(t, bringInDatabase(root))
	require.Equal(t, 1, tidied)
}

func TestFieldSpecsReadAsTyped(t *testing.T) {
	specs, err := parseFieldSpecs("title!, body:text ,done:bool,")
	require.NoError(t, err)
	require.Len(t, specs, 3)
	require.True(t, specs[0].Required)
	require.Equal(t, "text", specs[1].Type)
	_, err = parseFieldSpecs("title:nope")
	require.Error(t, err)
}
