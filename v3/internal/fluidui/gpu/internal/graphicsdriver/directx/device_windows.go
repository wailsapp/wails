// This file is installed by fluidui's pinned Ebitengine preparation script.
package directx

import (
	"fmt"
	"runtime"
	"syscall"
	"unsafe"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/internal/graphicsdevice"
	"golang.org/x/sys/windows"
)

// deviceDescription upgrades the adapter returned by the actual D3D11 device.
// Enumerating the default display adapter would not identify the rendering device.
func (i *_IDXGIAdapter) deviceDescription() (*_DXGI_ADAPTER_DESC1, error) {
	var adapter *_IDXGIAdapter1
	riid := &_IID_IDXGIAdapter1
	r, _, _ := syscall.Syscall6(i.vtbl.QueryInterface, 3,
		uintptr(unsafe.Pointer(i)), uintptr(unsafe.Pointer(riid)),
		uintptr(unsafe.Pointer(&adapter)), 0, 0, 0)
	runtime.KeepAlive(riid)
	if uint32(r) != uint32(windows.S_OK) {
		return nil, fmt.Errorf("directx: querying actual device's IDXGIAdapter1 failed: %w", handleError(windows.Handle(uint32(r))))
	}
	defer adapter.Release()
	return adapter.GetDesc1()
}

func publishDeviceDescription(desc *_DXGI_ADAPTER_DESC1, api string, warp bool) {
	graphicsdevice.Set(graphicsdevice.Info{
		API:         api,
		Description: windows.UTF16ToString(desc.Description[:]),
		VendorID:    desc.VendorId,
		DeviceID:    desc.DeviceId,
		Software: warp || desc.Flags&_DXGI_ADAPTER_FLAG_SOFTWARE != 0 ||
			(desc.VendorId == 0x1414 && desc.DeviceId == 0x008c),
		Known: true,
	})
}
