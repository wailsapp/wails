//go:build linux && !(webkit2_40 || webkit2_41)

package linux

// These builds never read request bodies, so they are left alone.
const useRequestBodyShim = false
