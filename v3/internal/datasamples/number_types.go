package datasamples

func presetNumberType(kind string) bool {
	kind = NormalizeDatabaseType(kind)
	return kind == "integer" || kind == "real"
}
