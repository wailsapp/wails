package s

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// sandbox runs the test inside a temporary directory with captured logging.
func sandbox(t *testing.T) (string, *bytes.Buffer) {
	t.Helper()
	dir, err := filepath.EvalSymlinks(t.TempDir())
	require.NoError(t, err)
	t.Chdir(dir)
	var log bytes.Buffer
	output, indentSize, indented, defers := Output, IndentSize, currentIndent, deferred
	Output, IndentSize, currentIndent, deferred = &log, 2, 0, nil
	t.Cleanup(func() { Output, IndentSize, currentIndent, deferred = output, indentSize, indented, defers })
	return dir, &log
}

func TestFileOperationsAndLog(t *testing.T) {
	_, log := sandbox(t)

	MKDIR("d/e")
	MKDIR("m", 0o700)
	ENDIR("n/o")
	ENDIR("n/p", 0o700)
	SAVESTRING("d/a", "hello world")
	SAVEBYTES("d/e/b", []byte("b"))
	assert.Equal(t, "hello world", LOADSTRING("d/a"))
	REPLACEALL("d/a", Sub{"world": "there"})
	assert.Equal(t, "hello there", string(LOADBYTES("d/a")))
	assert.Equal(t, "161bc25962da8fed6d2f59922fb642aa", MD5FILE("d/a"))
	TOUCH("t")
	assert.True(t, EXISTS("t"))
	assert.True(t, ISFILE("t"))
	assert.False(t, ISFILE("d"))
	assert.False(t, ISFILE("missing"))
	assert.True(t, ISDIR("d"))
	assert.False(t, ISDIR("t"))
	assert.False(t, ISDIR("missing"))
	assert.False(t, EXISTS("missing"))
	assert.True(t, ISDIREMPTY("m"))
	assert.False(t, ISDIREMPTY("d"))
	RENAME("t", "t2")
	MOVE("t2", "m")
	assert.True(t, ISFILE("m/t2"))
	RM("m/t2")
	TOUCH("x")
	DELETE("x")
	DELETE("x")
	TOUCH("y")
	MUSTDELETE("y")
	assert.True(t, CONTAINS("abc", "b"))
	assert.False(t, CONTAINS("a list that is longer than thirty characters", "zzz"))
	CHMOD("d/a", 0o600)
	RMDIR("n")
	assert.False(t, EXISTS("n"))
	ECHO("echo goes to stderr")

	got := log.String()
	if runtime.GOOS == "windows" {
		t.Skip("log snapshot contains unix paths and permissions")
	}
	// The working directory is volatile.
	wd, err := os.Getwd()
	require.NoError(t, err)
	got = strings.ReplaceAll(got, wd, "$WD")
	const path = "log.txt"
	golden := filepath.Join(testdataDir(t), path)
	if os.Getenv("UPDATE_GOLDEN") == "1" {
		require.NoError(t, os.WriteFile(golden, []byte(got), 0o644))
		return
	}
	want, err := os.ReadFile(golden)
	require.NoError(t, err)
	assert.Equal(t, strings.ReplaceAll(string(want), "\r\n", "\n"), got)
}

// testdataDir is resolved from the source location because tests change directory.
func testdataDir(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	require.True(t, ok)
	return filepath.Join(filepath.Dir(file), "testdata")
}

// DELETE and MUSTDELETE always join their argument to the working directory,
// so an absolute path does not name the intended file.
func TestDeleteWithAbsolutePathIsSilentlyIgnored(t *testing.T) {
	dir, _ := sandbox(t)
	TOUCH("keep")
	DELETE(filepath.Join(dir, "keep"))
	assert.True(t, EXISTS("keep"))
}

func TestMoveIntoDirectoryAndSymlink(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symlinks need privileges on windows")
	}
	dir, log := sandbox(t)
	TOUCH("a")
	long := filepath.Join(dir, "a-link-with-a-rather-long-name-indeed")
	SYMLINK("a", long)
	assert.Contains(t, log.String(), "SYMLINK a -> "+long[:30]+"...\n")
	// Lstat semantics: a link is neither a file nor a directory, but exists.
	assert.True(t, EXISTS(long))
	assert.False(t, ISFILE(long))
}

func TestCopyDirAndFind(t *testing.T) {
	_, log := sandbox(t)
	MKDIR("src/sub")
	SAVESTRING("src/f", "1")
	SAVESTRING("src/sub/g", "2")
	if runtime.GOOS != "windows" {
		require.NoError(t, os.Symlink("f", "src/link"))
	}
	for _, copyDir := range []func(string, string){COPYDIR, COPYDIR2} {
		log.Reset()
		copyDir("src", "dst")
		assert.Equal(t, "2", LOADSTRING("dst/sub/g"))
		assert.False(t, EXISTS("dst/link"))
		assert.Equal(t, 0, currentIndent)
		RMDIR("dst")
	}
	// COPYDIR2 accepts an existing destination when there are no subdirectories.
	MKDIR("flat")
	COPYDIR2("src/sub", "flat")
	assert.True(t, ISFILE("flat/g"))

	assert.Equal(t, []string{"src", filepath.Join("src", "sub")}, SUBDIRS("src"))
	found := FINDFILES("src", "f", "g", "nope")
	slices.Sort(found)
	assert.Equal(t, []string{filepath.Join("src", "f"), filepath.Join("src", "sub", "g")}, found)
}

func TestEnvironmentAndDirectory(t *testing.T) {
	dir, _ := sandbox(t)
	t.Setenv("WAILS_S_TEST", "")
	SETENV("WAILS_S_TEST", "v")
	assert.Equal(t, "v", os.Getenv("WAILS_S_TEST"))
	MKDIR("sub")
	CD("sub")
	assert.Equal(t, filepath.Join(dir, "sub"), CWD())
}

func TestExec(t *testing.T) {
	sandbox(t)
	out, err := EXEC("go env GOOS")
	require.NoError(t, err)
	assert.Equal(t, runtime.GOOS, strings.TrimSpace(string(out)))
	out, err = EXEC("go not-a-command")
	assert.Error(t, err)
	assert.NotEmpty(t, out)
}

func TestSplitShell(t *testing.T) {
	for in, want := range map[string][]string{
		"":                  nil,
		"  a  b\tc\n":       {"a", "b", "c"},
		`a "b c" 'd e'`:     {"a", "b c", "d e"},
		`x"y z"w`:           {"xy zw"},
		`"" ''`:             {"", ""},
		`a\ b`:              {"a b"},
		`"a\"b" 'c\d'`:      {`a"b`, `c\d`},
		`trailing\`:         {`trailing\`},
		`C:\dir\file`:       {"C:dirfile"},
		`"C:\dir\file.exe"`: {"C:dirfile.exe"},
	} {
		got, err := splitShell(in)
		assert.NoError(t, err, in)
		assert.Equal(t, want, got, in)
	}
	for _, in := range []string{`"a`, `'a`, `"a\"`} {
		_, err := splitShell(in)
		assert.EqualError(t, err, "unterminated quote in: "+in)
	}
}

func TestDeferredFunctionsAreNotCleared(t *testing.T) {
	sandbox(t)
	var calls []int
	DEFER(func() { calls = append(calls, 1) })
	DEFER(func() { calls = append(calls, 2) })
	CALLDEFER()
	CALLDEFER()
	assert.Equal(t, []int{1, 2, 1, 2}, calls)
}

// Failures terminate the process, so each is observed in a child test binary.
func TestFatalPaths(t *testing.T) {
	cases := map[string]func(){
		"rm-missing":               func() { RM("missing") },
		"copydir-exists":           func() { MKDIR("a"); MKDIR("b"); COPYDIR("a", "b") },
		"copydir-file":             func() { TOUCH("a"); COPYDIR("a", "b") },
		"copydir2-file":            func() { TOUCH("a"); COPYDIR2("a", "b") },
		"copydir2-existing-subdir": func() { MKDIR("a/s"); MKDIR("b/s"); COPYDIR2("a", "b") },
		"copy-self":                func() { TOUCH("a"); COPY("a", "a") },
		"exec-unterminated":        func() { _, _ = EXEC(`"a`) },
	}
	want := map[string]string{
		"rm-missing":               "remove missing",
		"copydir-exists":           "destination already exists",
		"copydir-file":             "source is not a directory",
		"copydir2-file":            "source is not a directory",
		"copydir2-existing-subdir": "destination already exists",
		"copy-self":                "are the same file",
		"exec-unterminated":        "unterminated quote",
	}
	if name := os.Getenv("WAILS_S_FATAL"); name != "" {
		cases[name]()
		os.Exit(0)
	}
	for name := range cases {
		t.Run(name, func(t *testing.T) {
			cmd := exec.Command(os.Args[0], "-test.run=^TestFatalPaths$")
			cmd.Dir = t.TempDir()
			cmd.Env = append(os.Environ(), "WAILS_S_FATAL="+name)
			out, err := cmd.CombinedOutput()
			var exit *exec.ExitError
			require.ErrorAs(t, err, &exit, "%s", out)
			assert.Equal(t, 1, exit.ExitCode())
			assert.Contains(t, string(out), want[name])
		})
	}
}
