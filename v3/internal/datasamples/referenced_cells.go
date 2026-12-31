package datasamples

import ()

type

// ReferencedCell reads column of the row id names in target: the payment
// terms of an invoice's client. ok is false when there is no such row.
ReferencedCell func(target *DatabaseTable, id any, column string) (value any, ok bool)
