package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

const versionFile = "../../cmd/wails/internal/version.txt"

func checkError(err error) {
	if err != nil {
		println(err.Error())
		os.Exit(1)
	}
}

// updateVersion increments the minor segment and resets patch to 0.
// v2.11.0 -> v2.12.0, v2.12.3 -> v2.13.0
func updateVersion() string {
	currentVersionData, err := os.ReadFile(versionFile)
	checkError(err)
	currentVersion := string(currentVersionData)

	// Parse: "v2.11.0" -> ["v2", "11", "0"]
	vsplit := strings.Split(currentVersion, ".")
	if len(vsplit) < 3 {
		fmt.Printf("unexpected version format: %s\n", currentVersion)
		os.Exit(1)
	}

	minorVersion, err := strconv.Atoi(vsplit[1])
	checkError(err)
	minorVersion++
	vsplit[1] = strconv.Itoa(minorVersion)
	vsplit[2] = "0" // reset patch

	newVersion := strings.Join(vsplit, ".")
	err = os.WriteFile(versionFile, []byte(newVersion), 0o755)
	checkError(err)
	return newVersion
}

func main() {
	args := os.Args[1:]

	var newVersion string
	if len(args) > 0 {
		// Explicit version provided
		newVersion = args[0]
		err := os.WriteFile(versionFile, []byte(newVersion), 0o755)
		checkError(err)
	} else {
		// No version provided: minor bump
		newVersion = updateVersion()
	}

	fmt.Printf("Releasing %s\n", newVersion)
}
