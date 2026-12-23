package fluidui

// TextInputSource lets a controller-owned editor participate in the host's
// existing IME bridge. Calls belong on the UI goroutine. A session must reject
// changes after its original document or selection changes.
type TextInputSource interface{ BeginComposition() TextCompositionSession }

type TextCompositionSession interface {
	Valid() bool
	Context() (TextInputContext, bool)
	Update(TextComposition) bool
	Commit(TextInputCommit) bool
	Cancel()
}
