//go:build production

package fluidui

// A production build keeps nothing across a rebuild: these take the place of
// keep_rebuild_dev.go, so the hooks compile away and devstate is not linked.

func keepNamed(string, any) {}

func keepNav(string, *Nav) {}

func widgetAdded(*UI, *Widget) {}
