param(
    [switch]$Desktop,
    [switch]$TestOnlySoftware
)

$ErrorActionPreference = 'Stop'
$projectRoot = Split-Path -Parent $PSScriptRoot
$output = Join-Path $projectRoot 'artifacts\windows'
$originalCgo = $env:CGO_ENABLED
$originalGraphics = $env:EBITENGINE_GRAPHICS_LIBRARY
$originalDirectX = $env:EBITENGINE_DIRECTX
$originalNativeTests = $env:FLUIDUI_NATIVE_TESTS
. "$PSScriptRoot\assert-gpu-report.ps1"
Push-Location $projectRoot
if (-not ('FluidUIProcessExit' -as [type])) {
    Add-Type @"
using System;
using System.Runtime.InteropServices;
public static class FluidUIProcessExit {
    [DllImport("kernel32.dll", SetLastError=true)]
    public static extern bool GetExitCodeProcess(IntPtr process, out uint code);
}
"@
}

function Invoke-Checked([string]$Program, [string[]]$Arguments) {
    $previousErrorAction = $ErrorActionPreference
    try {
        $ErrorActionPreference = 'Continue'
        & $Program @Arguments
        $code = $LASTEXITCODE
    } finally { $ErrorActionPreference = $previousErrorAction }
    if ($code -ne 0) { throw "$Program failed ($code): $Arguments" }
}

function Invoke-Demo([string]$Name, [string[]]$Arguments, [string]$LogName) {
    $process = Start-Process -FilePath (Join-Path $projectRoot "artifacts\$Name.exe") -ArgumentList $Arguments -WorkingDirectory $projectRoot -WindowStyle Hidden -PassThru -RedirectStandardOutput (Join-Path $output "$LogName.stdout.log") -RedirectStandardError (Join-Path $output "$LogName.stderr.log")
    $handle = $process.Handle
    try {
        if (-not $process.WaitForExit(60000)) { throw "$Name exceeded its bounded 60-second run" }
        [uint32]$code = 0
        if (-not [FluidUIProcessExit]::GetExitCodeProcess($handle, [ref]$code)) { throw "Cannot read $Name exit code" }
        if ($code -ne 0) { throw "$Name failed ($code); see $output\$LogName.stderr.log" }
    } finally {
        if (-not $process.HasExited) { $process.Kill(); $process.WaitForExit() }
        $process.Dispose()
    }
}

function Invoke-GPUCase([string]$Name, [string[]]$Arguments, [string]$Label, [switch]$Software, [switch]$Capture) {
    # Full-frame captures use explicit WARP; live cases still require hardware.
    if ($Capture -and -not $Software) {
        $Arguments = @('--test-only-software') + $Arguments
        $Software = $true
    }
    $diagnostics = "artifacts/windows/$Label.json"
    if (Test-Path -LiteralPath $diagnostics) { Remove-Item -LiteralPath $diagnostics }
    Invoke-Demo $Name ($Arguments + @('--diagnostics', $diagnostics)) $Label
    return Assert-GPUReport -Path $diagnostics -TestOnlySoftware:$Software -Readback:$Capture
}

function Invoke-UnitTests([string]$Name, [string[]]$Arguments) {
    $log = Join-Path $output "$Name.jsonl"
    & go test -buildvcs=false -count=1 -json -timeout 5m @Arguments | Set-Content -Encoding UTF8 $log
    if ($LASTEXITCODE -ne 0) { throw "Tests failed; see $log" }
    $events = @(Get-Content -LiteralPath $log | ForEach-Object { $_ | ConvertFrom-Json })
    $skipped = @($events | Where-Object { $_.Action -eq 'skip' -and $_.Test })
    if ($skipped.Count) { throw "Required tests skipped in ${Name}: $($skipped.Test -join ', ')" }
    return @($events | Where-Object { $_.Action -eq 'pass' -and $_.Test }).Count
}

try {
    New-Item -ItemType Directory -Force -Path $output | Out-Null
    @{ passed = $false; state = 'running'; time = (Get-Date).ToString('o') } | ConvertTo-Json | Set-Content -Encoding UTF8 (Join-Path $output 'validation.json')
    $env:CGO_ENABLED = '0'
    $env:EBITENGINE_GRAPHICS_LIBRARY = 'directx'
    $env:EBITENGINE_DIRECTX = 'version=11'
    $env:FLUIDUI_NATIVE_TESTS = $null
    Write-Host 'Building GPU applications and checking routing, backend, and command unit tests...'
    Invoke-Checked go @('build', '-buildvcs=false', '-o', './artifacts/', './cmd/...')
    $unitTests = Invoke-UnitTests 'gpu-routing-unit-tests' @('.', '-run', '^TestGPURenderer')
    $unitTests += Invoke-UnitTests 'gpu-backend-command-unit-tests' @('./gpudraw', './internal/gpudevice', './internal/gpuexport', './cmd/...')
    $unitTests += Invoke-UnitTests 'gpu-frame-unit-tests' @('./stage', '-run', '^(TestGPUFrame|TestMissingGPUFrame)')
    $env:FLUIDUI_NATIVE_TESTS = '1'
    $nativePixelTests = Invoke-UnitTests 'native-presentation-tests' @('./stage', '-run', '^(TestFinalPresentationPreservesRetinaPixels|TestGlass|TestMotionVertexShader)')
    $env:FLUIDUI_NATIVE_TESTS = $null
    Invoke-Checked go @('vet', '-buildvcs=false', './...')

    $views = @('flex','controls','groups','selection','scroll','variety','content','media','calendar','command','sheet','alertdialog','structure','otp','inputgroup','hovercard','buttongroup','combobox','contextmenu','overlays','dialog','menus')
    $galleryRuns = 0
    $galleryExports = 0
    foreach ($view in $views) {
        Write-Host "Checking hardware GPU gallery and WARP framebuffer exports: $view"
        foreach ($theme in @('light','dark')) {
            $themeArgs = @()
            if ($theme -eq 'dark') { $themeArgs = @('-dark') }
            $null = Invoke-GPUCase gallery (@('-view', $view, '-frames', '8') + $themeArgs) "gallery-$view-$theme"
            $galleryRuns++
            foreach ($density in @(1,2)) {
                $label = "gpu-$view-$theme-${density}x"
                $png = "artifacts/windows/$label.png"
                if (Test-Path -LiteralPath $png) { Remove-Item -LiteralPath $png }
                $null = Invoke-GPUCase render (@('-view', $view, '-scale', "$density", '-png', $png) + $themeArgs) $label -Capture
                Assert-GPUPng $png (772 * $density) (636 * $density)
                $galleryExports++
            }
        }
    }
    $galleryPng = 'artifacts/windows/gallery-gpu-export.png'
    if (Test-Path -LiteralPath $galleryPng) { Remove-Item -LiteralPath $galleryPng }
    $null = Invoke-GPUCase gallery @('-dark', '-scale', '1', '-png', $galleryPng) 'gallery-gpu-export' -Capture
    Assert-GPUPng $galleryPng 772 636
    $galleryExports++

    $motionExercises = 0
    $motionExports = 0
    foreach ($shape in @('helix','orbit','wave','wails')) {
        Write-Host "Checking hardware GPU motion study and WARP export: $shape"
        $motion = Invoke-GPUCase motion @('--shape',$shape,'--exercise') "motion-$shape-hardware"
        if ($motion.completed_exercise_steps.Count -ne 5 -or $motion.frames.Count -eq 0) { throw "Incomplete $shape motion exercise" }
        $motionExercises++
        $png = "artifacts/windows/motion-$shape-gpu.png"
        if (Test-Path -LiteralPath $png) { Remove-Item -LiteralPath $png }
        $null = Invoke-GPUCase motion-render @('--shape',$shape,'--png',$png) "motion-$shape-export" -Capture
        Assert-GPUPng $png
        $motionExports++
    }
    $png = 'artifacts/windows/motion-narrow-light-gpu.png'
    if (Test-Path -LiteralPath $png) { Remove-Item -LiteralPath $png }
    $null = Invoke-GPUCase motion-render @('--light','--width','420','--height','800','--png',$png) 'motion-narrow-light-export' -Capture
    Assert-GPUPng $png 420 800
    $motionExports++
    $tourManifest = 'artifacts/windows/motion-gpu-tour/capture.json'
    if (Test-Path -LiteralPath $tourManifest) { Remove-Item -LiteralPath $tourManifest }
    foreach ($frame in 0..18) {
        $png = 'artifacts/windows/motion-gpu-tour/frame-{0:D6}.png' -f $frame
        if (Test-Path -LiteralPath $png) { Remove-Item -LiteralPath $png }
    }
    $capture = Invoke-GPUCase motion-render @('--frames','19','--fps','1','--tour','--output','artifacts/windows/motion-gpu-tour') 'motion-gpu-tour' -Capture
    $tour = Assert-GPUReport -Path $tourManifest -TestOnlySoftware -Readback
    if ($tour.events.Count -ne 5 -or $tour.frames -ne 19 -or $capture.readbacks -ne 19) { throw 'GPU motion tour did not capture every interaction cue' }
    if ($capture.first_frame_sha256 -eq $capture.last_frame_sha256) { throw 'GPU motion tour did not change rendered pixels' }
    foreach ($frame in 0..18) { Assert-GPUPng ('artifacts/windows/motion-gpu-tour/frame-{0:D6}.png' -f $frame) 1360 880 }
    $motionExports++

    $glassRuns = 0
    foreach ($scene in @('controls', 'music', 'optics')) {
        foreach ($density in @(1, 2)) {
            $null = Invoke-GPUCase liquid-glass @('--scene', $scene, '--scale', "$density", '--frames', '12') "glass-$scene-${density}x"
            $glassRuns++
        }
    }
    $softwareTests = 0
    if ($TestOnlySoftware) {
        Write-Host 'Running explicit WARP software-driver checks (excluded from hardware GPU counts)...'
        foreach ($shape in @('helix','orbit','wave','wails')) {
            $png = "artifacts/windows/motion-$shape-test-only-warp.png"
            if (Test-Path -LiteralPath $png) { Remove-Item -LiteralPath $png }
            $null = Invoke-GPUCase motion @('--test-only-software','--shape',$shape,'--frames','30','--capture',$png) "motion-$shape-test-only-warp" -Software -Capture
            Assert-GPUPng $png
            $softwareTests++
        }
    }
    if ($Desktop) {
        Write-Host 'Checking native desktop input, animation, and resizing on verified hardware devices...'
        & "$PSScriptRoot\check-windows-desktop.ps1"
    }
    $report = [ordered]@{
        passed = $true
        time = (Get-Date).ToString('o')
        os = [Environment]::OSVersion.VersionString
        go = (& go version)
        scope = 'Hardware GPU windows; WARP shader/presentation tests and framebuffer exports; historical CPU raster/browser comparisons are excluded'
        unitTests = $unitTests
        softwareShaderAndPresentationTests = $nativePixelTests
        hardwareGalleryRuns = $galleryRuns
        hardwareGlassRuns = $glassRuns
        softwareGalleryExports = $galleryExports
        hardwareMotionExercises = $motionExercises
        softwareMotionExports = $motionExports
        testOnlySoftwareRuns = $softwareTests
        desktop = [bool]$Desktop
    }
    $report | ConvertTo-Json | Set-Content -Encoding UTF8 (Join-Path $output 'validation.json')
    $report | ConvertTo-Json
} catch {
    @{ passed = $false; state = 'failed'; error = $_.Exception.Message; time = (Get-Date).ToString('o') } | ConvertTo-Json | Set-Content -Encoding UTF8 (Join-Path $output 'validation.json')
    throw
} finally {
    $env:CGO_ENABLED = $originalCgo
    $env:EBITENGINE_GRAPHICS_LIBRARY = $originalGraphics
    $env:EBITENGINE_DIRECTX = $originalDirectX
    $env:FLUIDUI_NATIVE_TESTS = $originalNativeTests
    Pop-Location
}
