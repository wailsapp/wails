package syntaxscan

import (
	"syscall"
	"testing"
	"unsafe"
)

func TestIndexAnyDoesNotReadPastPage(t *testing.T) {
	testScannerGuardPage(t, IndexAny)
}

func testScannerGuardPage(t *testing.T, scan func(string, byte, byte, byte) int) {
	t.Helper()
	page := syscall.Getpagesize()
	memory, err := syscall.Mmap(-1, 0, page*2, syscall.PROT_READ|syscall.PROT_WRITE, syscall.MAP_PRIVATE|syscall.MAP_ANON)
	if err != nil {
		t.Fatal(err)
	}
	defer syscall.Munmap(memory)
	for i := 0; i < page; i++ {
		memory[i] = 'x'
	}
	if err = syscall.Mprotect(memory[page:], syscall.PROT_NONE); err != nil {
		t.Fatal(err)
	}
	for length := 0; length < 96; length++ {
		s := unsafe.String(&memory[page-length], length)
		if got := scan(s, '"', '\\', '\n'); got != length {
			t.Fatalf("length %d: %d", length, got)
		}
	}
}
