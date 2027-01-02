//go:build windows

package w32

import (
	"sync"
	"sync/atomic"
	"syscall"

	"golang.org/x/sys/windows"
)

// lazyDLL is a zero-init, system32-pinned lazy Windows DLL loader.
// Unlike syscall.NewLazyDLL, struct literals emit no package init() code or
// startup heap allocations, allowing the linker to DCE unused procs.
type lazyDLL struct {
	name   string
	mu     sync.Mutex
	handle atomic.Uintptr
	err    error
}

func (d *lazyDLL) load() (windows.Handle, error) {
	if h := d.handle.Load(); h != 0 {
		return windows.Handle(h), nil
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	if h := d.handle.Load(); h != 0 {
		return windows.Handle(h), nil
	}
	if d.err != nil {
		return 0, d.err
	}
	h, err := windows.LoadLibraryEx(d.name, 0, windows.LOAD_LIBRARY_SEARCH_SYSTEM32)
	if err != nil {
		d.err = err
		return 0, err
	}
	d.handle.Store(uintptr(h))
	return h, nil
}

func (d *lazyDLL) NewProc(name string) *lazyProc {
	return &lazyProc{dll: d, name: name}
}

type lazyProc struct {
	dll  *lazyDLL
	name string
	mu   sync.Mutex
	addr atomic.Uintptr
	err  error
}

func (p *lazyProc) Find() error {
	if p.addr.Load() != 0 {
		return nil
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.addr.Load() != 0 {
		return nil
	}
	if p.err != nil {
		return p.err
	}
	h, err := p.dll.load()
	if err != nil {
		p.err = err
		return err
	}
	addr, err := windows.GetProcAddress(h, p.name)
	if err != nil {
		p.err = err
		return err
	}
	p.addr.Store(addr)
	return nil
}

func (p *lazyProc) Addr() uintptr {
	if a := p.addr.Load(); a != 0 {
		return a
	}
	if err := p.Find(); err != nil {
		panic(err)
	}
	return p.addr.Load()
}

func (p *lazyProc) Call(a ...uintptr) (r1, r2 uintptr, lastErr error) {
	r1, r2, errno := syscall.SyscallN(p.Addr(), a...)
	return r1, r2, errno
}
