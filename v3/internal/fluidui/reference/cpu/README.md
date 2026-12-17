# CPU reference tools

These commands preserve CPU rasterisation for explicit visual comparisons. Application commands under `cmd/` use the GPU renderer; these reference images do not validate GPU output.

Run from the repository root:

```bash
CGO_ENABLED=0 go run ./reference/cpu/render -backend skia -png artifacts/reference-skia.png
CGO_ENABLED=0 go run ./reference/cpu/render -backend cairo -png artifacts/reference-cairo.png
CGO_ENABLED=0 go run ./reference/cpu/motion-render -paused -time 2 -shape wails -png artifacts/reference-motion.png
CGO_ENABLED=0 go run ./reference/cpu/skia-probe
```

Skia references require the optional native library from `scripts/build-fontations.py`; Cairo references require the platform's Cairo/Pango dependencies. The `-skia-library` flag selects a different Skia library when needed. These tools do not create an Ebitengine window or read a GPU framebuffer.

`scripts/check-fidelity.py` builds `reference/cpu/render` for browser comparisons. `scripts/compare-native-frames.py` compares existing PNGs without launching either renderer. The motion reference preserves `-paused`, `-time`, theme, study, and viewport options so its initial state can match a GPU capture.

For GPU shader exports, use `cmd/render` or `cmd/motion-render` with explicit `-software`; `cmd/gallery -png` also requires `-software`. The export verifies the actual software graphics device before reading pixels. Hardware framebuffer readback is disabled. Software exports require a display connection, such as Xvfb on Linux, and measure shader output rather than hardware performance.

On Windows, `scripts/setup-windows.ps1 -ReferenceCPU` installs signed Cairo/Pango/Fontconfig/HarfBuzz packages under ignored `native/windows` and builds the pinned Skia/Fontations DLL. This requires MSYS2 with its UCRT64 GCC toolchain; `-MsysRoot` overrides `C:/msys64`. It does not update the MSYS2 installation. Package licences remain in `native/windows/ucrt64/share/licenses`. Native DLL discovery is bounded to the nearest module root, the executable directory and explicit `FLUIDUI_NATIVE_DIR` entries. Windows CPU Skia defaults to the `chromium-windows` DirectWrite profile.

On macOS, optional Cairo tests need `brew install cairo pango fontconfig`. CPU Skia requires Xcode Command Line Tools and `brew install harfbuzz libpng pkgconf rust`, followed by `python3 scripts/build-fontations.py`. The Mach-O library retains the compatibility name `native/skia/chromium/libskia.so`. Use `go run ./reference/cpu/render -profile chromium-macos` for the CoreText Chromium profile. Linux defaults to `chromium-linux`; the fidelity script chooses the host profile. These profile implementations and historical macOS results remain preserved.

On Linux, CPU Skia needs Python, Git, GCC/G++, Rust/Cargo and libpng/zlib development libraries. `python3 scripts/build-fontations.py` downloads pinned sources under ignored `native/skia`; HarfBuzz and libraries reported by `ldd` are runtime dependencies. `scripts/build-skia.sh` and `scripts/motion-wails-perf_test.go.txt` are older explicit reference experiments.

## Rendering profiles

The following measurements describe the previous CPU renderer and do not measure the new GPU backend.

Use `-cpu-profile artifacts/gallery.pprof -frames 600 -dark` to capture a ten-second flex gallery workload, then inspect it with `go tool pprof`. The demo reports draw count as well as requested updates. Scrollbar transparency layers are bounded to their thumbs, and opaque card backgrounds use direct painting instead of copying a card-sized opacity layer. The earlier 11-card gallery recorded 583 draws across 600 requested updates on the local 772×636 Linux desktop: 10.62 seconds elapsed, 8.11 seconds user CPU and 0.75 seconds system CPU. This is a rendering-throughput snapshot for that workload; the gallery now has 12 cards, and window-drag latency still needs user confirmation.

The recorded resize benchmark used the 11-card gallery with 120 changing sizes at simulated 120Hz followed by 20 settled ticks, with the same dark gallery, CPU rasterisation and pixel copy in both paths. Across three runs, median processing time fell from 3.562s to 0.507s; renderer rebuilds fell from 120 to 10 and repaints from 140 to 26. Go allocation traffic fell from about 870.6MB to 109.4MB per burst. This measures CPU work, not compositor or mouse-to-screen latency. Reproduce with `CGO_ENABLED=0 go test -buildvcs=false ./stage -run '^$' -bench BenchmarkResizeBurst -benchtime=1x -count=3`.

A separate native run of the 11-card gallery moved its own 772×636 window 42 times with vsync enabled. Movement caching reduced CPU rasterisations from 112 to 43 while GPU presentation continued (112 versus 111 Draw calls). Process CPU time fell from 2.005s to 1.104s, while the paced run lasted about 2.6s in both cases. No renderer rebuilds occurred. This confirms that position-only movement reuses the presented texture; it does not measure physical title-bar drag latency or compositor smoothness. Captures and profiles are in the local `artifacts/move-position-before.*` and `artifacts/move-position-after.*` files.

The follow-up visual readback check on 2026-10-04 did not complete. NVIDIA kernel faults affected another desktop process and the older gallery before that probe started, followed by compositor resets and a GPU watchdog timeout. This establishes timing, not the underlying cause. Native testing stopped, and the demo was not relaunched. The movement measurements above completed before these faults; visual anchoring and physical drag responsiveness of the new build remain unverified. The local `artifacts/move-initial-fault-timeline.log` and `artifacts/move-heading-probe.log` preserve the failure evidence.
