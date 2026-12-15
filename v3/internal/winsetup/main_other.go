//go:build !windows

package winsetup

import (
	"fmt"
	"os"
)

// Main runs the installer on Windows. Anywhere else it says what it is.
func Main() int {
	fmt.Fprintln(os.Stderr, "This is a Windows installer.")
	return 2
}
