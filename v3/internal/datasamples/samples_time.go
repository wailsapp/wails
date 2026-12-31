package datasamples

import "strings"

var (
	sampleStartTimes = []string{"09:00", "08:30", "09:00", "10:00", "08:00"}
)

var (
	sampleEndTimes = []string{"17:00", "16:30", "17:30", "18:00", "17:00"}
)

var (
	sampleOtherTimes = []string{"09:30", "11:00", "13:30", "15:00", "16:30"}
)

// sampleTimeValue is the time of day of column's index-th sample row.
func sampleTimeValue(column *DatabaseColumn, index int) string {
	times := sampleOtherTimes
	switch sampleTimeEnd(column.Name) {
	case 1:
		times = sampleEndTimes
	case -1:
		times = sampleStartTimes
	}
	return times[index%len(times)]
}

// sampleTimeEnd is -1 for a start's name, 1 for an end's, else 0.
func sampleTimeEnd(name string) int {
	for _, word := range strings.Split(strings.ToLower(name), "_") {
		switch word {
		case "until", "end", "ends", "close", "closes", "closing", "to", "finish", "finishes":
			return 1
		case "from", "start", "starts", "open", "opens", "opening", "begin", "begins":
			return -1
		}
	}
	return 0
}
