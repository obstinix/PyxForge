# Installs a PyxForge release for this user, silently, and checks what a person would find: the programs that
# were built, one entry in Installed apps, a Start menu entry, the two boxes that are empty by default
# ("Open with PyxForge" in Explorer, and pyxforge on the user's PATH), an installation over an earlier
# release, and nothing left after uninstalling but the projects.
#
#   pwsh -File install-check.ps1 -Setup PyxForge-Setup-3.2.0.exe -Stage PyxForge-3.2.0 -Version 3.2.0 [-Old PyxForge-Setup-3.1.0.exe]
#
# -App, -AppId, -PathKey and -Projects are for a test build of the installer that stands beside a real one.
param(
    [Parameter(Mandatory)][string]$Setup,
    [Parameter(Mandatory)][string]$Stage, # the folder of files the installer was made from
    [Parameter(Mandatory)][string]$Version,
    [string]$Old = '',
    [string]$Dir = (Join-Path ([IO.Path]::GetTempPath()) 'PyxForge installed'), # with a space in it
    [string]$App = 'PyxForge',
    [string]$AppId = '9737575F-C03A-42D7-AD71-EE54622C28BC',
    [string]$PathKey = 'Environment',
    [string]$Projects = (Join-Path ([Environment]::GetFolderPath('MyDocuments')) 'PyxForge Projects')
)
$ErrorActionPreference = 'Stop'
$quiet = '/VERYSILENT', '/SUPPRESSMSGBOXES', '/NORESTART', '/CURRENTUSER'
$entry = "HKCU:\Software\Microsoft\Windows\CurrentVersion\Uninstall\{$AppId}_is1"
$menus = '*', 'Directory', 'Directory\Background' | ForEach-Object { "HKCU:\Software\Classes\$_\shell\$App" }
$link = Join-Path ([Environment]::GetFolderPath('Programs')) "$App.lnk"

function Check([bool]$ok, [string]$what) {
    if (-not $ok) { Write-Host "::error title=Installer::$what"; exit 1 }
    Write-Host "ok   $what"
}
function Install([string]$exe, [string]$tasks) {
    $p = Start-Process $exe -ArgumentList ($quiet + "/DIR=`"$Dir`"" + "/TASKS=`"$tasks`"") -Wait -PassThru
    Check ($p.ExitCode -eq 0) "$(Split-Path -Leaf $exe) installs (exit $($p.ExitCode)), boxes: $(if ($tasks) { $tasks } else { 'none' })"
}
function Uninstall {
    $p = Start-Process (Join-Path $Dir 'unins000.exe') -ArgumentList $quiet[0..2] -Wait -PassThru
    Check ($p.ExitCode -eq 0) "the uninstaller ends well (exit $($p.ExitCode))"
    for ($i = 0; $i -lt 60 -and (Test-Path $Dir); $i++) { Start-Sleep -Milliseconds 500 } # it finishes in a copy of itself
}
# The user's PATH as it is stored, with its kind; "none" when there is none.
function UserPath {
    $k = Get-Item "HKCU:\$PathKey" -ErrorAction SilentlyContinue
    if (-not $k -or $k.GetValueNames() -notcontains 'Path') { return 'none' }
    return "$($k.GetValueKind('Path')) $($k.GetValue('Path', '', 'DoNotExpandEnvironmentNames'))"
}
function Entries {
    @(Get-ItemProperty 'HKCU:\Software\Microsoft\Windows\CurrentVersion\Uninstall\*' -ErrorAction SilentlyContinue |
        Where-Object { $_.PSObject.Properties['InstallLocation'] -and $_.InstallLocation -eq "$Dir\" })
}
function Programs {
    foreach ($f in 'PyxForge.exe', 'pyxforge.com', 'git\cmd\git.exe', 'THIRD-PARTY-NOTICES.txt', 'docs\CHANGELOG.md') {
        Check ((Get-FileHash (Join-Path $Stage $f)).Hash -eq (Get-FileHash (Join-Path $Dir $f)).Hash) "$f is the one that was built"
    }
    $v = & (Join-Path $Dir 'pyxforge.com') version
    Check ($v -like "pyxforge $Version *") "it says: $v"
    $g = & (Join-Path $Dir 'git\cmd\git.exe') --version
    Check ($g -like 'git version *') "the Git with it says: $g"
    Check (-not (Test-Path (Join-Path $Dir 'nvim'))) 'there is no nvim folder: the editor is its own'
    $e = @(Entries)
    Check ($e.Count -eq 1 -and $e[0].DisplayVersion -eq $Version) "one entry in Installed apps: $($e.DisplayName -join ', ') ($($e.DisplayVersion -join ', '))"
}

Check (-not (Test-Path $Dir) -and -not (Test-Path $entry)) 'it is not installed yet'
$before = UserPath

# With both boxes ticked.
Install $Setup 'openwith,path'
Programs
$s = (New-Object -ComObject WScript.Shell).CreateShortcut($link)
Check ((Test-Path $link) -and $s.TargetPath -eq "$Dir\PyxForge.exe" -and -not $s.Arguments) 'the Start menu entry starts it, with the Welcome page'
foreach ($m in $menus) {
    $arg = if ($m -like '*Background*') { '%V\.' } else { '%1' }
    $c = (Get-Item -LiteralPath "$m\command" -ErrorAction SilentlyContinue)
    Check ($null -ne $c -and $c.GetValue('') -eq "`"$Dir\PyxForge.exe`" `"$arg`"") "Explorer's menu: $($m -replace '^HKCU:\\Software\\Classes\\')"
}
$now = UserPath
Check ($now.EndsWith($Dir) -and ($before -eq 'none' -or $now.StartsWith($before))) "PATH has $Dir at its end, and all it had before"

# Again, with the boxes empty.
Install $Setup ''
Check (-not ($menus | Where-Object { Test-Path -LiteralPath $_ })) "Explorer's menus are as before"
Check ((UserPath) -ceq $before) 'PATH is as before'

Install $Setup 'openwith,path'
Uninstall
Check (-not (Test-Path $Dir)) 'its folder is gone'
Check (-not (Test-Path $entry) -and -not (Test-Path $link)) 'its entries in Installed apps and in the Start menu are gone'
Check (-not ($menus | Where-Object { Test-Path -LiteralPath $_ })) "its entries in Explorer's menus are gone"
Check ((UserPath) -ceq $before) 'PATH is what it was before the first installation'
Check (Test-Path (Join-Path $Projects 'boot-sector\boot.asm')) 'the projects are still there'

# Over an earlier release.
if ($Old) {
    Install $Old ''
    $was = @(Entries)
    Install $Setup ''
    Programs
    Write-Host "ok   installed over $($was.DisplayName) $($was.DisplayVersion)"
    Uninstall
    Check (-not (Test-Path $Dir) -and -not (Test-Path $entry)) 'uninstalling leaves nothing of either'
}
Write-Host "PyxForge $Version installs, updates and uninstalls."
