param(
    [switch]$BrowserReference,
    [switch]$ReferenceCPU,
    [string]$MsysRoot = 'C:\msys64'
)

$ErrorActionPreference = 'Stop'
$projectRoot = Split-Path -Parent $PSScriptRoot
$pythonRoot = Join-Path $projectRoot 'native\python'
$python = Join-Path $pythonRoot 'python.exe'
$originalPath = $env:PATH
$originalCgo = $env:CGO_ENABLED

function Invoke-SetupCommand([string]$Program, [string[]]$Arguments) {
    $previousErrorAction = $ErrorActionPreference
    try {
        $ErrorActionPreference = 'Continue'
        & $Program @Arguments
        $code = $LASTEXITCODE
    } finally { $ErrorActionPreference = $previousErrorAction }
    if ($code -ne 0) { throw "$Program failed ($code): $Arguments" }
}

Push-Location $projectRoot
try {
    foreach ($tool in @('git', 'go')) {
        if (-not (Get-Command $tool -ErrorAction SilentlyContinue)) { throw "$tool must be installed and on PATH" }
    }
    if (-not (Test-Path -LiteralPath $python)) {
        if (Test-Path -LiteralPath $pythonRoot) { throw "Incomplete Python directory: $pythonRoot. Review it before retrying." }
        New-Item -ItemType Directory -Force -Path (Join-Path $projectRoot 'artifacts') | Out-Null
        $archive = Join-Path $projectRoot 'artifacts\python-3.13.7-embed-amd64.zip'
        Invoke-WebRequest 'https://www.python.org/ftp/python/3.13.7/python-3.13.7-embed-amd64.zip' -OutFile $archive -UseBasicParsing
        $expected = 'f6cca216a359be84797cabb54149ce5e062afb16cc7567eb7fc51cacb2d86b65'
        if ((Get-FileHash -LiteralPath $archive -Algorithm SHA256).Hash.ToLowerInvariant() -ne $expected) {
            throw 'Python archive checksum mismatch'
        }
        Expand-Archive -LiteralPath $archive -DestinationPath $pythonRoot
    }
    $env:PATH = "$pythonRoot;$originalPath"
    $env:CGO_ENABLED = '0'
    Invoke-SetupCommand go @('mod', 'download')
    # CPU raster libraries are historical comparison tools only. Neither the
    # applications nor their GPU validation gate require this opt-in setup.
    if ($ReferenceCPU) {
        & "$PSScriptRoot\setup-windows-native.ps1" -MsysRoot $MsysRoot
        & "$PSScriptRoot\build-skia-windows.ps1" -Python $python -Toolchain (Join-Path $MsysRoot 'ucrt64\bin')
        New-Item -ItemType Directory -Force -Path artifacts/reference-cpu | Out-Null
        Invoke-SetupCommand go @('build', '-o', './artifacts/reference-cpu/', './reference/cpu/...')
    }
    if ($BrowserReference) {
        Push-Location reference
        try {
            Invoke-SetupCommand npm.cmd @('ci')
            Invoke-SetupCommand node @('build.mjs')
        } finally { Pop-Location }
    }
    New-Item -ItemType Directory -Force -Path artifacts | Out-Null
    Invoke-SetupCommand go @('build', '-o', './artifacts/', './cmd/...')
    Write-Host 'Windows executables are ready in artifacts/.'
    if ($ReferenceCPU) { Write-Host 'Historical CPU comparison tools are in artifacts/reference-cpu/. Their output is not GPU validation.' }
} finally {
    $env:PATH = $originalPath
    $env:CGO_ENABLED = $originalCgo
    Pop-Location
}
