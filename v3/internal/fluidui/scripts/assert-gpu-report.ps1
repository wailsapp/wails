# Shared assertions for evidence emitted by an initialized application device.
# Adapter inventories and requested graphics settings are not render evidence.
function Assert-GPUReport {
    param(
        [Parameter(Mandatory=$true)][string]$Path,
        [ValidateSet('DirectX', 'Metal')][string]$GraphicsLibrary = 'DirectX',
        [switch]$TestOnlySoftware,
        [switch]$Readback
    )
    if (-not (Test-Path -LiteralPath $Path -PathType Leaf)) { throw "Missing GPU diagnostics: $Path" }
    $report = Get-Content -LiteralPath $Path -Raw | ConvertFrom-Json
    $gpu = $report
    if ($report.PSObject.Properties['gpu']) { $gpu = $report.gpu }
    $device = $gpu.device
    if (-not $device -or $device.verified -ne $true -or -not $device.device) { throw "$Path has no verified initialized graphics device" }
    if ($device.graphics_library -cne $GraphicsLibrary) { throw "$Path used $($device.graphics_library), expected $GraphicsLibrary" }
    if ($GraphicsLibrary -eq 'DirectX' -and $device.api -cne 'Direct3D 11') { throw "$Path used $($device.api), expected Direct3D 11" }
    if ($GraphicsLibrary -eq 'Metal' -and $device.api -cne 'Metal') { throw "$Path did not identify a Metal device" }
    if ($device.software -ne [bool]$TestOnlySoftware -or $device.test_only_software -ne [bool]$TestOnlySoftware) {
        throw "$Path has an unexpected software-device or test-only status"
    }
    if ($gpu.initialized -ne $true) { throw "$Path did not initialize its GPU renderer" }
    $submissions = 0
    if ($gpu.PSObject.Properties['backend_draw_submissions']) { $submissions += [long]$gpu.backend_draw_submissions }
    foreach ($frame in $gpu.frames) { $submissions += [long]$frame.backend_draw_submissions }
    if ($submissions -le 0) { throw "$Path did not submit any drawing to the GPU backend" }
    if ($Readback -and [long]$gpu.readbacks -le 0) { throw "$Path did not capture its GPU framebuffer" }
    return $report
}

function Assert-GPUPng {
    param(
        [Parameter(Mandatory=$true)][string]$Path,
        [int]$Width,
        [int]$Height
    )
    if (-not (Test-Path -LiteralPath $Path -PathType Leaf)) { throw "Missing GPU PNG: $Path" }
    Add-Type -AssemblyName System.Drawing
    $bitmap = [Drawing.Bitmap]::new($Path)
    try {
        if (($Width -gt 0 -and $bitmap.Width -ne $Width) -or ($Height -gt 0 -and $bitmap.Height -ne $Height)) {
            throw "$Path has unexpected dimensions $($bitmap.Width)x$($bitmap.Height); expected ${Width}x${Height}"
        }
        $colors = [Collections.Generic.HashSet[int]]::new()
        $stepX = [Math]::Max(1, [int]($bitmap.Width / 80))
        $stepY = [Math]::Max(1, [int]($bitmap.Height / 80))
        for ($y = 0; $y -lt $bitmap.Height; $y += $stepY) {
            for ($x = 0; $x -lt $bitmap.Width; $x += $stepX) { [void]$colors.Add($bitmap.GetPixel($x, $y).ToArgb()) }
        }
        if ($colors.Count -lt 16) { throw "$Path is blank or lacks rendered scene content" }
    } finally { $bitmap.Dispose() }
}
