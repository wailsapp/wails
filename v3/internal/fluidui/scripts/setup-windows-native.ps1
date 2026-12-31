param(
    [string]$MsysRoot = 'C:\msys64'
)

$ErrorActionPreference = 'Stop'
$projectRoot = Split-Path -Parent $PSScriptRoot
$nativeRoot = Join-Path $projectRoot 'native\windows'
$pacman = Join-Path $MsysRoot 'usr\bin\pacman.exe'
$tar = Join-Path $MsysRoot 'usr\bin\bsdtar.exe'
$cygpath = Join-Path $MsysRoot 'usr\bin\cygpath.exe'
foreach ($tool in @($pacman, $tar, $cygpath)) {
    if (-not (Test-Path -LiteralPath $tool)) {
        throw "Missing $tool. Install MSYS2 from https://www.msys2.org/ or pass -MsysRoot."
    }
}

# Download signed packages against an isolated, empty package database. This
# includes every transitive dependency without updating the user's MSYS2 install.
# Give each attempt its own database so an interrupted invocation's lock never
# needs to be removed or confused with a different running pacman process.
$databaseRoot = Join-Path $nativeRoot ('db\' + [Guid]::NewGuid().ToString('N'))
New-Item -ItemType Directory -Force -Path $nativeRoot,$databaseRoot,(Join-Path $nativeRoot 'cache') | Out-Null
$unixRoot = (& $cygpath -u $nativeRoot).Trim()
$unixDatabase = (& $cygpath -u $databaseRoot).Trim()
$unixGpg = (& $cygpath -u (Join-Path $MsysRoot 'etc\pacman.d\gnupg')).Trim()
$config = @"
[options]
Architecture = auto
SigLevel = Required
GPGDir = $unixGpg/
DBPath = $unixDatabase/
CacheDir = $unixRoot/cache/
LogFile = $unixDatabase/pacman.log
ParallelDownloads = 5
[ucrt64]
Server = https://repo.msys2.org/mingw/ucrt64/
"@
[IO.File]::WriteAllText((Join-Path $databaseRoot 'pacman.conf'), $config)
$previousErrorAction = $ErrorActionPreference
try {
    # Windows PowerShell promotes redirected native stderr to ErrorRecords.
    # Pacman's dependency-cycle warnings are informational; use its exit code.
    $ErrorActionPreference = 'Continue'
    & $pacman --config "$unixDatabase/pacman.conf" -Syw --noconfirm mingw-w64-ucrt-x86_64-pango
    if ($LASTEXITCODE -ne 0) { throw "Native package download failed: $LASTEXITCODE" }

    # Use pacman's resolved package list so old cached versions cannot overwrite
    # newer files when this setup script is run a second time.
    $packages = & $pacman --config "$unixDatabase/pacman.conf" -Sp --print-format '%f' mingw-w64-ucrt-x86_64-pango
    if ($LASTEXITCODE -ne 0) { throw "Cannot resolve native package filenames: $LASTEXITCODE" }
} finally { $ErrorActionPreference = $previousErrorAction }
foreach ($package in $packages) {
    $archive = Join-Path $nativeRoot "cache\$package"
    if (-not (Test-Path -LiteralPath $archive)) { throw "Missing package: $archive" }
    # Metapackages contain only metadata and no ucrt64 directory.
    & $tar -xf $archive -C $nativeRoot --exclude .PKGINFO --exclude .BUILDINFO --exclude .MTREE --exclude .INSTALL
    if ($LASTEXITCODE -ne 0) { throw "Cannot extract $package" }
}
$packages | Set-Content -LiteralPath (Join-Path $nativeRoot 'packages.txt')
Write-Host "Native Cairo, Pango, Fontconfig, and HarfBuzz installed in $nativeRoot\ucrt64"
