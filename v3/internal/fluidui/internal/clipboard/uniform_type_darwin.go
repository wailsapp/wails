package clipboard

import "encoding/hex"

// uniformType names a MIME format as Apple's pasteboards do, with a private type
// for a format they have no name for.
func uniformType(name string) string {
	switch name {
	case "text/plain":
		return "public.utf8-plain-text"
	case "text/html":
		return "public.html"
	case "text/rtf":
		return "public.rtf"
	case "text/markdown":
		return "net.daringfireball.markdown"
	case "application/x-fluidui-rich-text+json":
		return "net.fluidui.rich-text.json"
	case "application/x-fluidui-rich-text+json":
		return "net.fluidui.rich-text.json"
	}
	return "net.fluidui.clipboard." + hex.EncodeToString([]byte(name))
}
