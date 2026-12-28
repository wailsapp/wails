// Package objcblock creates Objective-C blocks backed by Go functions, for the
// purego macOS backend and FluidUI's purego code on macOS and iOS.
//
// Use New instead of purego's objc.NewBlock. NewBlock keeps the block template on
// the goroutine stack and passes its address to _Block_copy as an integer, so
// when the stack moves during that call the runtime copies whatever now occupies
// the old memory. The process then faults, at once or when the block runs
// (purego v0.11.3 and earlier).
package objcblock
