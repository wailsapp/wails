# Direct3D window shaders

The DXBC files here are generated from FluidUI's window shaders and the
graphics engine's clear and filter shaders. Each filename includes the target
profile, entry point, compiler flags and SHA-256 of the generated HLSL.
Any source change uses the normal compiler until the bytecode is regenerated.

Run `go generate .` in the parent directory on Windows with the system
D3DCompiler installed, then run `go test .`. Commit the updated DXBC files
with shader changes. The generator removes obsolete DXBC files in this
directory.
