package commands

import (
	"context"
	"errors"
	"fmt"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/require"
)

func TestResolveMCPRootDefaultsToWorkingDirectory(t *testing.T) {
	root, err := resolveMCPRoot("")
	require.NoError(t, err)
	want, err := os.Getwd()
	require.NoError(t, err)
	want, err = filepath.EvalSymlinks(want)
	require.NoError(t, err)
	require.Equal(t, want, root)
}

func TestMCPProjectPathRejectsEscapes(t *testing.T) {
	needSymlinks(t)
	root, err := filepath.EvalSymlinks(t.TempDir())
	require.NoError(t, err)
	server := &mcpServer{root: root, token: "test"}

	inside := filepath.Join(root, "inside")
	require.NoError(t, os.Mkdir(inside, 0o755))
	got, err := server.projectPath("inside")
	require.NoError(t, err)
	require.Equal(t, inside, got)

	_, err = server.projectPath("../outside")
	require.Error(t, err)

	link := filepath.Join(root, "link")
	require.NoError(t, os.Symlink(t.TempDir(), link))
	_, err = server.projectPath("link")
	require.Error(t, err)
}

func TestMCPProjectPathRejectsSymlinkedParentOfMissingChild(t *testing.T) {
	needSymlinks(t)
	root, err := filepath.EvalSymlinks(t.TempDir())
	require.NoError(t, err)
	server := &mcpServer{root: root, token: "test"}
	require.NoError(t, os.Symlink(t.TempDir(), filepath.Join(root, "link")))

	_, err = server.projectPath("link/new-project")
	require.Error(t, err)
}

func TestMCPAuthorizeRequiresExactToken(t *testing.T) {
	server := &mcpServer{token: "correct-token"}
	require.NoError(t, server.authorize("correct-token"))
	require.Error(t, server.authorize("correct-token-extra"))
	require.Error(t, server.authorize(""))
}

func TestNewMCPTokenHasSufficientEntropyAndIsURLSafe(t *testing.T) {
	one, err := newMCPToken()
	require.NoError(t, err)
	two, err := newMCPToken()
	require.NoError(t, err)
	require.Len(t, one, 43)
	require.NotEqual(t, one, two)
	require.NotContains(t, one, "+")
	require.NotContains(t, one, "/")
	require.NotContains(t, one, "=")
}

func TestValidateMCPArgsBoundsInput(t *testing.T) {
	root, err := filepath.EvalSymlinks(t.TempDir())
	require.NoError(t, err)
	server := &mcpServer{root: root, token: "test"}
	require.NoError(t, server.validateMCPArgs(root, []string{"--tags", "mcp"}))
	require.NoError(t, server.validateMCPArgs(root, []string{"--output", "group"}))
	require.NoError(t, server.validateMCPArgs(root, []string{"--config", "build/config.yml"}))
	require.Error(t, server.validateMCPArgs(root, make([]string, maxMCPArgs+1)))
	require.Error(t, server.validateMCPArgs(root, []string{"bad\x00arg"}))
	require.Error(t, server.validateMCPArgs(root, []string{strings.Repeat("a", 4097)}))
	require.Error(t, server.validateMCPArgs(root, []string{"--taskfile", "../outside/Taskfile.yml"}))
	require.Error(t, server.validateMCPArgs(root, []string{"--obfuscated-output=../outside"}))
	require.Error(t, server.validateMCPArgs(root, []string{"--config="}))
	require.Error(t, server.validateMCPArgs(root, []string{"--config", ""}))
}

func TestMCPJobStopReportsStopping(t *testing.T) {
	job, err := newMCPJob(t.TempDir(), func() {})
	require.NoError(t, err)

	job.requestStop()
	require.Equal(t, "stopping", job.snapshot().State)
}

func TestDecodeMCPJSON(t *testing.T) {
	require.Equal(t, map[string]any{"ok": true}, decodeMCPJSON(`{"ok":true}`))
	require.Equal(t, "not json", decodeMCPJSON("not json"))
}

func TestMCPRequestIsLoopback(t *testing.T) {
	tests := []struct {
		name   string
		host   string
		origin string
		want   bool
	}{
		{name: "ipv4", host: "127.0.0.1:1234", origin: "http://127.0.0.1:1234", want: true},
		{name: "ipv6", host: "[::1]:1234", origin: "http://localhost:1234", want: true},
		{name: "missing origin", host: "localhost:1234", want: true},
		{name: "non-loopback host", host: "192.0.2.1:1234", origin: "http://192.0.2.1:1234", want: false},
		{name: "non-loopback origin", host: "127.0.0.1:1234", origin: "http://example.com:1234", want: false},
		{name: "https origin", host: "127.0.0.1:1234", origin: "https://127.0.0.1:1234", want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := httptest.NewRequest("GET", "http://127.0.0.1:1234/mcp", nil)
			r.Host = tt.host
			if tt.origin != "" {
				r.Header.Set("Origin", tt.origin)
			}
			require.Equal(t, tt.want, mcpRequestIsLoopback(r))
		})
	}
}

func TestMCPRejectsConflictingTransportsBeforeRootResolution(t *testing.T) {
	err := MCP(&MCPOptions{HTTP: true, Stdio: true, Root: filepath.Join(t.TempDir(), "missing")})
	require.EqualError(t, err, "choose at most one of --http and --stdio")
}

func TestMCPJobsReapFinishedJobs(t *testing.T) {
	jobs := newMCPJobs()
	all := make([]*mcpJob, 0, maxMCPJobs)
	for range maxMCPJobs {
		job, err := newMCPJob(t.TempDir(), func() {})
		require.NoError(t, err)
		require.True(t, jobs.add(job))
		all = append(all, job)
	}

	blocked, err := newMCPJob(t.TempDir(), func() {})
	require.NoError(t, err)
	require.False(t, jobs.add(blocked))

	all[0].finish(nil)
	require.True(t, jobs.add(blocked))
	_, ok := jobs.get(all[0].id)
	require.False(t, ok)
}

func TestMCPInitRequiresExplicitExternalApproval(t *testing.T) {
	server := &mcpServer{root: t.TempDir(), token: "secret"}
	_, _, err := server.init(t.Context(), nil, mcpInitInput{
		mcpAuthInput: mcpAuthInput{Token: "secret"},
		Name:         "demo",
		Template:     "https://example.invalid/template",
	})
	require.ErrorContains(t, err, "allowExternal")
}

func checksFine(context.Context, string) (string, error) { return "[]", nil }

func TestMCPViewWriteReportsWhatItDoesNotRefuse(t *testing.T) {
	root, err := filepath.EvalSymlinks(t.TempDir())
	require.NoError(t, err)
	problems := `[{"file":"views/a.view.json","node":"x","property":"type","message":"unknown type"}]`
	server := &mcpServer{root: root, token: "secret", editCheck: func(context.Context, string) (string, error) {
		return problems, errors.New("exit status 1")
	}}
	input := mcpViewWriteInput{mcpAuthInput: mcpAuthInput{Token: "secret"}, File: "views/a.view.json", Content: `{"type":"nonsense"}`}
	_, result, err := server.viewWrite(t.Context(), nil, input)
	require.NoError(t, err, "agents iterate through files that do not validate yet")
	require.Equal(t, false, result["ok"])
	require.Len(t, result["problems"], 1)
	data, err := os.ReadFile(filepath.Join(root, "views", "a.view.json"))
	require.NoError(t, err)
	require.Equal(t, input.Content, string(data), "the file is written all the same")

	server.editCheck = checksFine
	_, result, err = server.viewWrite(t.Context(), nil, input)
	require.NoError(t, err)
	require.Equal(t, true, result["ok"])

	server.editCheck = func(context.Context, string) (string, error) { return "no go.mod", errors.New("exit status 1") }
	_, result, err = server.viewWrite(t.Context(), nil, input)
	require.NoError(t, err)
	require.Equal(t, false, result["ok"])
	require.Contains(t, result["check_error"], "no go.mod", "a check that could not run is not a clean one")
}

func TestMCPViewToolsSayWhyAGoProjectHasNoViews(t *testing.T) {
	root, err := filepath.EvalSymlinks(t.TempDir())
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(filepath.Join(root, "main.go"), []byte("package main\n"), 0o644))
	server := &mcpServer{root: root, token: "secret"}
	ctx, auth := t.Context(), mcpAuthInput{Token: "secret"}
	for name, call := range map[string]func() error{
		"read": func() error {
			_, _, err := server.viewRead(ctx, nil, mcpViewFileInput{File: "views/a.view.json"})
			return err
		},
		"write": func() error {
			_, _, err := server.viewWrite(ctx, nil, mcpViewWriteInput{mcpAuthInput: auth, File: "views/a.view.json", Content: "{}"})
			return err
		},
		"files": func() error {
			_, _, err := server.viewFiles(ctx, nil, mcpReadPathInput{})
			return err
		},
		"check": func() error {
			_, _, err := server.viewCheck(ctx, nil, mcpReadPathInput{})
			return err
		},
		"shot": func() error {
			_, _, err := server.viewShot(ctx, nil, mcpViewShotInput{})
			return err
		},
		"add property": func() error {
			_, _, err := server.viewAddProperty(ctx, nil, mcpViewAddPropertyInput{mcpAuthInput: auth, Name: "a.B", Type: "string"})
			return err
		},
		"add action": func() error {
			_, _, err := server.viewAddAction(ctx, nil, mcpViewAddActionInput{mcpAuthInput: auth, Name: "a.B"})
			return err
		},
		"method read": func() error {
			_, _, err := server.viewMethodRead(ctx, nil, mcpViewMethodInput{Name: "a.B"})
			return err
		},
		"method write": func() error {
			_, _, err := server.viewMethodWrite(ctx, nil, mcpViewMethodWriteInput{mcpAuthInput: auth, Name: "a.B"})
			return err
		},
		"remove": func() error {
			_, _, err := server.viewRemoveProperty(ctx, nil, mcpViewRemoveInput{mcpAuthInput: auth, Name: "a.B"})
			return err
		},
	} {
		err := call()
		require.ErrorContains(t, err, "written in Go", name)
		require.ErrorContains(t, err, "WAILS_FLUIDUI_MCP", name)
		require.ErrorContains(t, err, "wails3 shot", name)
	}
	require.NoDirExists(t, filepath.Join(root, "views"), "a refused tool must leave the project alone")
}

func TestMCPViewWriteOnlyTouchesViewFiles(t *testing.T) {
	root, err := filepath.EvalSymlinks(t.TempDir())
	require.NoError(t, err)
	server := &mcpServer{root: root, token: "secret", editCheck: checksFine}
	write := func(token, file, content string) error {
		_, _, err := server.viewWrite(t.Context(), nil, mcpViewWriteInput{mcpAuthInput: mcpAuthInput{Token: token}, File: file, Content: content})
		return err
	}
	require.ErrorContains(t, write("wrong", "views/a.view.json", "{}"), "token")
	for _, file := range []string{"main.go", "views/a.go", "views/../main.view.json", "views/views.manifest.json", "views/components/x/y.component.json", "../a.view.json"} {
		require.ErrorContains(t, write("secret", file, "{}"), "not a view", file)
	}
	require.ErrorContains(t, write("secret", "views/a.view.json", "{"), "not valid JSON")
	require.NoError(t, write("secret", "views/components/stat-tile.component.json", `{"version":1}`))
	data, err := os.ReadFile(filepath.Join(root, "views", "components", "stat-tile.component.json"))
	require.NoError(t, err)
	require.JSONEq(t, `{"version":1}`, string(data))
	entries, err := os.ReadDir(filepath.Join(root, "views", "components"))
	require.NoError(t, err)
	require.Len(t, entries, 1, "no temporary file should remain")

	_, listed, err := server.viewFiles(t.Context(), nil, mcpReadPathInput{})
	require.NoError(t, err)
	require.Equal(t, []string{"views/components/stat-tile.component.json"}, listed["files"])
	_, read, err := server.viewRead(t.Context(), nil, mcpViewFileInput{File: "views/components/stat-tile.component.json"})
	require.NoError(t, err)
	require.JSONEq(t, `{"version":1}`, read["content"].(string))
}

// wails3 init makes the project in a folder named after it, inside the directory given,
// and the tool has to say where that is, or the agent looks in the wrong place.
func TestMCPInitReturnsTheProjectItMade(t *testing.T) {
	root, err := filepath.EvalSymlinks(t.TempDir())
	require.NoError(t, err)
	var ran []string
	server := &mcpServer{root: root, token: "secret", run: func(_ context.Context, _ string, args ...string) (string, error) {
		ran = args
		dir, name := "", ""
		for i := 0; i+1 < len(args); i++ {
			switch args[i] {
			case "-d":
				dir = args[i+1]
			case "-n":
				name = args[i+1]
			}
		}
		project := filepath.Join(dir, name)
		require.NoError(t, os.MkdirAll(project, 0o755))
		require.NoError(t, os.WriteFile(filepath.Join(project, "go.mod"), []byte("module pulse\n"), 0o644))
		require.NoError(t, os.WriteFile(filepath.Join(project, "wails.yaml"), []byte("name: pulse\n"), 0o644))
		return "", nil
	}}
	for _, directory := range []string{"", "apps"} {
		_, out, err := server.init(t.Context(), nil, mcpInitInput{mcpAuthInput: mcpAuthInput{Token: "secret"}, Name: "pulse", Directory: directory, Template: "fluid-starter"})
		require.NoError(t, err)
		require.Equal(t, filepath.Join(root, directory, "pulse"), out.Path)
		require.True(t, out.GoModule, "it should describe the project, not the folder around it")
		require.Contains(t, ran, "fluid-starter")
	}
}

func TestMCPTemplatesListsTheNativeOnes(t *testing.T) {
	_, out, err := (&mcpServer{}).templates(t.Context(), nil, mcpReadInput{})
	require.NoError(t, err)
	native := map[string]bool{}
	for _, template := range out["templates"].([]templateListing) {
		native[template.Name] = template.Native
	}
	for _, name := range []string{"fluid-starter", "fluid-sidebar", "views-blank"} {
		require.True(t, native[name], name)
	}
	require.False(t, native["vanilla"])
}

func TestMCPProjectShotReturnsThePictureOrTheBuildError(t *testing.T) {
	root, err := filepath.EvalSymlinks(t.TempDir())
	require.NoError(t, err)
	picture := []byte("\x89PNG\r\n\x1a\nfake")
	server := &mcpServer{root: root, token: "secret", run: func(_ context.Context, _ string, args ...string) (string, error) {
		require.Equal(t, "shot", args[0])
		require.Contains(t, args, "--dark")
		require.Contains(t, args, "900")
		out := args[slices.Index(args, "--out")+1]
		return "", os.WriteFile(out, picture, 0o644)
	}}
	result, _, err := server.projectShot(t.Context(), nil, mcpProjectShotInput{Dark: true, Height: 900})
	require.NoError(t, err)
	require.Equal(t, picture, result.Content[0].(*mcp.ImageContent).Data)

	build := "building...\n./main.go:45:31: undefined: Undefined\n./main.go:50:2: missing return"
	server.run = func(context.Context, string, ...string) (string, error) { return build, errors.New("exit status 1") }
	_, _, err = server.projectShot(t.Context(), nil, mcpProjectShotInput{})
	require.ErrorContains(t, err, "main.go:45:31")
	require.ErrorContains(t, err, "main.go:50:2", "every compiler message reaches the agent, not only the last line")
}

// The guide names every tool wails3 mcp has, so an agent's user can find each one.
func TestMCPToolsAreAllInTheGuide(t *testing.T) {
	guide, err := os.ReadFile(filepath.Join("..", "..", "..", "docs", "mpress", "content", "experimental", "constructor", "agents.md"))
	if errors.Is(err, os.ErrNotExist) {
		t.Skip("no docs beside this checkout")
	}
	require.NoError(t, err)
	serverSide, clientSide := mcp.NewInMemoryTransports()
	server := (&mcpServer{root: t.TempDir(), token: "secret"}).protocolServer()
	serving, err := server.Connect(t.Context(), serverSide, nil)
	require.NoError(t, err)
	defer serving.Close()
	client, err := mcp.NewClient(&mcp.Implementation{Name: "test"}, nil).Connect(t.Context(), clientSide, nil)
	require.NoError(t, err)
	defer client.Close()
	tools, err := client.ListTools(t.Context(), nil)
	require.NoError(t, err)
	require.NotEmpty(t, tools.Tools)
	groups := map[string]int{}
	for _, tool := range tools.Tools {
		require.Contains(t, string(guide), "`"+tool.Name+"`", "constructor/agents.md does not name %s", tool.Name)
		switch {
		case strings.HasPrefix(tool.Name, "wails_view_"):
			groups["are for views"]++
		case strings.HasPrefix(tool.Name, "wails_data_"):
			groups["are for data objects"]++
		default:
			groups["make and run projects"]++
		}
	}
	require.Contains(t, string(guide), fmt.Sprintf("It has %d tools.", len(tools.Tools)))
	// The guide counts each group in words, as "Fifteen are for views", so a tool added
	// to one group changes its number there as well as the total.
	text := strings.Join(strings.Fields(string(guide)), " ")
	for group, count := range groups {
		require.Contains(t, text, countInWords(count)+" "+group, "constructor/agents.md does not say %d %s", count, group)
	}
}

// countInWords writes a tool count as the guide does, with a capital: Fifteen, Twenty-one.
func countInWords(n int) string {
	ones := []string{"", "one", "two", "three", "four", "five", "six", "seven", "eight", "nine", "ten",
		"eleven", "twelve", "thirteen", "fourteen", "fifteen", "sixteen", "seventeen", "eighteen", "nineteen"}
	tens := []string{"", "", "twenty", "thirty", "forty", "fifty", "sixty", "seventy", "eighty", "ninety"}
	word := ones[n%20]
	if n >= 20 { // the guide's groups stay under a hundred
		word = tens[n/10]
		if n%10 != 0 {
			word += "-" + ones[n%10]
		}
	}
	return strings.ToUpper(word[:1]) + word[1:]
}
