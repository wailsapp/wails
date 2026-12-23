//go:build !windows

package main

// macOS SetSize/Size describe the NSWindow frame; GTK describes its window
// widget. Layout describes the content, so preserve the measured chrome inset.
// This workload keeps its window style and display fixed while resizing.
func (p *nativeProbe) resizeTarget(width, height int) (resizeGeometry, error) {
	nativeWidth, nativeHeight := p.nativeSize()
	return resizeGeometry{
		nativeWidth: width, nativeHeight: height,
		contentWidth:  p.lastLayoutWidth + width - nativeWidth,
		contentHeight: p.lastLayoutHeight + height - nativeHeight,
	}, nil
}
