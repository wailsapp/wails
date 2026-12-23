// Package uihost joins pkg/fluidui to the renderers, window hosts and tools in this
// module. It keeps those details out of the public API, as proptrace does for
// properties.
package uihost

// Key is the first argument of the pkg/fluidui functions that only this module's
// hosts may call. Being internal, it can only be named inside this module.
type Key struct{ _ struct{} }
