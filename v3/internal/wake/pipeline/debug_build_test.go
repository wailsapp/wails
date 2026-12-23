package pipeline

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestADebugRunCompilesForADebugger(t *testing.T) {
	config := testConfig(t)
	config.Build.Go.CompilerFlags = []string{"-B"}
	config.Build.TrimPath, config.Build.Strip = true, true
	debug, err := PlanBuild(config, Request{Verb: "build", TargetOS: "linux", TargetArch: "amd64", Development: true, Debug: true})
	require.NoError(t, err)
	spec := debug.Nodes["target:linux/amd64:compile"].Spec.(CompileSpec)
	assert.Equal(t, []string{"all=-N -l"}, spec.CompilerFlags, "every package unoptimised and not inlined, so each line stops and each variable reads")
	assert.False(t, spec.TrimPath, "Delve names files by the paths the build saw")
	assert.False(t, spec.Strip, "Delve reads the debug information")

	run, err := PlanBuild(config, Request{Verb: "build", TargetOS: "linux", TargetArch: "amd64", Development: true})
	require.NoError(t, err)
	assert.Empty(t, run.Nodes["target:linux/amd64:compile"].Spec.(CompileSpec).CompilerFlags, "Run stays optimised")

	release, err := PlanBuild(config, Request{Verb: "build", TargetOS: "linux", TargetArch: "amd64", Debug: true})
	require.NoError(t, err)
	assert.Equal(t, []string{"-B"}, release.Nodes["target:linux/amd64:compile"].Spec.(CompileSpec).CompilerFlags, "Debug is for development runs only")
}
