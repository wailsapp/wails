// Command updater regenerates the WebView2 Go bindings in ../pkg/webview2
// from the WebView2 SDK IDL.
//
//	go run .                    update to the newest stable SDK, if newer
//	go run . -version 1.0.x.y   regenerate from that SDK version
//	go run . -force             regenerate even when already up to date
//	go run . -check             exit 1 when a newer stable SDK exists
//
// The run is ordered so that a failed download or generation leaves the tree
// as it was: the IDL is downloaded and the bindings generated and validated
// in memory before anything under pkg/ is written, files are replaced
// through temporary files, release notes are best-effort, and
// latest_version.txt is written last.
package main

import (
	_ "embed"
	"flag"
	"fmt"
	"log"
	"os"
	"strings"

	"updater/generator"
)

//go:embed latest_version.txt
var latestVersionProcessed string

const (
	bindingsDir    = "../pkg/webview2"
	versionMapFile = "../pkg/edge/version_map.go"
	latestFile     = "latest_version.txt"
	notesFile      = "latest_release_notes.txt"
)

func main() {
	log.SetFlags(0)
	version := flag.String("version", "", "SDK version to generate from (default: newest stable on NuGet)")
	force := flag.Bool("force", false, "regenerate even when the SDK version is not newer")
	check := flag.Bool("check", false, "only report whether a newer stable SDK exists (exit 1 if so)")
	flag.Parse()
	if err := run(*version, *force, *check); err != nil {
		log.Fatal(err)
	}
}

func run(version string, force, check bool) error {
	current := strings.TrimSpace(latestVersionProcessed)
	if version == "" {
		latest, err := LatestStableVersion()
		if err != nil {
			return err
		}
		version = latest
	}
	newer, err := CompareBrowserVersions(version, current)
	if err != nil {
		return fmt.Errorf("compare %q with %q: %w", version, current, err)
	}
	if check {
		if newer == 1 {
			fmt.Printf("SDK %s is newer than %s\n", version, current)
			os.Exit(1)
		}
		fmt.Printf("SDK %s is current\n", current)
		return nil
	}
	if newer != 1 && !force {
		fmt.Printf("SDK %s is current (latest stable is %s); nothing to do\n", current, version)
		return nil
	}

	fmt.Printf("Generating bindings from SDK %s (was %s)\n", version, current)
	idl, err := DownloadIDL(version)
	if err != nil {
		return err
	}
	files, err := generator.ParseIDL(idl)
	if err != nil {
		return fmt.Errorf("SDK %s: %w", version, err)
	}
	summary, err := writeBindings(bindingsDir, files)
	if err != nil {
		return err
	}
	fmt.Println(summary)

	// Release notes only document the update; never fail it over them.
	if notes, err := FetchReleaseNotes(version); err != nil {
		fmt.Fprintf(os.Stderr, "warning: release notes for %s: %v\n", version, err)
		unavailable := fmt.Sprintf("Version: %s\n\nRelease notes unavailable: %v\n", version, err)
		if err := writeFileAtomic(notesFile, []byte(unavailable)); err != nil {
			fmt.Fprintf(os.Stderr, "warning: %s: %v\n", notesFile, err)
		}
	} else {
		if err := updateVersionMap(versionMapFile, notes); err != nil {
			fmt.Fprintf(os.Stderr, "warning: %s: %v\n", versionMapFile, err)
		}
		if err := writeFileAtomic(notesFile, []byte(notes.Summary())); err != nil {
			fmt.Fprintf(os.Stderr, "warning: %s: %v\n", notesFile, err)
		}
	}

	return writeFileAtomic(latestFile, []byte(version))
}
