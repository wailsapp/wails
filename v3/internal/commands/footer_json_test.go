package commands

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/wailsapp/wails/v3/internal/flags"
)

// keepFooterSetting restores DisableFooter, which main reads once the command ends.
func keepFooterSetting(t *testing.T) {
	saved := DisableFooter
	t.Cleanup(func() { DisableFooter = saved })
	DisableFooter = false
}

func TestDoctorJSONTurnsOffTheFooter(t *testing.T) {
	keepFooterSetting(t)
	saved := runDoctor
	t.Cleanup(func() { runDoctor = saved })
	var asked []bool
	runDoctor = func(json bool) error {
		asked = append(asked, json)
		return nil
	}

	require.NoError(t, Doctor(&flags.Doctor{}))
	assert.False(t, DisableFooter, "the report for people keeps the footer")

	require.NoError(t, Doctor(&flags.Doctor{JSON: true}))
	assert.True(t, DisableFooter, "nothing may follow the JSON report")
	assert.Equal(t, []bool{false, true}, asked)
}

func TestTaskListJSONTurnsOffTheFooter(t *testing.T) {
	keepFooterSetting(t)
	root := t.TempDir()
	taskfile := "version: '3'\ntasks:\n  hello:\n    desc: Says hello\n    cmds:\n      - echo hello\n"
	require.NoError(t, os.WriteFile(filepath.Join(root, "Taskfile.yml"), []byte(taskfile), 0o644))
	t.Chdir(root)

	require.NoError(t, RunTask(&RunTaskOptions{List: true, ListJSON: true}, nil))
	assert.True(t, DisableFooter, "nothing may follow the JSON task list")
}
