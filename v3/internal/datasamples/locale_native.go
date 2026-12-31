package datasamples

// nativeLocale is "": samples read only the environment's locale, so
// SystemLocale reads LC_ALL, LC_TIME and LANG.
func nativeLocale() string { return "" }
