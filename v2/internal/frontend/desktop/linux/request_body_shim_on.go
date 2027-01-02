//go:build linux && (webkit2_40 || webkit2_41)

package linux

// These builds read request bodies, so they need the shim.
const useRequestBodyShim = true
