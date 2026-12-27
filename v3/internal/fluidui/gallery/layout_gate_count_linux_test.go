//go:build linux

package gallery

import (
	"encoding/binary"
	"errors"
	"fmt"
	"unsafe"

	"golang.org/x/sys/unix"
)

// threadInstructions counts the user-space instructions run retires on the
// calling thread, from perf_event_open. Counting user space only is allowed
// at perf_event_paranoid 2, the usual desktop default; containers and most
// CI runners refuse it, and the gate then skips. A count the kernel scaled
// because another profiler shared the counter for part of run is refused:
// the gate keeps a row's least count, and a partial one would look faster.
func threadInstructions(run func()) (uint64, error) {
	attr := unix.PerfEventAttr{
		Type:        unix.PERF_TYPE_HARDWARE,
		Config:      unix.PERF_COUNT_HW_INSTRUCTIONS,
		Read_format: unix.PERF_FORMAT_TOTAL_TIME_ENABLED | unix.PERF_FORMAT_TOTAL_TIME_RUNNING,
		Bits:        unix.PerfBitExcludeKernel | unix.PerfBitExcludeHv,
	}
	attr.Size = uint32(unsafe.Sizeof(attr))
	fd, err := unix.PerfEventOpen(&attr, 0, -1, -1, unix.PERF_FLAG_FD_CLOEXEC)
	if err != nil {
		return 0, err
	}
	defer unix.Close(fd)
	buf := make([]byte, 24)
	read := func() (value, enabled, running uint64, err error) {
		if n, err := unix.Read(fd, buf); err != nil || n != len(buf) {
			return 0, 0, 0, fmt.Errorf("reading the instruction counter: %d bytes, %v", n, err)
		}
		return binary.NativeEndian.Uint64(buf), binary.NativeEndian.Uint64(buf[8:]), binary.NativeEndian.Uint64(buf[16:]), nil
	}
	start, startEnabled, startRunning, err := read()
	if err != nil {
		return 0, err
	}
	run()
	end, endEnabled, endRunning, err := read()
	if err != nil {
		return 0, err
	}
	if endEnabled-startEnabled != endRunning-startRunning {
		return 0, errors.New("the instruction counter was shared with another profiler; count again when it is not")
	}
	return end - start, nil
}
