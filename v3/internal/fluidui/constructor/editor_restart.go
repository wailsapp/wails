package constructor

// RestartFresh stops the running app and starts it again with nothing kept. A new
// wails3 dev hands nothing over: the one dev session that could keep state is the one
// being stopped, and it is not asked to. Debugging carries on as it was.
func (e *Editor) RestartFresh() {
	c := &e.console
	if c.job == nil || c.kind != RunJob || c.stopping {
		return
	}
	if e.Debugging() {
		c.then = e.debug.startRun
	} else {
		c.then = e.OnRun
	}
	e.ConsolePrint("Restarting the app with its state cleared")
	e.StopJob()
}
