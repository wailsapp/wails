# Cross-Platform Testing Guide for Wails v3

This document describes the comprehensive cross-platform testing system for Wails v3 examples, supporting Mac, Linux, and Windows compilation.

## Overview

The testing system ensures all Wails v3 examples build successfully across all supported platforms:
- **macOS (Darwin)** - Native compilation
- **Windows** - Cross-compilation from any platform
- **Linux** - Multi-architecture Docker compilation (ARM64 + x86_64)

## Test Directory Structure

The testing infrastructure is organized in a dedicated test directory:

```bash
v3/
├── test/
│   └── docker/
│       ├── Dockerfile.linux-arm64    # ARM64 native compilation
│       └── Dockerfile.linux-x86_64   # x86_64 native compilation
├── Taskfile.yaml                     # Build task definitions
└── TESTING.md                        # This documentation
```

**Benefits of the organized structure:**
- **Separation of Concerns**: Testing files are isolated from application code
- **Clear Organization**: All Docker-related files in one location
- **Easier Maintenance**: Centralized testing infrastructure
- **Better Git Management**: Clean separation for .gitignore patterns

## Available Commands

### Linux purego parity and binding generation

The purego backend is opt-in with the `purego` tag (experimental). Both
GTK4/WebKitGTK 6.0 and the `gtk3` variant build with `CGO_ENABLED=0`, including
Linux arm64 cross-compilation. Without the tag, `CGO_ENABLED=1` builds the cgo
reference backend.

From `v3/`, with the GTK/WebKit runtime libraries installed:

```bash
CGO_ENABLED=0 go test -tags purego ./internal/assetserver/webview ./pkg/application ./internal/puregogen
CGO_ENABLED=0 go test -tags purego,gtk3 ./internal/assetserver/webview ./pkg/application
CGO_ENABLED=0 GOARCH=arm64 go build -tags purego ./cmd/wails3 ./pkg/application
CGO_ENABLED=0 GOARCH=arm64 go build -tags purego,gtk3 ./cmd/wails3 ./pkg/application
CGO_ENABLED=0 go build -tags purego -o /tmp/wails-parity ./tests/purego
xvfb-run -a dbus-run-session -- /tmp/wails-parity
```

The native probe exercises asset serving, binary POSTs, the JavaScript-to-Go
bridge, request cancellation, clipboard transfer, zoom, menus, screen lookup,
and window visibility. Set `WAILS_TEST_DIALOGS=1` inside an isolated X server
with `xdotool` installed to test message-dialog callbacks and file-dialog
cancellation. Run it with `purego,gtk3`, and with
`CGO_ENABLED=1` and no tag (or `gtk3`) for the cgo reference, as well. Tests that synthesize X11 shortcuts need
an isolated X server and `xdotool`; a Wayland session's Xwayland server may not
deliver synthetic global shortcuts.

Regeneration needs Clang, pkg-config, a C compiler, and both sets of development
headers. Application builds use the checked-in output:

```bash
go run ./internal/puregogen -manifest internal/puregogen/gtk4.json -out pkg/application/linux_purego_generated.go
go run ./internal/puregogen -cgo-manifest internal/puregogen/gtk3.json
```

Add `-check` to either command to detect drift. GTK4 signatures come from Clang's
header AST; the manifest selects symbols, libraries, optional symbols, and string
conversions. GTK3 generation uses `go tool cgo` only to extract ABI declarations
and rewrites the reference Go source. Its output imports neither `C` nor
`runtime/cgo`. Custom C helpers have explicit Go implementations; adding a new
helper requires porting and testing its behavior. Integer handles and callback
data must remain integers so the garbage collector cannot mistake them for
pointers. Native pointer arguments need typed pointers or generated wrappers
that keep Go memory alive throughout the foreign call.

The generated layouts target Linux amd64 and arm64 (LP64). CI checks both
architectures compile, compares the native probe with the CGo reference on X11,
and runs purego under headless Weston. These checks do not replace testing on
physical ARM64 systems, desktop portals, multiple monitors, and GPU drivers.

The GTK3 probe currently reproduces the reference backend's submenu-rebuild
warnings ([#6231](https://github.com/wailsapp/wails/issues/6231)). A newly created
menu must also be initialized before calling `SetMenu`
([#6232](https://github.com/wailsapp/wails/issues/6232)). Keep these existing
behaviors separate from migration regressions when comparing logs.

Implementation lineage: [#2388](https://github.com/wailsapp/wails/issues/2388) and
[#5715](https://github.com/wailsapp/wails/pull/5715).

### E2E input probe (Linux, macOS, Windows)

`tests/purego/e2e` drives a real Wails app with real operating-system input
(XTEST on X11, posted NSEvents on macOS, `SendInput` on Windows): key
bindings, menu accelerators (checkbox, radio, disabled and re-bound items),
keyboard menu navigation, context menus, typed text, Edit-menu shortcuts,
window focus and close events, Go-to-JavaScript events, message dialogs and
the open and save dialogs. It also drives the app the other ways apps are
driven: the role menus' own shortcuts, menus changed at run time, the Go
window API, the page calling the JavaScript runtime (window methods, events,
clipboard, screens, bound calls with cancellation, streams and dialogs), a
second copy handing over to the first, and on Linux the tray icon, with the
probe playing the desktop panel on the session bus. It builds with either
backend, so it also checks cgo and purego behave the same. The `E2E input probe (v3)` workflow
(`.github/workflows/e2e-v3.yml`) runs it on every platform; the Linux lanes
are listed in `tests/purego/e2e/lanes.json` and cover Fedora, Debian 12 (the
GTK4 floor), Debian 13, Ubuntu 22.04 (the GTK3 floor) and 24.04 (amd64 and
arm64), Arch and openSUSE, plus HiDPI scaling, German, French and Russian
keyboard layouts, Num Lock and Caps Lock, a window manager, and the
accessibility bus. Pull requests run a subset; the nightly run takes them all.

Never run it on your own desktop session: it takes over the keyboard and
pointer. Run it in a VM, a container or CI:

```bash
# Linux, one lane (see run-linux.sh for the list); as root in a container,
# tests/purego/e2e/ci-deps.sh installs what it needs on Fedora, Debian/Ubuntu,
# Arch and openSUSE.
tests/purego/e2e/run-linux.sh default purego
tests/purego/e2e/run-linux.sh layout-de purego,gtk3
# macOS (purego or, without the tag, cgo)
go run -tags purego ./tests/purego/e2e
# Windows: generate the application manifest first (Common Controls 6)
go generate ./tests/purego/e2e && go run ./tests/purego/e2e
```

`E2E_SCENARIOS` and `E2E_SKIP` choose scenarios; build with `-cover` and set
`GOCOVERDIR` to measure what it exercises; set `E2E_EVIDENCE_DIR` to keep the
screenshots it takes of open menus and dialogs. Wayland is not covered: XTEST
does not reach native Wayland clients, and the parity probe covers Wayland
instead.

### 🚀 Complete Cross-Platform Testing
```bash
# Build all examples for ALL platforms (macOS + Windows + Linux)
task test:examples:all
```
**Total: 129 builds** (43 examples × 3 platforms) + CLI code testing

### All Examples (No DIR Parameter Needed)
```bash
# Current platform only (all 43 examples + CLI code)
task test:examples

# All examples for specific Linux architectures
task test:examples:linux:docker           # Auto-detect architecture
task test:examples:linux:docker:arm64     # ARM64 native
task test:examples:linux:docker:x86_64    # x86_64 native

# CLI code testing only
task test:cli
```

### Single Example Builds (Requires DIR=example)
```bash
# macOS/Darwin single example
task test:example:darwin DIR=badge

# Windows cross-compilation single example
task test:example:windows DIR=badge

# Linux native builds (on Linux systems)
task test:example:linux DIR=badge

# Linux Docker builds (multi-architecture)
task test:example:linux:docker DIR=badge          # Auto-detect architecture
task test:example:linux:docker:arm64 DIR=badge    # ARM64 native
task test:example:linux:docker:x86_64 DIR=badge   # x86_64 native
```

## Build Artifacts

All builds generate platform-specific binaries with clear naming:
- **macOS**: `testbuild-{example}-darwin`
- **Windows**: `testbuild-{example}-windows.exe` 
- **Linux**: `testbuild-{example}-linux`
- **Linux ARM64**: `testbuild-{example}-linux-arm64` (Docker)
- **Linux x86_64**: `testbuild-{example}-linux-x86_64` (Docker)

Example outputs:
```text
examples/badge/testbuild-badge-darwin
examples/badge/testbuild-badge-windows.exe
examples/badge/testbuild-badge-linux-arm64
examples/badge/testbuild-badge-linux-x86_64
```

## Validation Status

### ✅ **Wails v3.0.0 Testing**
- **Total Examples**: 43 examples fully tested
- **macOS**: ✅ All examples compile successfully (100%)
- **Windows**: ✅ All examples cross-compile successfully (100%)
- **Linux**: ✅ Multi-architecture Docker compilation (ARM64 + x86_64)
- **Build System**: Comprehensive Taskfile.yaml integration
- **Git Integration**: Complete .gitignore patterns for build artifacts
- **Total Build Capacity**: 129 cross-platform builds per test cycle

## Supported Examples

The system builds all 43 Wails v3 examples:
- badge, badge-custom, binding, build
- cancel-async, cancel-chaining, clipboard, contextmenus
- dev, dialogs, dialogs-basic, drag-n-drop
- environment, events, events-bug, file-association
- frameless, gin-example, gin-routing, gin-service
- hide-window, html-dnd-api, ignore-mouse, keybindings
- menu, notifications, panic-handling, plain
- raw-message, screen, services, show-macos-toolbar
- single-instance, systray-basic, systray-custom, systray-menu
- video, window, window-api, window-call
- window-menu, wml

**Test Coverage:**
- dev, events-bug, gin-example, gin-routing, gin-service
- html-dnd-api, notifications

## Platform Requirements

### macOS (Darwin)
- Go 1.23+
- Xcode Command Line Tools
- No additional dependencies required

**Environment Variables:**
```bash
CGO_LDFLAGS="-framework UniformTypeIdentifiers -mmacosx-version-min=10.13"
CGO_CFLAGS="-mmacosx-version-min=10.13"
```

### Windows (Cross-compilation)
- Go 1.23+
- No additional dependencies for cross-compilation

**Environment Variables:**
```bash
GOOS=windows
GOARCH=amd64
```

### Linux (Docker) - ✅ Multi-Architecture Support
Uses Ubuntu 24.04 base image with full GTK development environment:

**Current Status:** Complete multi-architecture Docker compilation system
- ✅ ARM64 native compilation (Ubuntu 24.04)
- ✅ x86_64 native compilation (Ubuntu 24.04) 
- ✅ Automatic architecture detection
- ✅ All dependencies install correctly (GTK + WebKit)
- ✅ Go 1.24 environment configured for each architecture
- ✅ Native compilation eliminates cross-compilation CGO issues

**Architecture Support:**
- **ARM64**: Native compilation using `Dockerfile.linux-arm64`
- **x86_64**: Native compilation using `Dockerfile.linux-x86_64` with `--platform=linux/amd64`
- **Auto-detect**: Taskfile automatically selects appropriate architecture

**Core Dependencies:**
- `build-essential` - GCC compiler toolchain (architecture-specific)
- `pkg-config` - Package configuration tool
- `libgtk-3-dev` - GTK+ 3.x development files
- `libwebkit2gtk-4.1-dev` - WebKit2GTK development files
- `git` - Version control (for go mod operations)
- `ca-certificates` - HTTPS support

**Docker Images:**
- `wails-v3-linux-arm64` - Ubuntu 24.04 ARM64 native compilation (built from `test/docker/Dockerfile.linux-arm64`)
- `wails-v3-linux-x86_64` - Ubuntu 24.04 x86_64 native compilation (built from `test/docker/Dockerfile.linux-x86_64`)
- `wails-v3-linux-fixed` - Legacy unified image (deprecated)

## Docker Configuration

### Multi-Architecture Build System

#### ARM64 Native Build Environment (`test/docker/Dockerfile.linux-arm64`)
```dockerfile
FROM ubuntu:24.04
# ARM64 native compilation environment
# Go 1.24.0 ARM64 binary (go1.24.0.linux-arm64.tar.gz)
# Native GCC toolchain for ARM64
# All GTK/WebKit dependencies for ARM64
# Build script: /build/build-linux-arm64.sh
# Output: testbuild-{example}-linux-arm64
```

#### x86_64 Native Build Environment (`test/docker/Dockerfile.linux-x86_64`)
```dockerfile
FROM --platform=linux/amd64 ubuntu:24.04
# x86_64 native compilation environment 
# Go 1.24.0 x86_64 binary (go1.24.0.linux-amd64.tar.gz)
# Native GCC toolchain for x86_64
# All GTK/WebKit dependencies for x86_64
# Build script: /build/build-linux-x86_64.sh
# Output: testbuild-{example}-linux-x86_64
```

### Available Docker Tasks

#### Architecture-Specific Tasks
```bash
# ARM64 builds
task test:example:linux:docker:arm64 DIR=badge
task test:examples:linux:docker:arm64

# x86_64 builds  
task test:example:linux:docker:x86_64 DIR=badge
task test:examples:linux:docker:x86_64
```

#### Auto-Detection Tasks (Recommended)
```bash
# Single example (auto-detects host architecture)
task test:example:linux:docker DIR=badge

# All examples (auto-detects host architecture)
task test:examples:linux:docker
```

## Implementation Details

### Regression Checks

#### 1. **Complete Example Coverage**
- **Before**: 35 examples tested
- **After**: 43 examples tested (100% coverage)
- **Added**: dev, events-bug, gin-example, gin-routing, gin-service, html-dnd-api, notifications

#### 2. **Go Module Resolution**
- **Issue**: Inconsistent replace directives across examples
- **Fix**: Standardized all examples to use `replace github.com/wailsapp/wails/v3 => ../..`
- **Examples Fixed**: gin-example, gin-routing, notifications

#### 3. **Frontend Asset Embedding**
- **Issue**: Some examples referenced missing `frontend/dist` directories
- **Fix**: Updated embed paths from `//go:embed all:frontend/dist` to `//go:embed all:frontend`
- **Examples Fixed**: file-association, notifications

#### 4. **Manager API Migration**
- **Issue**: Windows badge service using deprecated API
- **Fix**: Updated `app.CurrentWindow()` → `app.Windows.Current()`
- **Files Fixed**: pkg/services/badge/badge_windows.go

#### 5. **File Association Example**
- **Issue**: Undefined window variable
- **Fix**: Added proper window assignment from `app.Windows.NewWithOptions()`
- **Files Fixed**: examples/file-association/main.go

### Build Performance
- **macOS**: ~2-3 minutes for all 43 examples
- **Windows Cross-Compile**: ~2-3 minutes for all 43 examples
- **Linux Docker**: ~5-10 minutes for all 43 examples (includes image build)
- **Total Build Time**: ~10-15 minutes for complete cross-platform validation (129 builds)

## Usage Examples

### Single Example Testing (Requires DIR Parameter)
```bash
# Test the badge example on all platforms
task test:example:darwin DIR=badge              # macOS native
task test:example:windows DIR=badge             # Windows cross-compile
task test:example:linux:docker DIR=badge        # Linux Docker (auto-detect arch)
```

### All Examples Testing (No DIR Parameter)
```bash
# Test everything - all 43 examples, all platforms
task test:examples:all

# This runs:
# 1. All Darwin builds (43 examples)
# 2. All Windows cross-compilation (43 examples)  
# 3. All Linux Docker builds (43 examples, auto-architecture)

# Platform-specific all examples
task test:examples                           # Current platform (43 examples)
task test:examples:linux:docker:arm64       # ARM64 builds (43 examples)
task test:examples:linux:docker:x86_64      # x86_64 builds (43 examples)
```

### Continuous Integration
```bash
# For CI/CD pipelines
task test:examples:all       # Complete cross-platform (129 builds)
task test:examples           # Current platform only (43 builds)
```

## Build Process Details

### macOS Builds
1. Sets macOS-specific CGO flags for compatibility
2. Runs `go mod tidy` in each example directory
3. Compiles with `go build -o testbuild-{example}-darwin`
4. Links against UniformTypeIdentifiers framework

### Windows Cross-Compilation
1. Sets `GOOS=windows GOARCH=amd64` environment
2. Runs `go mod tidy` in each example directory  
3. Cross-compiles with `go build -o testbuild-{example}-windows.exe`
4. No CGO dependencies required (uses Windows APIs)

### Linux Docker Builds
1. **Auto-Detection**: Detects host architecture (ARM64 or x86_64)
2. **Image Selection**: Uses appropriate Ubuntu 24.04 image for target architecture
3. **Native Compilation**: Eliminates cross-compilation CGO issues
4. **Environment Setup**: Full GTK/WebKit development environment
5. **Build Process**: Runs `go mod tidy && go build` with native toolchain
6. **Output**: Architecture-specific binaries (`-linux-arm64` or `-linux-x86_64`)

## Troubleshooting

### Common Issues and Fixes

#### **Go Module Resolution Errors**
```bash
Error: replacement directory ../wails/v3 does not exist
```
**Solution**: All examples now use standardized `replace github.com/wailsapp/wails/v3 => ../..`

#### **Frontend Asset Embedding Errors**
```bash
Error: pattern frontend/dist: no matching files found
```
**Solution**: Updated to `//go:embed all:frontend` for examples without dist directories

#### **Manager API Errors**
```bash
Error: app.CurrentWindow undefined
```
**Solution**: Updated to use new manager pattern `app.Windows.Current()`

#### **Build Warnings**
Some examples may show compatibility warnings (e.g., notifications using macOS 10.14+ APIs with 10.13 target). These are non-blocking warnings that can be addressed separately.

### Performance Optimization

#### **Parallel Builds**
```bash
# The task system automatically runs builds in parallel where possible
task v3:test:examples:all    # Optimized for maximum throughput
```

#### **Selective Testing**
```bash
# Test specific examples to debug issues
task v3:test:example:darwin DIR=badge
task v3:test:example:windows DIR=contextmenus
```

### Performance Tips

**Parallel Builds:**
```bash
# Build multiple examples simultaneously
task v3:test:example:darwin DIR=badge &
task v3:test:example:darwin DIR=binding &
task v3:test:example:darwin DIR=build &
wait
```

**Docker Image Caching:**
```bash
# Pre-build Docker images
docker build -f Dockerfile.linux -t wails-v3-linux-builder .
docker build -f Dockerfile.linux-simple -t wails-v3-linux-simple .
```

## Integration with Git

### Ignored Files
All build artifacts are automatically ignored via `.gitignore`:
```gitignore
/v3/examples/*/testbuild-*
```

### Clean Build Environment
```bash
# Remove all test build artifacts
find v3/examples -name "testbuild-*" -delete
```

## Validation Results

### Current Status (as of implementation):
- ✅ **macOS**: All 43 examples compile successfully  
- ✅ **Windows**: All 43 examples cross-compile successfully
- ✅ **Linux**: Multi-architecture Docker system fully functional

### Build Time Estimates:
- **macOS**: ~2-3 minutes for all examples
- **Windows**: ~2-3 minutes for all examples (cross-compile)
- **Linux Docker**: ~5-10 minutes for all examples (includes image build and compilation)
- **Complete Cross-Platform**: ~10-15 minutes for 129 total builds

## Future Enhancements

### Planned Improvements:
1. **Automated Testing**: Add runtime testing in addition to compilation
2. **Multi-Architecture**: Support ARM64 builds for Apple Silicon and Windows ARM
3. **Build Caching**: Implement Go build cache for faster repeated builds
4. **Parallel Docker**: Multi-stage Docker builds for faster Linux compilation
5. **Platform Matrix**: GitHub Actions integration for automated CI/CD

### Platform Extensions:
- **FreeBSD**: Add BSD build support
- **Android/iOS**: Mobile platform compilation (when supported)
- **WebAssembly**: WASM target compilation

## Changelog

### v3.0.0-alpha (2025-06-20)
#### 🎯 Complete Cross-Platform Testing System

#### **✨ New Features**
- **Complete Example Coverage**: All 43 examples now tested (was 35)
- **Cross-Platform Validation**: Mac + Windows builds for all examples
- **Standardized Build Artifacts**: Consistent platform-specific naming
- **Enhanced Git Integration**: Complete .gitignore patterns for build artifacts

#### **🐛 Major Fixes**
- **Go Module Resolution**: Standardized replace directives across all examples
- **Frontend Asset Embedding**: Fixed missing frontend/dist directory references  
- **Manager API Migration**: Updated deprecated Windows badge service calls
- **File Association**: Fixed undefined window variable
- **Build Completeness**: Added 8 missing examples to test suite

#### **🔧 Infrastructure Improvements**
- **Taskfile Integration**: Comprehensive cross-platform build tasks
- **Performance Optimization**: Parallel builds where possible
- **Error Handling**: Clear build failure reporting and debugging
- **Documentation**: Complete testing guide with troubleshooting

#### **📊 Validation Results**
- **macOS**: ✅ 43/43 examples compile successfully
- **Windows**: ✅ 43/43 examples cross-compile successfully  
- **Build Time**: ~5-6 minutes for complete cross-platform validation
- **Reliability**: 100% success rate with proper error handling

## Support

For issues with cross-platform builds:
1. Check platform-specific requirements above
2. Review the troubleshooting section for resolved issues
3. Verify Go 1.24+ is installed
4. Check build logs for specific error messages
5. Use selective testing to isolate problems

## References

- [Wails v3 Documentation](https://wails.io/docs/)
- [Go Cross Compilation](https://golang.org/doc/install/cross)
- [GTK Development Libraries](https://www.gtk.org/docs/installations/linux)
- [Task Runner Documentation](https://taskfile.dev/)

## Headless characterisation tests

These tests record what v3 does today, so that a change in behaviour shows up as
a test failure. None of them needs a display.

`pkg/application/headless_harness_test.go` and `headless_mocks_test.go` provide
`newHarness(t)`: an `App` whose windows (`MockWindow`), menus, tray, dialogs,
clipboard, global shortcuts and platform layer are recording mocks. Platform
objects are built through the unexported overrides in `platform_factory.go`,
which are nil in a real application. Harness tests share the process-global
application, so they must not call `t.Parallel`.

`tests/apisnapshot` records the exported API of every public package for each
platform build configuration.

When a change in behaviour or API is intended, rewrite the fixtures and review
the diff:

| Area | Command |
|------|---------|
| Application behaviour | `go test ./pkg/application -update` (add `-tags server` for server snapshots) |
| Public API | `go test ./tests/apisnapshot -update` |
| CLI commands (Linux only) | `CHAR_UPDATE=1 go test ./internal/commands/...` |
| Other Go packages | `UPDATE_GOLDEN=1 go test ./internal/... ./pkg/...` |
| TypeScript runtime | `npx vitest run -u` in `internal/runtime/desktop/@wailsio/runtime` |

Some tests start a real GTK application or send synthetic key presses with
`xdotool` when `DISPLAY` is set. Unset `DISPLAY` and `WAYLAND_DISPLAY`, or use
`xvfb-run`, to keep them away from your desktop.

Coverage for some packages only counts tests that run on Linux.
