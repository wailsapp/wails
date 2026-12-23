//go:build production

package window

// A shipped application serves no automation, and links none of it.
func (*View) startAutomation(string, func()) func() { return func() {} }

func (*View) automationServing() {}
