package datalogic

// Evaluations is how many computed values a query has worked out.
func (q *Query) Evaluations() int64 { return q.evaluations.Load() }
