[CmdletBinding()]
param(
    [string]$Binary,
    [switch]$InstallOnly
)

$ErrorActionPreference = 'Stop'

if ([Environment]::OSVersion.Platform -ne [PlatformID]::Win32NT) {
    throw 'This installer requires Windows. On macOS or Linux, use install.sh.'
}
if (-not $Binary) {
    $Binary = Join-Path $PSScriptRoot 'freesync.exe'
    if (-not (Test-Path -LiteralPath $Binary -PathType Leaf)) {
        $architecture = $env:PROCESSOR_ARCHITEW6432
        if (-not $architecture) {
            $architecture = $env:PROCESSOR_ARCHITECTURE
        }
        $architecture = switch ($architecture) {
            'AMD64' { 'amd64' }
            'ARM64' { 'arm64' }
            'x86'   { '386' }
            default { throw 'Pass -Binary FILE for this Windows architecture.' }
        }
        $Binary = Join-Path $PSScriptRoot "freesync-windows-$architecture.exe"
    }
}
if (-not (Test-Path -LiteralPath $Binary -PathType Leaf)) {
    throw "Cannot find '$Binary'. Put a matching FreeSync Windows build beside install.ps1 or pass -Binary FILE."
}

$binDir = Join-Path $env:LOCALAPPDATA 'FreeSync\bin'
[void](New-Item -ItemType Directory -Force -Path $binDir)
$installed = Join-Path $binDir 'freesync.exe'
$staged = Join-Path $binDir ('freesync-' + [Guid]::NewGuid().ToString('N') + '.exe')
try {
    Copy-Item -LiteralPath $Binary -Destination $staged
    $startupExitCode = & {
        $ErrorActionPreference = 'Continue'
        & $staged ui --help 2>&1 | Out-Null
        $LASTEXITCODE
    }
    if ($startupExitCode -ne 0) {
        throw 'The binary failed its startup check. Use a FreeSync Windows build for your CPU with dashboard and mount support.'
    }
    if (Test-Path -LiteralPath $installed -PathType Leaf) {
        [IO.File]::Replace($staged, $installed, $null)
    } else {
        [IO.File]::Move($staged, $installed)
    }
} finally {
    if (Test-Path -LiteralPath $staged) {
        Remove-Item -LiteralPath $staged
    }
}

Write-Host "Installed FreeSync at $installed"
Write-Host ('To launch later: & "{0}" ui' -f $installed)
if ($InstallOnly) { return }

if (-not (Test-Path 'HKLM:\SOFTWARE\WinFsp') -and
    -not (Test-Path 'HKLM:\SOFTWARE\WOW6432Node\WinFsp')) {
    Write-Warning 'WinFsp was not detected. Install it from https://winfsp.dev/rel/ before mounting a drive.'
}

Write-Host 'Keep this window open while using FreeSync. Press Ctrl+C to stop.'
$opened = $false
& $installed ui --port 0 | ForEach-Object {
    Write-Host $_
    if (-not $opened -and $_ -match '^FreeSync dashboard at (http://127\.0\.0\.1:[0-9]+)\s*$') {
        $opened = $true
        $dashboardUrl = $Matches[1]
        try {
            Start-Process -FilePath $dashboardUrl
        } catch {
            Write-Warning "Open $dashboardUrl in your browser."
        }
    }
}
if ($LASTEXITCODE -ne 0) {
    throw "FreeSync exited with code $LASTEXITCODE."
}
