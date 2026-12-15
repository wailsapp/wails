//go:build !js

package atlas

import "image"

type browserImageState struct{}

func (*Image) rememberBrowserPixels([]byte, image.Rectangle) {}
func (*Image) forgetBrowserPixels()                          {}

func BrowserGraphicsGeneration() uint64 { return 0 }
