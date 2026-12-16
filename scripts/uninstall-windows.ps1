$ErrorActionPreference = 'Stop'

if (-not $env:LOCALAPPDATA) {
    throw 'LOCALAPPDATA is not set.'
}
if (-not $env:APPDATA) {
    throw 'APPDATA is not set.'
}

$InstallDir = Join-Path $env:LOCALAPPDATA 'Programs\MCD-MLD Studio'
$Target = Join-Path $InstallDir 'mcd-mld-studio.exe'
$ShortcutPath = Join-Path $env:APPDATA 'Microsoft\Windows\Start Menu\Programs\MCD-MLD Studio.lnk'

if (Test-Path -LiteralPath $Target) {
    Get-Process -Name 'mcd-mld-studio' -ErrorAction SilentlyContinue | ForEach-Object {
        try {
            if ($_.Path -eq $Target) {
                Stop-Process -Id $_.Id -Force -ErrorAction SilentlyContinue
            }
        } catch {}
    }
}

if (Test-Path -LiteralPath $ShortcutPath) {
    Remove-Item -LiteralPath $ShortcutPath -Force
    Write-Host "Removed $ShortcutPath"
}

$ClassesRoot = 'HKCU:\Software\Classes'
$Associations = @(
    @{ Extension = '.loo'; ProgId = 'MCDMLDStudio.loo' },
    @{ Extension = '.sql'; ProgId = 'MCDMLDStudio.sql' }
)
foreach ($Entry in $Associations) {
    $ProgKey = Join-Path $ClassesRoot $Entry.ProgId
    if (Test-Path -LiteralPath $ProgKey) {
        Remove-Item -LiteralPath $ProgKey -Recurse -Force
        Write-Host "Removed registry key $ProgKey"
    }
    $ExtKey = Join-Path $ClassesRoot $Entry.Extension
    if (Test-Path -LiteralPath $ExtKey) {
        $OpenWithKey = Join-Path $ExtKey 'OpenWithProgids'
        if (Test-Path -LiteralPath $OpenWithKey) {
            Remove-ItemProperty -LiteralPath $OpenWithKey -Name $Entry.ProgId -ErrorAction SilentlyContinue
        }
        $Current = $null
        try {
            $Current = (Get-ItemProperty -LiteralPath $ExtKey -ErrorAction Stop).'(default)'
        } catch {}
        if ($Current -eq $Entry.ProgId) {
            Remove-Item -LiteralPath $ExtKey -Recurse -Force
            Write-Host "Removed file association for $($Entry.Extension)"
        }
    }
    $UserChoiceKey = "HKCU:\Software\Microsoft\Windows\CurrentVersion\Explorer\FileExts\$($Entry.Extension)\UserChoice"
    if (Test-Path -LiteralPath $UserChoiceKey) {
        $Chosen = $null
        try {
            $Chosen = (Get-ItemProperty -LiteralPath $UserChoiceKey -ErrorAction Stop).ProgId
        } catch {}
        if ($Chosen -eq $Entry.ProgId) {
            try {
                Remove-Item -LiteralPath $UserChoiceKey -Recurse -Force
            } catch {}
        }
    }
}

if (Test-Path -LiteralPath $InstallDir) {
    Start-Sleep -Milliseconds 200
    Remove-Item -LiteralPath $InstallDir -Recurse -Force
    Write-Host "Removed $InstallDir"
}

try {
    Add-Type -TypeDefinition @'
using System;
using System.Runtime.InteropServices;
public static class ShellNotify {
    [DllImport("shell32.dll")]
    public static extern void SHChangeNotify(int eventId, int flags, IntPtr item1, IntPtr item2);
}
'@
    [ShellNotify]::SHChangeNotify(0x08000000, 0, [IntPtr]::Zero, [IntPtr]::Zero)
} catch {}

Write-Host "User data was kept in $(Join-Path $env:APPDATA 'mcd-mld-studio')"
