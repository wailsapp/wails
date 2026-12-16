package events

import (
	"fmt"
	"os"
	"reflect"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func tables() map[string]any {
	return map[string]any{
		"common": Common, "linux": Linux, "mac": Mac, "windows": Windows, "ios": IOS, "android": Android,
	}
}

// Event names and numeric IDs are shared with native code and the JS runtime.
// Set UPDATE_GOLDEN=1 to rewrite the snapshot.
func TestEventTablesSnapshot(t *testing.T) {
	var b strings.Builder
	names := []string{"common", "linux", "mac", "windows", "ios", "android"}
	for _, platform := range names {
		v := reflect.ValueOf(tables()[platform])
		for i := range v.NumField() {
			id := v.Field(i).Uint()
			fmt.Fprintf(&b, "%s.%s %s %d %q\n", platform, v.Type().Field(i).Name, v.Field(i).Type().Name(), id, JSEvent(uint(id)))
		}
	}
	b.WriteString("-- eventToJS --\n")
	var ids []uint
	for id := range eventToJS {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	for _, id := range ids {
		fmt.Fprintf(&b, "%d %s\n", id, eventToJS[id])
	}
	b.WriteString("-- knownEvents --\n")
	var known []string
	for name := range knownEvents {
		known = append(known, name)
	}
	slices.Sort(known)
	b.WriteString(strings.Join(known, "\n") + "\n")

	for _, platform := range []string{"darwin", "linux", "windows"} {
		fmt.Fprintf(&b, "-- defaultWindowEventMapping %s --\n", platform)
		mapping := defaultWindowEventMapping[platform]
		var sources []WindowEventType
		for source := range mapping {
			sources = append(sources, source)
		}
		slices.Sort(sources)
		for _, source := range sources {
			fmt.Fprintf(&b, "%s => %s\n", JSEvent(uint(source)), JSEvent(uint(mapping[source])))
		}
	}

	const path = "testdata/event_tables.txt"
	if os.Getenv("UPDATE_GOLDEN") == "1" {
		require.NoError(t, os.WriteFile(path, []byte(b.String()), 0o644))
		return
	}
	want, err := os.ReadFile(path)
	require.NoError(t, err)
	assert.Equal(t, strings.ReplaceAll(string(want), "\r\n", "\n"), b.String())
}

func TestDefaultWindowEventMappingFollowsGOOS(t *testing.T) {
	assert.Equal(t, defaultWindowEventMapping[runtime.GOOS], DefaultWindowEventMapping())
}

func TestEventLookups(t *testing.T) {
	for _, name := range eventToJS {
		assert.True(t, IsKnownEvent(name), name)
	}
	assert.False(t, IsKnownEvent(""))
	assert.False(t, IsKnownEvent("custom:event"))
	assert.Equal(t, "", JSEvent(0))
}
