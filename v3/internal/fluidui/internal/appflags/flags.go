// Package appflags shares command-line flag handling between demo applications.
package appflags

import "flag"

// IsSet reports whether a flag was explicitly supplied, including a value equal
// to its default. Call it after parsing; comparing flag values loses this intent.
func IsSet(flags *flag.FlagSet, name string) bool {
	set := false
	flags.Visit(func(f *flag.Flag) {
		if f.Name == name {
			set = true
		}
	})
	return set
}
