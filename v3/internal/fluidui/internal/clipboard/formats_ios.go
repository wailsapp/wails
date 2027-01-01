//go:build ios

package clipboard

import (
	"bytes"
	"fmt"
	"runtime"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
)

var selector = objc.RegisterName

// The general UIPasteboard holds the formats as one item, typed as on macOS. A
// read from another application's copy asks the person to allow pasting, so it
// is made only for an explicit paste.
func platformClipboard() *Clipboard {
	return &Clipboard{
		readNative: func() (string, error) {
			_, data, err := readIOSFormats([]string{"text/plain"})
			return string(data), err
		},
		writeNative:  func(value string) error { return writeIOSFormats(map[string][]byte{"text/plain": []byte(value)}) },
		readFormats:  readIOSFormats,
		writeFormats: writeIOSFormats,
	}
}

var uiKit struct {
	sync.Once
	err error
}

func withUIPasteboard(action func(objc.ID) error) error {
	uiKit.Do(func() {
		_, uiKit.err = purego.Dlopen("/System/Library/Frameworks/UIKit.framework/UIKit", purego.RTLD_LAZY|purego.RTLD_GLOBAL)
	})
	if uiKit.err != nil {
		return uiKit.err
	}
	class := objc.ID(objc.GetClass("UIPasteboard"))
	if class == 0 {
		return ErrUnavailable
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	pool := objc.Send[objc.ID](objc.ID(objc.GetClass("NSAutoreleasePool")), selector("new"))
	defer objc.Send[struct{}](pool, selector("drain"))
	board := objc.Send[objc.ID](class, selector("generalPasteboard"))
	if board == 0 {
		return ErrUnavailable
	}
	return action(board)
}

// nsString makes an autoreleased NSString of UTF-8 bytes.
func nsString(data []byte) objc.ID {
	var p unsafe.Pointer
	if len(data) > 0 {
		p = unsafe.Pointer(&data[0])
	}
	s := objc.Send[objc.ID](objc.ID(objc.GetClass("NSString")), selector("alloc"))
	s = objc.Send[objc.ID](s, selector("initWithBytes:length:encoding:"), p, uintptr(len(data)), uintptr(4))
	runtime.KeepAlive(data)
	return objc.Send[objc.ID](s, selector("autorelease"))
}

// dataBytes copies an NSData's bytes.
func dataBytes(value objc.ID) ([]byte, error) {
	length := objc.Send[uintptr](value, selector("length"))
	if length > maxClipboardBytes {
		return nil, fmt.Errorf("clipboard payload exceeds 32 MiB")
	}
	p := objc.Send[unsafe.Pointer](value, selector("bytes"))
	if length > 0 && p == nil {
		return nil, ErrUnavailable
	}
	if length == 0 {
		return []byte{}, nil
	}
	return bytes.Clone(unsafe.Slice((*byte)(p), int(length))), nil
}

func readIOSFormats(preferred []string) (format string, data []byte, err error) {
	err = withUIPasteboard(func(board objc.ID) error {
		format, data, err = readIOSBoard(board, preferred)
		return err
	})
	return
}

func readIOSBoard(board objc.ID, preferred []string) (string, []byte, error) {
	for _, name := range preferred {
		var value objc.ID
		if name == "text/plain" {
			// Another application's text can be in any of the text types; the
			// pasteboard's string converts from them.
			if s := objc.Send[objc.ID](board, selector("string")); s != 0 {
				value = objc.Send[objc.ID](s, selector("dataUsingEncoding:"), uintptr(4))
			}
		} else {
			value = objc.Send[objc.ID](board, selector("dataForPasteboardType:"), nsString([]byte(uniformType(name))))
		}
		if value == 0 {
			continue
		}
		data, err := dataBytes(value)
		if err != nil {
			return "", nil, err
		}
		return name, data, nil
	}
	return "", nil, nil
}

func writeIOSFormats(formats map[string][]byte) error {
	return withUIPasteboard(func(board objc.ID) error { return writeIOSBoard(board, formats) })
}

func writeIOSBoard(board objc.ID, formats map[string][]byte) error {
	item := objc.Send[objc.ID](objc.ID(objc.GetClass("NSMutableDictionary")), selector("dictionary"))
	for name, data := range formats {
		if len(data) > maxClipboardBytes {
			return fmt.Errorf("clipboard payload exceeds 32 MiB")
		}
		var value objc.ID
		if name == "text/plain" {
			// A string, not data, is what other applications read as text.
			value = nsString(data)
		} else {
			var p unsafe.Pointer
			if len(data) > 0 {
				p = unsafe.Pointer(&data[0])
			}
			value = objc.Send[objc.ID](objc.ID(objc.GetClass("NSData")), selector("dataWithBytes:length:"), p, uintptr(len(data)))
			runtime.KeepAlive(data)
		}
		objc.Send[struct{}](item, selector("setObject:forKey:"), value, nsString([]byte(uniformType(name))))
	}
	items := objc.Send[objc.ID](objc.ID(objc.GetClass("NSArray")), selector("arrayWithObject:"), item)
	objc.Send[struct{}](board, selector("setItems:"), items)
	return nil
}
