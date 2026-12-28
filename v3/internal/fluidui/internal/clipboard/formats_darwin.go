//go:build darwin && !ios

package clipboard

import (
	"bytes"
	"fmt"
	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
	"runtime"
	"sync"
	"unsafe"
)

var appKit struct {
	sync.Once
	err error
}
var selector = objc.RegisterName

func withPasteboard(action func(objc.ID) error) error {
	appKit.Do(func() {
		_, appKit.err = purego.Dlopen("/System/Library/Frameworks/AppKit.framework/AppKit", purego.RTLD_LAZY|purego.RTLD_GLOBAL)
	})
	if appKit.err != nil {
		return appKit.err
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	pool := objc.Send[objc.ID](objc.ID(objc.GetClass("NSAutoreleasePool")), selector("new"))
	defer objc.Send[struct{}](pool, selector("drain"))
	board := objc.Send[objc.ID](objc.ID(objc.GetClass("NSPasteboard")), selector("generalPasteboard"))
	if board == 0 {
		return ErrUnavailable
	}
	return action(board)
}
func pasteboardString(value string) objc.ID {
	data := []byte(value)
	var p unsafe.Pointer
	if len(data) > 0 {
		p = unsafe.Pointer(&data[0])
	}
	s := objc.Send[objc.ID](objc.ID(objc.GetClass("NSString")), selector("alloc"))
	s = objc.Send[objc.ID](s, selector("initWithBytes:length:encoding:"), p, uintptr(len(data)), uintptr(4))
	runtime.KeepAlive(data)
	return objc.Send[objc.ID](s, selector("autorelease"))
}
func pasteboardType(name string) objc.ID { return pasteboardString(uniformType(name)) }
func platformClipboard() *Clipboard {
	return &Clipboard{
		readNative: func() (string, error) {
			_, data, err := readMacFormats([]string{"text/plain"})
			return string(data), err
		},
		writeNative: func(value string) error { return writeMacFormats(map[string][]byte{"text/plain": []byte(value)}) },
		readFormats: readMacFormats, writeFormats: writeMacFormats,
	}
}
func readMacFormats(preferred []string) (format string, data []byte, err error) {
	err = withPasteboard(func(board objc.ID) error {
		format, data, err = readMacBoard(board, preferred)
		return err
	})
	return
}
func readMacBoard(board objc.ID, preferred []string) (format string, data []byte, err error) {
	err = func() error {
		for _, name := range preferred {
			value := objc.Send[objc.ID](board, selector("dataForType:"), pasteboardType(name))
			if value == 0 {
				continue
			}
			length := objc.Send[uintptr](value, selector("length"))
			if length > maxClipboardBytes {
				return fmt.Errorf("clipboard payload exceeds 32 MiB")
			}
			p := objc.Send[unsafe.Pointer](value, selector("bytes"))
			if length > 0 && p == nil {
				return ErrUnavailable
			}
			data = bytes.Clone(unsafe.Slice((*byte)(p), int(length)))
			format = name
			return nil
		}
		return nil
	}()
	return
}
func writeMacFormats(formats map[string][]byte) error {
	return withPasteboard(func(board objc.ID) error { return writeMacBoard(board, formats) })
}
func writeMacBoard(board objc.ID, formats map[string][]byte) error {
	item := objc.Send[objc.ID](objc.ID(objc.GetClass("NSPasteboardItem")), selector("new"))
	defer objc.Send[struct{}](item, selector("release"))
	for name, data := range formats {
		if len(data) > maxClipboardBytes {
			return fmt.Errorf("clipboard payload exceeds 32 MiB")
		}
		var p unsafe.Pointer
		if len(data) > 0 {
			p = unsafe.Pointer(&data[0])
		}
		value := objc.Send[objc.ID](objc.ID(objc.GetClass("NSData")), selector("dataWithBytes:length:"), p, uintptr(len(data)))
		runtime.KeepAlive(data)
		if !objc.Send[bool](item, selector("setData:forType:"), value, pasteboardType(name)) {
			return ErrUnavailable
		}
	}
	items := objc.Send[objc.ID](objc.ID(objc.GetClass("NSArray")), selector("arrayWithObject:"), item)
	objc.Send[int64](board, selector("clearContents"))
	if !objc.Send[bool](board, selector("writeObjects:"), items) {
		return ErrUnavailable
	}
	return nil
}
