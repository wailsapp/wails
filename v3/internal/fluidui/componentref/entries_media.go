package componentref

var mediaEntries = []Entry{
	{
		ID: "map", Name: "Map",
		Summary: "A map shows a slippy map from tiles, which the user pans, zooms and clicks. It draws markers, flies to a place and reports where the camera is. Tiles come from OpenStreetMap unless another source is set.",
		Alt:     "A map of Western Europe with three markers, London, Paris and Berlin, zoom buttons at one corner and an attribution line at the bottom, above a line telling the reader to drag, scroll and click a marker",
		API:     []string{"NewMap", "MapProps", "MapInteraction", "MapStyle", "MapState", "Map"},
		Example: mapExample,
		// Tiles arrive over the network after the first frames.
		Frames: 180,
	},
	{
		ID: "pdf-viewer", Name: "PDF viewer",
		Summary: "A PDF viewer shows the pages of a PDF document with page controls and zoom. It opens bytes already in memory or a file on disk, with or without a password.",
		Alt:     "A PDF viewer with a toolbar of page arrows, a page box and zoom buttons, a column of page thumbnails at the left, and the cover of the brochure This is Wales beside it, a harbour town of coloured houses under a church spire",
		API: []string{"NewPDFViewerFromBytes", "NewPDFViewerFromBytesWithPassword", "NewPDFViewerFromFile", "NewPDFViewerFromFileWithPassword",
			"NewPDFViewer", "PDFViewerProps", "PDFPageProvider", "PDFViewer"},
		Example: pdfViewerExample,
		Frames:  150,
	},
	{
		ID: "image-comparison", Name: "Image comparison",
		Summary: "An image comparison lays two images of the same size over each other, with a divider the user drags to reveal one or the other. It suits before and after pictures, and the divider also works with the arrow keys.",
		Alt:     "A landscape drawn twice, in cool colours at the left of a vertical divider and in warm colours at the right, with Original and Graded labels in the corners and a round handle on the divider",
		API:     []string{"NewImageComparison", "ImageComparisonProps", "ImageComparisonImage", "ImageFit", "ImageComparison"},
		Example: imageComparisonExample,
	},
	{
		ID: "video", Name: "Video",
		Summary: "A video plays a file, a stream or a YouTube address through the platform's media framework and draws its frames on the GPU with the rest of the window, under controls for play, the timeline, time and sound. The built-in player is for macOS and for Linux, where it needs GStreamer; there is none on Windows or iOS. A YouTube address needs yt-dlp. The full screen button is not one of the default controls, and needs a Fullscreen callback to work.",
		Alt:     "The music video Lion by Casi playing, with a row of controls under it: pause, a timeline, the time, mute, volume and full screen",
		API:     []string{"NewVideo", "VideoOptions", "VideoControls", "VideoSkin", "Video"},
		Mount:   videoExample,
		Height:  380,
		Frames:  240,
	},
}
