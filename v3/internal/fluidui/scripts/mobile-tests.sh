#!/bin/zsh
# mobile-tests.sh runs the iOS and Android GPU window host tests where they run:
# on this Mac, on the booted iOS simulator, and on the running Android emulator,
# and reports statement coverage of the mobile host files, merged across all three.
#
# Needs: Xcode with a booted simulator (xcrun simctl list devices booted), and an
# Android emulator (adb devices) with ANDROID_HOME set and an NDK installed.
# Run from anywhere; profiles and logs go to $OUT (default /tmp/wails-mobile-tests).
set -u
SCRIPTS=${0:A:h}
V3=${SCRIPTS:h:h:h}
OUT=${OUT:-/tmp/wails-mobile-tests}
mkdir -p $OUT
cd $V3

ANDROID_HOME=${ANDROID_HOME:-$HOME/Library/Android/sdk}
NDK=$(ls -d $ANDROID_HOME/ndk/* | sort | tail -1)
ANDROID_ENV=(GOOS=android GOARCH=arm64 CGO_ENABLED=1 CC=$NDK/toolchains/llvm/prebuilt/darwin-x86_64/bin/aarch64-linux-android21-clang)
SDK=$(xcrun --sdk iphonesimulator --show-sdk-path)
IOS_ENV=(GOOS=ios GOARCH=arm64 CGO_ENABLED=1 CC="$(xcrun --sdk iphonesimulator --find clang)"
	CGO_CFLAGS="-isysroot $SDK -target arm64-apple-ios15.0-simulator -mios-simulator-version-min=15.0"
	CGO_LDFLAGS="-isysroot $SDK -target arm64-apple-ios15.0-simulator")
ADB=$ANDROID_HOME/platform-tools/adb
HOST=./internal/fluidui/wailsui,github.com/wailsapp/wails/v3/internal/fluidui/gpu,github.com/wailsapp/wails/v3/internal/fluidui/gpu/internal/ui
MOBILE='Mobile|RequestSchedule|QueuedClipboard|TouchBatch|AndroidSettings'
failed=0

# android NAME PKG COVERPKG RUN: build, push, run, pull. Go logs to logcat on Android.
android() {
	env $ANDROID_ENV go test -c -cover ${3:+-coverpkg=$3} -o $OUT/$1-android.test $2 2>&1 | grep -v "ld: warning" 
	$ADB push $OUT/$1-android.test /data/local/tmp/ >/dev/null 2>&1 || return 1
	$ADB logcat -c
	$ADB shell "cd /data/local/tmp && ./$1-android.test -test.v -test.coverprofile=/data/local/tmp/$1.cov ${4:+-test.run='$4'}" >/dev/null
	local code=$?
	$ADB pull /data/local/tmp/$1.cov $OUT/$1-android.cov >/dev/null 2>&1
	$ADB logcat -d -s "GoLog:*" | sed 's/^.*GoLog *: //' > $OUT/$1-android.log
	return $code
}

# ios NAME PKG COVERPKG RUN: build and run in the booted simulator.
ios() {
	env $IOS_ENV go test -c -cover ${3:+-coverpkg=$3} -o $OUT/$1-ios.test $2 2>&1 | grep -v "ld: warning\|^# "
	xcrun simctl spawn booted $OUT/$1-ios.test -test.v -test.timeout=120s -test.coverprofile=$OUT/$1-ios.cov ${4:+-test.run=$4} > $OUT/$1-ios.log 2>&1
}

# step LABEL COMMAND...: runs a suite and says how it went.
step() {
	local label=$1
	shift
	if "$@"; then echo "ok    $label"; else echo "FAIL  $label (logs in $OUT)"; failed=1; fi
}

mac() { go test -coverprofile=$OUT/mac.cov ./internal/fluidui/wailsui/ >$OUT/mac.log 2>&1 }

step "macOS: wailsui" mac
step "Android emulator: wailsui and the Ebitengine fork" android wailsui ./internal/fluidui/wailsui/ $HOST "Android|$MOBILE"
step "Android emulator: the Ebitengine fork's text input" android textinput github.com/wailsapp/wails/v3/internal/fluidui/gpu/textinput
step "Android emulator: systemprefs" android prefs ./internal/fluidui/systemprefs/
step "iOS simulator: wailsui and the Ebitengine fork" ios wailsui ./internal/fluidui/wailsui/ $HOST "IOS|$MOBILE"
step "iOS simulator: systemprefs" ios prefs ./internal/fluidui/systemprefs/
step "iOS simulator: clipboard" ios clip ./internal/fluidui/internal/clipboard/ "" "IOS|Uniform"
echo

python3 $SCRIPTS/mobile-filecov.py $OUT/*.cov \
	wailsui/mobile_surface.go wailsui/mobile_schedule.go wailsui/mobile_preferences.go wailsui/mobile_clipboard.go \
	wailsui/mobile_accessibility.go \
	wailsui/touch_batch.go wailsui/surface_android.go wailsui/surface_ios.go wailsui/editor_ios.go wailsui/editor_android.go wailsui/mobile_editor.go \
	systemprefs/preferences_android.go systemprefs/preferences_ios.go \
	clipboard/formats_ios.go clipboard/uniform_type_darwin.go \
	gpu/fluid_host_mobile.go gpu/fluid_host_android.go gpu/fluid_host_ios.go \
	internal/ui/fluid_host_mobile.go internal/ui/fluid_host_android.go internal/ui/fluid_host_ios.go
exit $failed
