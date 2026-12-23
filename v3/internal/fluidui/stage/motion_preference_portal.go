package stage

import (
	"strconv"
	"strings"
)

func parsePortalMotion(output string) (bool, error) {
	// ReadOne returns exactly one GVariant wrapping a uint32. Unknown values
	// mean no preference per the portal contract; malformed replies are errors.
	output = strings.TrimSpace(output)
	const prefix, suffix = "(<uint32 ", ">,)"
	if !strings.HasPrefix(output, prefix) || !strings.HasSuffix(output, suffix) {
		return false, ErrMotionPreferenceUnavailable
	}
	n, err := strconv.ParseUint(strings.TrimSuffix(strings.TrimPrefix(output, prefix), suffix), 10, 32)
	if err != nil {
		return false, err
	}
	return n == 1, nil
}
