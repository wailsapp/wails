package taskfile

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const everything = `version: "3"
silent: true
shopt: [globstar]
dotenv: [.env, .env.local]
output: prefixed
run: once
interval: 1s
requires:
  preconditions: [NAME]
  other: [ignored]
unknown: {nested: [1, two]}
includes:
  short: ./Short.yml
  long:
    taskfile: ./Long.yml
    dir: sub
    optional: true
    internal: true
    aliases: [l, lng]
    vars: {A: b}
    checksum: abc
    flatten: true
vars:
  STATIC: value
  SHELL: {sh: uname}
  REF: {ref: .STATIC}
  MAP: {map: thing}
  LIST: [a, b]
env:
  KEY: value
tasks:
  empty:
  full:
    summary: the summary
    desc: the description
    aliases: [f]
    label: Full
    dir: work
    silent: true
    internal: true
    interactive: true
    prompt: sure?
    vars: {V: 1}
    deps:
      - plain
      - task: other
        silent: true
        vars: {W: 2}
    cmds:
      - echo plain
      - cmd: echo struct
        silent: true
        ignore_error: true
        platforms: [linux, windows/amd64]
        vars: {X: 3}
      - task: called
      - for: LIST
        cmd: echo scalar
      - for: [a, b]
        task: each
      - for:
          var: LIST
          items: [c, d]
          task: each
          vars: {Y: 4}
      - for: {items: not-a-list}
      - echo: shorthand
    platforms: [darwin]
    sources: ["**/*.go", {exclude: vendor/**}, {other: kept}]
    generates: [bin/app]
    status: [test -f x]
    preconditions:
      - sh: test -d .
        msg: missing
      - bare
    env: {E: f}
    method: checksum
    run: always
    short: s
    defer: [echo done]
    interval: 2s
    unrecognised: kept in definition
`

func write(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "Taskfile.yml")
	require.NoError(t, os.WriteFile(path, []byte(content), 0o600))
	return path
}

func TestParseSnapshot(t *testing.T) {
	path := write(t, everything)
	parsed, err := Parse(path)
	require.NoError(t, err)
	assert.Equal(t, path, parsed.Location)
	parsed.Location = "Taskfile.yml"
	data, err := json.MarshalIndent(parsed, "", "  ")
	require.NoError(t, err)
	assertGolden(t, "everything.json", string(data)+"\n")
}

func TestParseEmptySections(t *testing.T) {
	parsed, err := Parse(write(t, "version: '3'\nincludes:\nvars:\nenv:\ntasks:\n"))
	require.NoError(t, err)
	assert.Empty(t, parsed.Includes)
	assert.Empty(t, parsed.Vars)
	assert.Empty(t, parsed.Env)
	assert.NotNil(t, parsed.Tasks)
	parsed, err = Parse(write(t, "version: '3'\n"))
	require.NoError(t, err)
	assert.NotNil(t, parsed.Tasks)
}

func TestParseErrors(t *testing.T) {
	_, err := Parse(filepath.Join(t.TempDir(), "absent"))
	assert.ErrorContains(t, err, "wake: read ")
	assert.ErrorIs(t, err, os.ErrNotExist)
	for content, message := range map[string]string{
		"a: [":                              "wake: parse ",
		"":                                  "wake: empty Taskfile: ",
		"- list":                            "migration expects a Taskfile mapping in ",
		"tasks: {}":                         `wake: unsupported Taskfile version "" in `,
		"version: '2'":                      `wake: unsupported Taskfile version "2" in `,
		"includes: [a]":                     "invalid includes mapping",
		"includes: {a: [b]}":                "invalid include mapping",
		"includes: {a: {vars: [b]}}":        "invalid vars mapping",
		"vars: [a]":                         "invalid vars mapping",
		"env: [a]":                          "invalid env mapping",
		"tasks: [a]":                        "invalid tasks mapping",
		"tasks: {a: [b]}":                   `invalid task mapping for "a"`,
		"tasks: {a: {vars: [b]}}":           "invalid vars mapping",
		"tasks: {a: {env: [b]}}":            "invalid env mapping",
		"tasks: {a: {deps: [{vars: [b]}]}}": "invalid vars mapping",
		"tasks: {a: {cmds: [{vars: [b]}]}}": "invalid vars mapping",
		"tasks: {a: {cmds: [{for: {vars: [b]}}]}}": "invalid vars mapping",
		"tasks: {a: {desc: x, desc: y}}":           "already defined",
		"other: *missing":                          "unknown anchor",
	} {
		_, err := Parse(write(t, content))
		assert.ErrorContains(t, err, message, content)
	}
}
