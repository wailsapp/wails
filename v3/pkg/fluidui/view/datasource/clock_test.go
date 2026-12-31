package datasource_test

import (
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/internal/datalogic"
)

// pinnedToday is the day pinToday pins the data logic's clock to: a year ahead, at
// the turn of a year, so a test that reads today from the machine's clock instead of
// the data logic's fails whenever it runs.
var pinnedToday = time.Date(2027, time.December, 31, 10, 30, 0, 0, time.Local)

// pinToday pins the data logic's clock to pinnedToday for the rest of the test: what
// a default of today, a stamp or a where's now reads, in the app and in Preview.
func pinToday(t *testing.T) time.Time {
	t.Helper()
	t.Cleanup(datalogic.SetClock(func() time.Time { return pinnedToday }))
	return pinnedToday
}
