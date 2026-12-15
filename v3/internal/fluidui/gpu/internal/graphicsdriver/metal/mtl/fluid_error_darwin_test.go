// Maintained by fluidui's Ebitengine preparation script.
//go:build darwin

package mtl

import (
	"errors"
	"fmt"
	"runtime"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/ebitengine/purego/objc"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/internal/cocoa"
)

var errorSnapshotClassID atomic.Uint64

func TestCommandBufferErrorSnapshotOwnsNativeMetadata(t *testing.T) {
	const domain = "FluidUI.test.échec"
	const description = "Benign NSError: 日本語 — completed test"
	const code = -917
	snapshot := nativeCommandBufferErrorSnapshot(t, domain, code, description)
	// The native error, carrier, strings and outer pool are already destroyed.
	runtime.GC()
	var detail *CommandBufferError
	if !errors.As(fmt.Errorf("renderer: %w", snapshot), &detail) {
		t.Fatalf("snapshot lost its typed metadata: %T", snapshot)
	}
	if detail.Domain != domain || detail.Code != code || detail.Description != description {
		t.Fatalf("snapshot after native release = %+v", detail)
	}
	for _, want := range []string{domain, "-917", description} {
		if !strings.Contains(snapshot.Error(), want) {
			t.Errorf("error text omitted %q: %s", want, snapshot)
		}
	}
}

func nativeCommandBufferErrorSnapshot(t *testing.T, domain string, code int64, description string) error {
	t.Helper()
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	pool := cocoa.NSAutoreleasePool_new()
	defer pool.Release()
	if err := (CommandBuffer{}).Error(); err != nil {
		t.Fatalf("zero command buffer error = %v", err)
	}
	var nativeError objc.ID
	class, err := objc.RegisterClass(
		fmt.Sprintf("ErrorSnapshot%v", errorSnapshotClassID.Add(1)),
		objc.GetClass("NSObject"), nil, nil,
		[]objc.MethodDef{{Cmd: sel_commandBufferError, Fn: func(objc.ID, objc.SEL) objc.ID { return nativeError }}},
	)
	if err != nil {
		t.Fatal(err)
	}
	carrier := objc.ID(class).Send(sel_new)
	defer carrier.Send(sel_release)
	cb := CommandBuffer{commandBuffer: carrier}
	if err := cb.Error(); err != nil {
		t.Fatalf("nil NSError returned a typed nonnil error: %v", err)
	}
	text := cocoa.NSString_alloc().InitWithUTF8String(domain)
	defer text.Send(sel_release)
	message := cocoa.NSString_alloc().InitWithUTF8String(description)
	defer message.Send(sel_release)
	key := cocoa.NSString_alloc().InitWithUTF8String("NSLocalizedDescription")
	defer key.Send(sel_release)
	info := objc.ID(objc.GetClass("NSDictionary")).Send(objc.RegisterName("dictionaryWithObject:forKey:"), message.ID, key.ID)
	nativeError = objc.ID(objc.GetClass("NSError")).Send(objc.RegisterName("alloc"))
	nativeError = nativeError.Send(objc.RegisterName("initWithDomain:code:userInfo:"), text.ID, code, info)
	defer nativeError.Send(sel_release)
	snapshot := cb.Error()
	if snapshot == nil {
		t.Fatal("benign native NSError was not captured")
	}
	return snapshot
}
