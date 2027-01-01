// Maintained by fluidui's Ebitengine preparation script.
package graphicsdriver

// FailedFrameDrainer is an optional shutdown capability. DrainFailedFrame runs
// on the render thread after command production has stopped and all previously
// queued render callbacks have finished. It must not submit more drawing work.
//
// A nil result proves that neither the GPU nor the backend can still reference
// command upload or uniform storage from the failed frame. Backend aliases must
// also have been cleared. An error makes no such guarantee: the command manager
// retains all failed-frame storage. This is terminal cleanup, not recovery.
type FailedFrameDrainer interface {
	DrainFailedFrame() error
}

// GraphicsErrorChecker optionally observes native execution failures that were
// not yet visible when a driver operation returned. CheckGraphicsError runs on
// the render thread and must be nonblocking: it does not submit work, wait for
// the GPU, or release resources. A failure must be copied into a stable Go error
// before its native owner can be released. A nil result does not prove that
// pending GPU work will succeed or that its storage can be retired.
type GraphicsErrorChecker interface {
	CheckGraphicsError() error
}
