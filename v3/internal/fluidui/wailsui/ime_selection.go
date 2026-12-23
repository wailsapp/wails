package wailsui

// hostedIMESelection describes the Composer's virtual document in UTF-16 units.
// Its original application selection is replaced by the insertion point. No
// application text is retained here. AppKit owns this state on its main thread.
type hostedIMESelection struct {
	active                       bool
	caret, start, length, marked int
}

const maxIMEIndex = int(^uint(0)>>1) - 1 // reserve NSNotFound

func (s *hostedIMESelection) begin(caret int, active bool) {
	*s = hostedIMESelection{}
	if active {
		s.active = true
		s.caret = min(max(caret, 0), maxIMEIndex)
		s.start = s.caret
	}
}

func (s *hostedIMESelection) mark(units int, start, length uintptr) {
	if !s.active {
		return
	}
	s.marked = min(max(units, 0), maxIMEIndex-s.caret)
	offset := int(min(start, uintptr(s.marked)))
	s.start = s.caret + offset
	s.length = int(min(length, uintptr(s.marked-offset)))
}

func (s *hostedIMESelection) unmark() {
	s.start, s.length, s.marked = s.caret, 0, 0
}

func (s *hostedIMESelection) commit(units int) {
	if !s.active {
		return
	}
	s.caret += min(max(units, 0), maxIMEIndex-s.caret)
	s.unmark()
}
