[CmdletBinding()]
param(
    [string]$Python = "python",
    [string]$Toolchain = "C:\msys64\ucrt64\bin",
    [ValidateRange(1, 256)][int]$Jobs = 8
)

$ErrorActionPreference = 'Stop'
$projectRoot = Split-Path $PSScriptRoot -Parent
$nativeRoot = Join-Path $projectRoot 'native\skia'
$cargoRoot = Join-Path $nativeRoot 'tools\cargo'
$rustupRoot = Join-Path $nativeRoot 'tools\rustup'
$cargoBin = Join-Path $cargoRoot 'bin'
if (-not (Get-Command $Python -ErrorAction SilentlyContinue)) {
    throw "Python was not found: $Python"
}
if (-not (Test-Path (Join-Path $Toolchain 'g++.exe'))) {
    throw "Install the MSYS2 UCRT64 GCC toolchain, or pass -Toolchain with its bin directory."
}
$dependencies = if ($env:FLUIDUI_NATIVE_PREFIX) { $env:FLUIDUI_NATIVE_PREFIX } else { Join-Path $projectRoot 'native\windows\ucrt64' }
if (-not (Test-Path (Join-Path $dependencies 'include\png.h'))) {
    throw "Run scripts/setup-windows-native.ps1 (or scripts/setup-windows.ps1 -Full) first to install the native libraries."
}
New-Item -ItemType Directory -Force $nativeRoot | Out-Null
$saved = @{}
foreach ($name in @('PATH', 'RUSTUP_HOME', 'CARGO_HOME', 'CC', 'CXX', 'AR', 'SKIA_JOBS')) {
    $saved[$name] = [Environment]::GetEnvironmentVariable($name, 'Process')
}
try {
    $env:RUSTUP_HOME = $rustupRoot
    $env:CARGO_HOME = $cargoRoot
    $env:PATH = "$cargoBin;$Toolchain;$env:PATH"
    $env:CC = (Join-Path $Toolchain 'gcc.exe').Replace('\', '/')
    $env:CXX = (Join-Path $Toolchain 'g++.exe').Replace('\', '/')
    $env:AR = (Join-Path $Toolchain 'ar.exe').Replace('\', '/')
    $env:SKIA_JOBS = $Jobs
    if (-not (Test-Path (Join-Path $cargoBin 'cargo.exe'))) {
        $installer = Join-Path $nativeRoot 'rustup-init.exe'
        Invoke-WebRequest -UseBasicParsing -Uri 'https://static.rust-lang.org/rustup/dist/x86_64-pc-windows-gnu/rustup-init.exe' -OutFile $installer
        $ErrorActionPreference = 'Continue' # Cargo/rustup use stderr for progress on Windows PowerShell.
        & $installer -y --no-modify-path --profile minimal --default-host x86_64-pc-windows-gnu --default-toolchain stable
        $ErrorActionPreference = 'Stop'
        if ($LASTEXITCODE -ne 0) { throw 'Rust toolchain installation failed.' }
    }
    $ErrorActionPreference = 'Continue'
    & $Python (Join-Path $PSScriptRoot 'build-fontations.py')
    $ErrorActionPreference = 'Stop'
    if ($LASTEXITCODE -ne 0) { throw 'Skia/Fontations build failed.' }
} finally {
    foreach ($name in $saved.Keys) {
        [Environment]::SetEnvironmentVariable($name, $saved[$name], 'Process')
    }
}
