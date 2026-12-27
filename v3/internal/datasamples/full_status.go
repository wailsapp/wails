package datasamples

import ()

type

// sampleFullStatus is a table whose status follows the rows that take its
// places.
sampleFullStatus struct {
	table    *DatabaseTable
	status   *DatabaseColumn
	full     string
	open     string
	capacity *DatabaseColumn
}
