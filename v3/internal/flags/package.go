package flags

// ToolPackage represents the options for the package command
type ToolPackage struct {
	Common

	Format          string `name:"format" description:"Package format to generate (deb, rpm, archlinux, dmg)" default:"deb"`
	ExecutableName  string `name:"name" description:"Name of the executable to package" default:"myapp"`
	ConfigPath      string `name:"config" description:"Path to the package configuration file" default:""`
	Out             string `name:"out" description:"Path to the output dir" default:"."`
	BackgroundImage string `name:"background" description:"Path to an optional background image for the DMG" default:""`
	DmgVolumeIcon   string `name:"volume-icon" description:"Path to the icon shown for the mounted DMG volume" default:""`
	DmgFileIcon     string `name:"file-icon" description:"Path to the icon shown for the DMG file in Finder" default:""`
	DmgFiles        string `name:"files" description:"Additional DMG files as name=path pairs separated by commas" default:""`
	DmgWindowWidth  int    `name:"window-width" description:"DMG Finder window width in pixels" default:"540"`
	DmgWindowHeight int    `name:"window-height" description:"DMG Finder window height in pixels" default:"380"`
	DmgIconSize     int    `name:"icon-size" description:"DMG icon size in pixels (default 96)" default:"0"`
	DmgTextSize     int    `name:"text-size" description:"DMG icon label size in points (default 12)" default:"0"`
	// A position is an icon's centre as x,y, from the top left of the window's content.
	DmgAppPosition          string `name:"app-position" description:"Where the app sits in the DMG window, as x,y" default:""`
	DmgApplicationsPosition string `name:"applications-position" description:"Where the Applications folder sits in the DMG window, as x,y" default:""`
	DmgBackgroundColor      string `name:"background-color" description:"DMG window background colour as #rrggbb, when there is no background image" default:""`
	CreateDMG               bool   `name:"create-dmg" description:"Create a macOS DMG file" default:"false"`
}
