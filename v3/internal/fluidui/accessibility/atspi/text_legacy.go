package atspi

import (
	"slices"
	"sort"
	"unicode"

	"github.com/godbus/dbus/v5"
	"github.com/wailsapp/wails/v3/internal/fluidui/typesetting/segmenter"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func legacyBoundaries(t *fluidui.AccessibilityTextSnapshot, boundary uint32) []int {
	text := []rune(t.Value)
	points := []int{0, len(text)}
	switch boundary {
	case 0:
		for i := range text {
			points = append(points, i)
		}
	case 1, 2:
		var s segmenter.Segmenter
		s.Init(text)
		words := s.WordIterator()
		for words.Next() {
			word := words.Word()
			offset := word.Offset
			if boundary == 2 {
				offset += len(word.Text)
			}
			points = append(points, offset)
		}
	case 3, 4:
		for i, r := range text {
			if r != '.' && r != '!' && r != '?' && r != '\n' && r != '。' && r != '！' && r != '？' {
				continue
			}
			end := i + 1
			if boundary == 3 {
				for end < len(text) && unicode.IsSpace(text[end]) {
					end++
				}
			}
			points = append(points, end)
		}
	case 5, 6:
		for i, r := range text {
			if r == '\n' {
				if boundary == 5 {
					i++
				}
				points = append(points, i)
			}
		}
		// Visible boxes describe soft wraps that have no newline in the value.
		rows := map[float64][2]int{}
		for _, box := range t.Boxes {
			row, ok := rows[box.Bounds.Y]
			if !ok {
				row = [2]int{box.Start, box.End}
			} else {
				row[0], row[1] = min(row[0], box.Start), max(row[1], box.End)
			}
			rows[box.Bounds.Y] = row
		}
		for _, row := range rows {
			if boundary == 5 {
				points = append(points, row[0])
			} else {
				end := row[1]
				if end > 0 && text[end-1] == '\n' {
					end--
				}
				points = append(points, end)
			}
		}
	}
	slices.Sort(points)
	return slices.Compact(points)
}

func (o *textObject) legacyText(offset int32, boundary uint32, direction int) (string, int32, int32, *dbus.Error) {
	e, err := o.snapshot()
	if err != nil {
		return "", 0, 0, err
	}
	length := e.node.Text.Length()
	if offset < 0 || int(offset) > length || boundary > 6 {
		return "", 0, 0, invalidArgument()
	}
	points := legacyBoundaries(e.node.Text, boundary)
	index := sort.Search(len(points), func(i int) bool { return points[i] > int(offset) }) - 1 + direction
	if index < 0 {
		return "", 0, 0, nil
	}
	if index+1 >= len(points) {
		return "", int32(length), int32(length), nil
	}
	start, end := points[index], points[index+1]
	return string([]rune(e.node.Text.Value)[start:end]), int32(start), int32(end), nil
}
func (o *textObject) GetTextAtOffset(offset int32, boundary uint32) (string, int32, int32, *dbus.Error) {
	return o.legacyText(offset, boundary, 0)
}
func (o *textObject) GetTextBeforeOffset(offset int32, boundary uint32) (string, int32, int32, *dbus.Error) {
	return o.legacyText(offset, boundary, -1)
}
func (o *textObject) GetTextAfterOffset(offset int32, boundary uint32) (string, int32, int32, *dbus.Error) {
	return o.legacyText(offset, boundary, 1)
}

func (o *editableTextObject) clipboard(action fluidui.AccessibilityAction, start, end int32) (bool, *dbus.Error) {
	e, err := (&textObject{o.a, o.path}).snapshot()
	if err != nil {
		return false, err
	}
	if e.node.Text.Protected || start < 0 || end < start || int(end) > e.node.Text.Length() {
		return false, invalidArgument()
	}
	return o.a.enqueueRequest(o.path, fluidui.AccessibilityRequest{Action: action, Start: int(start), End: int(end)})
}
func (o *editableTextObject) CopyText(start, end int32) *dbus.Error {
	accepted, err := o.clipboard(fluidui.AccessibilityCopyText, start, end)
	if err == nil && !accepted {
		return unsupported()
	}
	return err
}
func (o *editableTextObject) CutText(start, end int32) (bool, *dbus.Error) {
	return o.clipboard(fluidui.AccessibilityCutText, start, end)
}
func (o *editableTextObject) PasteText(position int32) (bool, *dbus.Error) {
	return o.clipboard(fluidui.AccessibilityPasteText, position, position)
}
