// Package updatewindow is where FluidUI leaves the window it draws for the updater.
//
// pkg/application opens the updater's own window and must not import the toolkit, so it
// looks here. Only a program with pkg/fluidui/window in it finds something. Any other has
// no renderer, and shows the web page.
package updatewindow

// Content is an application.Content that shows how an update is going, or nil.
// pkg/fluidui/window sets it as the program starts.
var Content any
