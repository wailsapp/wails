//go:build linux

// Package windowpolicy configures native presentation without changing UI layout.
package windowpolicy

import (
	"fmt"
	"os"
	"reflect"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
)

type xcbAPI struct {
	Connect         func(*byte, *int32) uintptr                                         `symbol:"xcb_connect"`
	Disconnect      func(uintptr)                                                       `symbol:"xcb_disconnect"`
	ConnectionError func(uintptr) int32                                                 `symbol:"xcb_connection_has_error"`
	Setup           func(uintptr) unsafe.Pointer                                        `symbol:"xcb_get_setup"`
	InternAtom      func(uintptr, uint8, uint16, string) uint32                         `symbol:"xcb_intern_atom"`
	AtomReply       func(uintptr, uint32, *unsafe.Pointer) unsafe.Pointer               `symbol:"xcb_intern_atom_reply"`
	GetProperty     func(uintptr, uint8, uint32, uint32, uint32, uint32, uint32) uint32 `symbol:"xcb_get_property"`
	PropertyReply   func(uintptr, uint32, *unsafe.Pointer) unsafe.Pointer               `symbol:"xcb_get_property_reply"`
	PropertyValue   func(unsafe.Pointer) unsafe.Pointer                                 `symbol:"xcb_get_property_value"`
	PropertyLength  func(unsafe.Pointer) int32                                          `symbol:"xcb_get_property_value_length"`
	QueryTree       func(uintptr, uint32) uint32                                        `symbol:"xcb_query_tree"`
	TreeReply       func(uintptr, uint32, *unsafe.Pointer) unsafe.Pointer               `symbol:"xcb_query_tree_reply"`
	TreeChildren    func(unsafe.Pointer) unsafe.Pointer                                 `symbol:"xcb_query_tree_children"`
	TreeLength      func(unsafe.Pointer) int32                                          `symbol:"xcb_query_tree_children_length"`
	ChangeAttrs     func(uintptr, uint32, uint32, *uint32) uint32                       `symbol:"xcb_change_window_attributes_checked"`
	RequestCheck    func(uintptr, uint32) unsafe.Pointer                                `symbol:"xcb_request_check"`
	Free            func(unsafe.Pointer)                                                `symbol:"free"`
}

var native struct {
	sync.Once
	api xcbAPI
	err error
}

func loadXCB() (*xcbAPI, error) {
	native.Do(func() {
		h, err := purego.Dlopen("libxcb.so.1", purego.RTLD_NOW|purego.RTLD_LOCAL)
		if err != nil {
			native.err = err
			return
		}
		v := reflect.ValueOf(&native.api).Elem()
		for i := 0; i < v.NumField(); i++ {
			address, err := purego.Dlsym(h, v.Type().Field(i).Tag.Get("symbol"))
			if err != nil {
				native.err = err
				return
			}
			purego.RegisterFunc(v.Field(i).Addr().Interface(), address)
		}
	})
	return &native.api, native.err
}

type connection struct {
	api    *xcbAPI
	handle uintptr
	root   uint32
}

func connect() (*connection, error) {
	a, err := loadXCB()
	if err != nil {
		return nil, err
	}
	var screen int32
	c := &connection{api: a, handle: a.Connect(nil, &screen)}
	if code := a.ConnectionError(c.handle); code != 0 {
		a.Disconnect(c.handle)
		return nil, fmt.Errorf("XCB connection error %d", code)
	}
	setup := a.Setup(c.handle)
	// xcb_setup_t is 40 bytes; vendor text is padded to four bytes and each
	// pixmap format takes eight. Screen/depth/visual sizes follow xproto.h.
	header := unsafe.Slice((*byte)(setup), 40)
	if screen < 0 || int(screen) >= int(header[28]) {
		a.Disconnect(c.handle)
		return nil, fmt.Errorf("invalid XCB screen")
	}
	vendor := *(*uint16)(unsafe.Add(setup, 24))
	position := unsafe.Add(setup, 40+int((uint32(vendor)+3)&^3)+int(header[29])*8)
	for i := int32(0); i < screen; i++ {
		depths := *(*uint8)(unsafe.Add(position, 39))
		position = unsafe.Add(position, 40)
		for j := uint8(0); j < depths; j++ {
			visuals := *(*uint16)(unsafe.Add(position, 2))
			position = unsafe.Add(position, 8+int(visuals)*24)
		}
	}
	c.root = *(*uint32)(position)
	return c, nil
}

func (c *connection) reply(cookie uint32, receive func(uintptr, uint32, *unsafe.Pointer) unsafe.Pointer) unsafe.Pointer {
	var problem unsafe.Pointer
	reply := receive(c.handle, cookie, &problem)
	if problem != nil {
		c.api.Free(problem)
	}
	return reply
}

func (c *connection) atom(name string) uint32 {
	reply := c.reply(c.api.InternAtom(c.handle, 1, uint16(len(name)), name), c.api.AtomReply)
	if reply == nil {
		return 0
	}
	defer c.api.Free(reply)
	return *(*uint32)(unsafe.Add(reply, 8))
}

func (c *connection) property(window, atom, kind uint32) []uint32 {
	if atom == 0 {
		return nil
	}
	reply := c.reply(c.api.GetProperty(c.handle, 0, window, atom, kind, 0, 4096), c.api.PropertyReply)
	if reply == nil {
		return nil
	}
	defer c.api.Free(reply)
	format := *(*uint8)(unsafe.Add(reply, 1))
	actual := *(*uint32)(unsafe.Add(reply, 8))
	length := c.api.PropertyLength(reply)
	if format != 32 || actual != kind || length < 0 || length > 4096*4 || length%4 != 0 {
		return nil
	}
	return append([]uint32(nil), unsafe.Slice((*uint32)(c.api.PropertyValue(reply)), int(length)/4)...)
}

func (c *connection) children(window uint32) []uint32 {
	reply := c.reply(c.api.QueryTree(c.handle, window), c.api.TreeReply)
	if reply == nil {
		return nil
	}
	defer c.api.Free(reply)
	count := c.api.TreeLength(reply)
	if count < 0 || count > 65535 {
		return nil
	}
	return append([]uint32(nil), unsafe.Slice((*uint32)(c.api.TreeChildren(reply)), int(count))...)
}

func (c *connection) anchor(window uint32) error {
	gravity := uint32(1)                                           // NorthWestGravity, preserving the upper-left pixels.
	request := c.api.ChangeAttrs(c.handle, window, 1<<4, &gravity) // CWBitGravity.
	if problem := c.api.RequestCheck(c.handle, request); problem != nil {
		code := *(*uint8)(unsafe.Add(problem, 1))
		c.api.Free(problem)
		return fmt.Errorf("anchoring X11 window: protocol error %d", code)
	}
	return nil
}

// AnchorTopLeft preserves the client pixels from the top-left during X11
// resizing. OpenGL's stale buffers otherwise jump from the bottom edge before
// the new frame arrives. Only windows owned by pid are changed. Call again if
// no window has been created yet. XCB checked requests tolerate disappearing
// foreign windows without replacing GLFW's process-wide Xlib error handler.
func AnchorTopLeft(pid int) (bool, error) {
	if os.Getenv("DISPLAY") == "" {
		return true, nil
	}
	c, err := connect()
	if err != nil {
		return false, err
	}
	defer c.api.Disconnect(c.handle)
	pidAtom := c.atom("_NET_WM_PID")
	windows := c.property(c.root, c.atom("_NET_CLIENT_LIST"), 33) // XA_WINDOW.
	windows = append(windows, c.children(c.root)...)
	found := false
	seen := make(map[uint32]bool)
	for _, window := range windows {
		if seen[window] {
			continue
		}
		seen[window] = true
		owner := c.property(window, pidAtom, 6) // XA_CARDINAL.
		if len(owner) != 1 || owner[0] != uint32(pid) {
			continue
		}
		if err := c.anchor(window); err != nil {
			return found, err
		}
		found = true
	}
	return found, nil
}
