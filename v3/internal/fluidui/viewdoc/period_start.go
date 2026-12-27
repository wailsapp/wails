package viewdoc

import "time"

// PeriodStart is the first day of the week (from Monday), month or quarter when falls
// in, as a chart's buckets and a table's grouped rows count them, so a where that keeps
// this quarter's rows and the group headed by the quarter agree on where it starts.
func PeriodStart(when time.Time, bucket string) time.Time { return bucketStart(when, bucket) }
