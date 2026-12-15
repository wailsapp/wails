// Package jpx implements a pure Go JPEG 2000 decoder for the FluidUI PDF
// reader. It supports raw codestreams (.j2k/.j2c) and JP2 containers, both the
// reversible 5/3 and irreversible 9/7 wavelet transforms, and common component
// color transforms.
//
// The package is intentionally decode-only. Encoding, rate allocation and
// packet writing are not part of this in-repository implementation.
package jpx
