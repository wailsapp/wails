//go:build linux

package media

import (
	"fmt"
	"structs"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
)

type gstValue struct {
	_    structs.HostLayout
	Type uintptr
	Data [2]uint64
}
type gstError struct {
	_       structs.HostLayout
	Domain  uint32
	Code    int32
	Message *byte
}

type gstAPI struct {
	init           func(uintptr, uintptr, **gstError) int32
	make           func(string, uintptr) uintptr
	refSink        func(uintptr) uintptr
	unref          func(uintptr)
	setState       func(uintptr, int32) int32
	getState       func(uintptr, *int32, *int32, uint64) int32
	bus            func(uintptr) uintptr
	popError       func(uintptr, uint32) uintptr
	parseError     func(uintptr, **gstError, *uintptr)
	messageUnref   func(uintptr)
	errorFree      func(*gstError)
	free           func(uintptr)
	queryPosition  func(uintptr, int32, *int64) int32
	queryDuration  func(uintptr, int32, *int64) int32
	seekRate       func(uintptr, float64, int32, uint32, int32, int64, int32, int64) int32
	capsFromString func(string) uintptr
	capsUnref      func(uintptr)
	setCaps        func(uintptr, uintptr)
	maxBuffers     func(uintptr, uint32)
	drop           func(uintptr, int32)
	waitEOS        func(uintptr, int32)
	pull           func(uintptr, uint64) uintptr
	preroll        func(uintptr, uint64) uintptr
	eos            func(uintptr) int32
	sampleBuffer   func(uintptr) uintptr
	sampleCaps     func(uintptr) uintptr
	sampleUnref    func(uintptr)
	structure      func(uintptr, uint32) uintptr
	getInt         func(uintptr, string, *int32) int32
	bufferSize     func(uintptr) uintptr
	extract        func(uintptr, uintptr, unsafe.Pointer, uintptr) uintptr
	valueInit      func(*gstValue, uintptr) uintptr
	valueUnset     func(*gstValue)
	valueString    func(*gstValue, string)
	valueObject    func(*gstValue, uintptr)
	valueDouble    func(*gstValue, float64)
	valueBool      func(*gstValue, int32)
	setProperty    func(uintptr, string, *gstValue)
}

type gstSymbol struct {
	name string
	fn   any
}

var loadGStreamer = sync.OnceValues(func() (*gstAPI, error) {
	a := &gstAPI{}
	groups := []struct {
		name    string
		entries []gstSymbol
	}{
		{"libgstreamer-1.0.so.0", []gstSymbol{
			{"gst_init_check", &a.init}, {"gst_element_factory_make", &a.make}, {"gst_object_ref_sink", &a.refSink}, {"gst_object_unref", &a.unref},
			{"gst_element_set_state", &a.setState}, {"gst_element_get_state", &a.getState}, {"gst_element_get_bus", &a.bus}, {"gst_bus_pop_filtered", &a.popError},
			{"gst_message_parse_error", &a.parseError}, {"gst_message_unref", &a.messageUnref}, {"gst_element_query_position", &a.queryPosition}, {"gst_element_query_duration", &a.queryDuration}, {"gst_element_seek", &a.seekRate},
			{"gst_caps_from_string", &a.capsFromString}, {"gst_caps_unref", &a.capsUnref}, {"gst_sample_get_buffer", &a.sampleBuffer}, {"gst_sample_get_caps", &a.sampleCaps}, {"gst_sample_unref", &a.sampleUnref},
			{"gst_caps_get_structure", &a.structure}, {"gst_structure_get_int", &a.getInt}, {"gst_buffer_get_size", &a.bufferSize}, {"gst_buffer_extract", &a.extract},
		}},
		{"libgstapp-1.0.so.0", []gstSymbol{
			{"gst_app_sink_set_caps", &a.setCaps}, {"gst_app_sink_set_max_buffers", &a.maxBuffers}, {"gst_app_sink_set_drop", &a.drop}, {"gst_app_sink_set_wait_on_eos", &a.waitEOS},
			{"gst_app_sink_try_pull_sample", &a.pull}, {"gst_app_sink_try_pull_preroll", &a.preroll}, {"gst_app_sink_is_eos", &a.eos},
		}},
		{"libgobject-2.0.so.0", []gstSymbol{
			{"g_value_init", &a.valueInit}, {"g_value_unset", &a.valueUnset}, {"g_value_set_string", &a.valueString}, {"g_value_set_object", &a.valueObject},
			{"g_value_set_double", &a.valueDouble}, {"g_value_set_boolean", &a.valueBool}, {"g_object_set_property", &a.setProperty},
		}},
		{"libglib-2.0.so.0", []gstSymbol{{"g_error_free", &a.errorFree}, {"g_free", &a.free}}},
	}
	for _, g := range groups {
		lib, err := purego.Dlopen(g.name, purego.RTLD_NOW|purego.RTLD_GLOBAL)
		if err != nil {
			return nil, fmt.Errorf("GStreamer video requires %s: %w", g.name, err)
		}
		for _, e := range g.entries {
			addr, err := purego.Dlsym(lib, e.name)
			if err != nil {
				return nil, err
			}
			purego.RegisterFunc(e.fn, addr)
		}
	}
	var errPointer *gstError
	if a.init(0, 0, &errPointer) == 0 {
		if errPointer != nil {
			a.errorFree(errPointer)
		}
		return nil, fmt.Errorf("GStreamer initialisation failed")
	}
	return a, nil // The native libraries remain loaded for the process lifetime.
})

func (a *gstAPI) property(object uintptr, name string, kind uintptr, set func(*gstValue)) {
	var value gstValue
	a.valueInit(&value, kind)
	defer a.valueUnset(&value)
	set(&value)
	a.setProperty(object, name, &value)
}

func (a *gstAPI) failure(bus uintptr) error {
	message := a.popError(bus, 2) // GST_MESSAGE_ERROR; other bus notifications are not needed by this polling host.
	if message == 0 {
		return nil
	}
	defer a.messageUnref(message)
	var native *gstError
	var debug uintptr
	a.parseError(message, &native, &debug)
	if debug != 0 {
		a.free(debug)
	}
	if native == nil {
		return fmt.Errorf("GStreamer playback failed")
	}
	defer a.errorFree(native)
	var text []byte
	if native.Message != nil {
		for i := uintptr(0); i < 4096; i++ {
			b := *(*byte)(unsafe.Add(unsafe.Pointer(native.Message), i))
			if b == 0 {
				break
			}
			text = append(text, b)
		}
	}
	return fmt.Errorf("GStreamer: %s", text)
}
