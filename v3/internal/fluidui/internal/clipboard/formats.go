package clipboard

import (
	"bytes"
	"fmt"
	"strconv"
)

const maxClipboardBytes = 32 << 20

// Windows HTML clipboard offsets count UTF-8 bytes from the beginning of the
// complete payload, not characters in the document fragment.
func windowsHTML(fragment []byte) []byte {
	const header = "Version:1.0\r\nStartHTML:%010d\r\nEndHTML:%010d\r\nStartFragment:%010d\r\nEndFragment:%010d\r\n"
	const before = "<html><body><!--StartFragment-->"
	const after = "<!--EndFragment--></body></html>"
	start := len(fmt.Sprintf(header, 0, 0, 0, 0))
	result := fmt.Sprintf(header, start, start+len(before)+len(fragment)+len(after), start+len(before), start+len(before)+len(fragment))
	return append([]byte(result+before+string(fragment)+after), 0)
}
func unwrapWindowsHTML(data []byte) ([]byte, error) {
	offset := func(key string) (int, error) {
		p := bytes.Index(data, []byte(key))
		if p < 0 {
			return 0, fmt.Errorf("HTML clipboard missing %s", key)
		}
		value := data[p+len(key):]
		if e := bytes.IndexAny(value, "\r\n"); e >= 0 {
			value = value[:e]
		}
		return strconv.Atoi(string(bytes.TrimSpace(value)))
	}
	start, err := offset("StartFragment:")
	if err != nil {
		return nil, err
	}
	end, err := offset("EndFragment:")
	if err != nil || start < 0 || end < start || end > len(data) {
		return nil, fmt.Errorf("invalid HTML clipboard bounds")
	}
	return data[start:end], nil
}
