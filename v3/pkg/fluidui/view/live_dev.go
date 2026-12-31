//go:build !production

package view

import "github.com/wailsapp/wails/v3/internal/fluidui/viewtrace"

const liveViewsAllowed = true

// LiveAutomationEnv is the loopback address of an MCP server that lets a tool see
// and drive a development run: inspect, screenshot and input. It is off unless
// set, because anything on this computer could reach it. Constructor sets it for
// what it runs, and says so in its Console. The window host serves it, so a window
// built in Go has it too.
const LiveAutomationEnv = viewtrace.AutomationEnv
