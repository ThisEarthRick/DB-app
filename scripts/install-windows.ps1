$ErrorActionPreference = 'Stop'

$Here = $PSScriptRoot
$Root = Split-Path -Parent $Here
$Bundled = Join-Path $Here 'mcd-mld-studio.exe'
$Source = Join-Path $Root 'dist\windows\mcd-mld-studio.exe'

if (Test-Path -LiteralPath $Bundled) {
    $Source = $Bundled
} elseif (-not (Test-Path -LiteralPath $Source)) {
    $Go = Get-Command go -ErrorAction SilentlyContinue
    if (-not $Go) {
        throw "Missing $Source. Build it first with scripts\package-windows.sh, or install Go."
    }
    New-Item -ItemType Directory -Force -Path (Split-Path -Parent $Source) | Out-Null
    Push-Location $Root
    try {
        & $Go.Source build -trimpath -ldflags '-s -w -H=windowsgui' -o $Source .
        if ($LASTEXITCODE -ne 0) {
            throw "go build failed with exit code $LASTEXITCODE"
        }
    } finally {
        Pop-Location
    }
}

if (-not $env:LOCALAPPDATA) {
    throw 'LOCALAPPDATA is not set.'
}
if (-not $env:APPDATA) {
    throw 'APPDATA is not set.'
}

$InstallDir = Join-Path $env:LOCALAPPDATA 'Programs\MCD-MLD Studio'
$Target = Join-Path $InstallDir 'mcd-mld-studio.exe'
if (Test-Path -LiteralPath $Target) {
    Get-Process -Name 'mcd-mld-studio' -ErrorAction SilentlyContinue | ForEach-Object {
        try {
            if ($_.Path -eq $Target) {
                Stop-Process -Id $_.Id -Force -ErrorAction SilentlyContinue
            }
        } catch {}
    }
    Start-Sleep -Milliseconds 200
}
New-Item -ItemType Directory -Force -Path $InstallDir | Out-Null
Copy-Item -LiteralPath $Source -Destination $Target -Force

$StartMenu = Join-Path $env:APPDATA 'Microsoft\Windows\Start Menu\Programs'
New-Item -ItemType Directory -Force -Path $StartMenu | Out-Null
$ShortcutPath = Join-Path $StartMenu 'MCD-MLD Studio.lnk'

$Shell = New-Object -ComObject WScript.Shell
$Shortcut = $Shell.CreateShortcut($ShortcutPath)
$Shortcut.TargetPath = $Target
$Shortcut.WorkingDirectory = $InstallDir
$Shortcut.Description = 'MCD/MLD Studio'
$Shortcut.IconLocation = "$Target,0"
$Shortcut.Save()

function Set-DefaultValue {
    param([string]$Path, [string]$Value)
    New-Item -Path $Path -Force | Out-Null
    Set-Item -Path $Path -Value $Value
}

$ClassesRoot = 'HKCU:\Software\Classes'
$Associations = @(
    @{ Extension = '.loo'; ProgId = 'MCDMLDStudio.loo'; Description = 'Schema MCD/MLD Studio' },
    @{ Extension = '.sql'; ProgId = 'MCDMLDStudio.sql'; Description = 'Script SQL' }
)
foreach ($Entry in $Associations) {
    $ProgKey = Join-Path $ClassesRoot $Entry.ProgId
    Set-DefaultValue -Path $ProgKey -Value $Entry.Description
    Set-DefaultValue -Path (Join-Path $ProgKey 'DefaultIcon') -Value "$Target,0"
    Set-DefaultValue -Path (Join-Path $ProgKey 'shell\open\command') -Value "`"$Target`" `"%1`""
    $ExtKey = Join-Path $ClassesRoot $Entry.Extension
    Set-DefaultValue -Path $ExtKey -Value $Entry.ProgId
    $OpenWithKey = Join-Path $ExtKey 'OpenWithProgids'
    New-Item -Path $OpenWithKey -Force | Out-Null
    New-ItemProperty -Path $OpenWithKey -Name $Entry.ProgId -Value '' -PropertyType String -Force | Out-Null
    $UserChoiceKey = "HKCU:\Software\Microsoft\Windows\CurrentVersion\Explorer\FileExts\$($Entry.Extension)\UserChoice"
    if (Test-Path -LiteralPath $UserChoiceKey) {
        try {
            Remove-Item -LiteralPath $UserChoiceKey -Recurse -Force
        } catch {
            Write-Warning "Windows has another default app for $($Entry.Extension). If files do not open in MCD/MLD Studio, choose it in Settings > Default apps."
        }
    }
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

Write-Host "Installed MCD/MLD Studio to $Target"
Write-Host "Created Start Menu shortcut: $ShortcutPath"
Write-Host "Registered .loo and .sql file associations."
