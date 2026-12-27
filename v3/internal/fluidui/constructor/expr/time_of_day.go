package expr

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// Time of day. A clinic's
// practitioner works from 09:00 until 17:00, and a booking must fall inside
// those hours, but there was no time of day to compare: works_from was text
// and starts_at a date and time, so the check was refused.
//
//   - a time column holds a time of day, "09:00", and is TimeType here;
//   - time(d) is the time of day of a date and time (or of a time), "14:30",
//     null for a null and an error for a value that is neither;
//   - a time compares with a time, and with text that reads as one
//     ('09:00'), by its minutes, so 9:30 is before 10:00;
//   - a time compared with a date is refused with the call that fixes it:
//     "compare time(starts_at) with works_from".

// TimeType is a time of day, for Check.
const TimeType Type = ListType + 1

func init() {
	functions["time"] = function{1, 1, "a date and time: time(starts_at) is its time of day, like 14:30"}
	Functions = append(Functions, "time")
}

// timeOfDayText reads "9:30", "09:30" and "21:30:15" as a time of day.
var timeOfDayText = regexp.MustCompile(`^([01]?[0-9]|2[0-3]):([0-5][0-9])(?::([0-5][0-9]))?$`)

// TimeOfDay is value's time of day as "15:04" (with ":05" when it has
// seconds): a date and time's, or a time's own; ok is false for anything
// else, a plain date included.
func TimeOfDay(value any) (string, bool) {
	text := strings.TrimSpace(Text(value))
	if parts := timeOfDayText.FindStringSubmatch(text); parts != nil {
		hour, _ := strconv.Atoi(parts[1])
		out := fmt.Sprintf("%02d:%s", hour, parts[2])
		if parts[3] != "" && parts[3] != "00" {
			out += ":" + parts[3]
		}
		return out, true
	}
	when, ok := Date(value)
	if !ok || !strings.ContainsAny(text, ":") {
		return "", false
	}
	if when.Second() != 0 {
		return when.Format("15:04:05"), true
	}
	return when.Format("15:04"), true
}

// timeOfDayMinutes is a time of day's seconds since midnight.
func timeOfDayMinutes(value any) (int, bool) {
	text := strings.TrimSpace(Text(value))
	parts := timeOfDayText.FindStringSubmatch(text)
	if parts == nil {
		return 0, false
	}
	hour, _ := strconv.Atoi(parts[1])
	minute, _ := strconv.Atoi(parts[2])
	second := 0
	if parts[3] != "" {
		second, _ = strconv.Atoi(parts[3])
	}
	return hour*3600 + minute*60 + second, true
}

// compareTimesOfDay orders two times of day by the time they are, so 9:30
// is before 10:00, which text order gets wrong; ok is false unless both are
// times of day.
func compareTimesOfDay(left, right any) (int, bool) {
	a, aOK := timeOfDayMinutes(left)
	b, bOK := timeOfDayMinutes(right)
	if !aOK || !bOK {
		return 0, false
	}
	switch {
	case a < b:
		return -1, true
	case a > b:
		return 1, true
	}
	return 0, true
}

// checkTimeOfDay is the type of time(x).
func (n *callNode) checkTimeOfDay(argTypes []Type) (Type, error) {
	if t := argTypes[0]; t != Any && t != DateType && t != TimeType && t != TextType {
		return Any, &Error{Pos: n.pos, Msg: fmt.Sprintf("time needs a date and time, and %s is %s", sourceOf(n.args[0]), t)}
	}
	return TimeType, nil
}

// evalTimeOfDay is time(x): its time of day, or null.
func (n *callNode) evalTimeOfDay(args []any) (any, error) {
	if isNull(args[0]) {
		return nil, nil
	}
	if text, ok := TimeOfDay(args[0]); ok {
		return text, nil
	}
	return nil, &Error{Pos: n.pos, Msg: fmt.Sprintf("time needs a date and time like 2026-12-24 09:30; %s is not one", describe(args[0]))}
}

// timesCompare reports whether a comparison of left and right is one of
// times of day: a time with a time, or with text such as '09:00'.
func timesCompare(left, right Type) bool {
	return left == TimeType && (right == TimeType || right == TextType) || right == TimeType && left == TextType
}

// timeCompareHint is what a refusal to compare a time with a date adds:
// the call that compares them, time(starts_at).
func timeCompareHint(n *binaryNode, left, right Type) string {
	date, other := n.left, n.right
	switch {
	case left == DateType && right == TimeType:
	case left == TimeType && right == DateType:
		date, other = n.right, n.left
	default:
		return ""
	}
	return fmt.Sprintf(": compare time(%s) with %s", sourceOf(date), sourceOf(other))
}
