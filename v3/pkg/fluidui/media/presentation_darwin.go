//go:build darwin && !ios

package media

import (
	"fmt"
	"structs"

	"github.com/ebitengine/purego/objc"
)

type affineTransform struct {
	_                structs.HostLayout
	A, B, C, D, X, Y float64
}

// preparePresentation runs only after the item is ready, which preloads the
// asset's duration and tracks keys. AVFoundation's compositor applies display
// geometry such as portrait rotation; no CPU pixel rotation is performed.
func (p *avPlayer) preparePresentation() error {
	if p.presentationReady {
		return nil
	}
	asset := p.item.Send(selector("asset"))
	for _, key := range []string{"duration", "tracks"} {
		var nativeErr objc.ID
		if status := objc.Send[int64](asset, selector("statusOfValueForKey:error:"), nsString(key), &nativeErr); status != 2 {
			return fmt.Errorf("video presentation property %s is unavailable", key)
		}
	}
	tracks := asset.Send(selector("tracksWithMediaType:"), nsString("vide"))
	count := objc.Send[uintptr](tracks, selector("count"))
	identity := affineTransform{A: 1, D: 1}
	for i := uintptr(0); i < count; i++ {
		track := tracks.Send(selector("objectAtIndex:"), i)
		if objc.Send[affineTransform](track, selector("preferredTransform")) == identity {
			continue
		}
		composition := class("AVVideoComposition").Send(selector("videoCompositionWithPropertiesOfAsset:"), asset)
		if composition == 0 {
			return fmt.Errorf("native video composition could not apply track geometry")
		}
		p.item.Send(selector("setVideoComposition:"), composition)
		break
	}
	// Attach output after configuring composition, so it cannot retain decoded
	// frames from before the transform was installed.
	attributes := class("NSMutableDictionary").Send(selector("dictionary"))
	format := class("NSNumber").Send(selector("numberWithUnsignedInt:"), uint32(bgraFormat))
	attributes.Send(selector("setObject:forKey:"), format, p.api.pixelFormatKey)
	output := class("AVPlayerItemVideoOutput").Send(selector("alloc")).Send(selector("initWithPixelBufferAttributes:"), attributes)
	if output == 0 {
		return fmt.Errorf("could not create video frame output")
	}
	output.Send(selector("setSuppressesPlayerRendering:"), true)
	p.item.Send(selector("addOutput:"), output)
	p.output = output
	p.presentationReady = true
	return nil
}
