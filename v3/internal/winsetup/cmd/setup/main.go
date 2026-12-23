// Command setup is the Windows installer and uninstaller that wails3 package makes:
// internal/setupbuild builds it for the target and puts the application into it.
package main

import (
	"os"

	"github.com/wailsapp/wails/v3/internal/winsetup"
)

func main() {
	os.Exit(winsetup.Main())
}
