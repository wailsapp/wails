//go:build darwin && !ios

package objcblock

import (
	"fmt"
	"reflect"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
)

const (
	hasCopyDispose = 1 << 25
	hasSignature   = 1 << 30
)

// literal is the block ABI layout followed by one captured word: the key of the
// Go function. _Block_copy copies it along with the header.
type literal struct {
	isa        uintptr
	flags      int32
	reserved   int32
	invoke     uintptr
	descriptor *descriptor
	key        uintptr
}

type descriptor struct {
	reserved  uintptr
	size      uintptr
	copy      uintptr
	dispose   uintptr
	signature *byte
}

// shared is what every block of one Go function type has in common. It is cached
// for the life of the process, which keeps the Go memory that C points at alive.
type shared struct {
	invoke     uintptr
	descriptor *descriptor
	signature  []byte
}

var (
	initOnce   sync.Once
	stackISA   uintptr
	blockCopy  func(unsafe.Pointer) objc.Block
	copyHelper uintptr
	dispose    uintptr

	mu        sync.Mutex
	types     = map[reflect.Type]*shared{}
	functions = map[uintptr]reflect.Value{}
	lastKey   uintptr
)

func initRuntime() {
	lib, err := purego.Dlopen("/usr/lib/libSystem.B.dylib", purego.RTLD_NOW|purego.RTLD_GLOBAL)
	if err != nil {
		panic("objcblock: " + err.Error())
	}
	stackISA, err = purego.Dlsym(lib, "_NSConcreteStackBlock")
	if err != nil {
		panic("objcblock: " + err.Error())
	}
	purego.RegisterLibFunc(&blockCopy, lib, "_Block_copy")
	copyHelper = purego.NewCallback(func(_, _ uintptr) {})
	// The runtime calls dispose once, when the last reference is released.
	dispose = purego.NewCallback(func(block uintptr) {
		key := keyOf(block)
		mu.Lock()
		delete(functions, key)
		mu.Unlock()
	})
}

func keyOf(block uintptr) uintptr {
	// The block lives in C memory, so it cannot move under us.
	p := *(*unsafe.Pointer)(unsafe.Pointer(&block))
	return (*literal)(p).key
}

// New returns a heap block that calls fn. fn must be a func whose first
// parameter is objc.Block and which returns at most one value. Release the block
// with Release when Go no longer needs its own reference; it stays valid for as
// long as the Objective-C side holds one.
func New(fn any) objc.Block {
	initOnce.Do(initRuntime)

	value := reflect.ValueOf(fn)
	typ := value.Type()

	mu.Lock()
	s := types[typ]
	if s == nil {
		s = newShared(typ)
		types[typ] = s
	}
	lastKey++
	key := lastKey
	functions[key] = value
	mu.Unlock()

	// The template escapes to the Go heap because it is passed as a pointer to a
	// func value, and the Go heap does not move.
	template := &literal{
		isa:        stackISA,
		flags:      hasCopyDispose | hasSignature,
		invoke:     s.invoke,
		descriptor: s.descriptor,
		key:        key,
	}
	return blockCopy(unsafe.Pointer(template))
}

// newShared must be called with mu held.
func newShared(typ reflect.Type) *shared {
	s := &shared{signature: append([]byte(signature(typ)), 0)}
	trampoline := reflect.MakeFunc(typ, func(args []reflect.Value) []reflect.Value {
		key := keyOf(uintptr(args[0].Uint()))
		mu.Lock()
		target, ok := functions[key]
		mu.Unlock()
		if !ok {
			panic("objcblock: invoked a block that was already disposed")
		}
		return target.Call(args)
	})
	s.invoke = purego.NewCallback(trampoline.Interface())
	s.descriptor = &descriptor{
		size:      unsafe.Sizeof(literal{}),
		copy:      copyHelper,
		dispose:   dispose,
		signature: &s.signature[0],
	}
	return s
}

// signature returns the Objective-C type encoding of a block of type typ.
func signature(typ reflect.Type) string {
	blockType := reflect.TypeOf(objc.Block(0))
	if typ.Kind() != reflect.Func || typ.NumIn() == 0 || typ.In(0) != blockType || typ.NumOut() > 1 {
		panic(fmt.Sprintf("objcblock: %v is not a block function", typ))
	}
	enc := func(t reflect.Type) string {
		switch {
		case t == blockType:
			return "@?"
		case t == reflect.TypeOf(objc.ID(0)):
			return "@"
		}
		switch t.Kind() {
		case reflect.Bool:
			return "B"
		case reflect.Int, reflect.Int64:
			return "q"
		case reflect.Uint, reflect.Uint64, reflect.Uintptr:
			return "Q"
		}
		panic(fmt.Sprintf("objcblock: unsupported type %v", t))
	}
	out := "v"
	if typ.NumOut() == 1 {
		out = enc(typ.Out(0))
	}
	for i := 0; i < typ.NumIn(); i++ {
		out += enc(typ.In(i))
	}
	return out
}
