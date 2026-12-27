//go:build race

package testenv

// raceEnabled reports a build with the race detector, whose processes need
// several times the memory, so MainSharded runs fewer at once.
const raceEnabled = true
