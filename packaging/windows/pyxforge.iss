; Inno Setup script for PyxForge on Windows x64. tools/winpkg stages the files and runs ISCC:
;
;   go run ./tools/winpkg -version 3.0.0
;
; It defines AppVersion (3.0.0, 3.1.0-rc.1), NumericVersion (3.0.0.0), FriendlyVersion ("3.1 RC", as
; people read it), StageDir (the files to install), ExampleDir (examples/boot-sector as committed) and
; OutputDir. Inno Setup 6.6 or later is needed, for the light and dark wizard.
;
; Install per user without administrator rights (all users is offered); nothing is downloaded
; or run during setup. Settings and projects live outside the install folder and survive
; upgrades; uninstalling removes settings only when the user says so.

#ifndef AppVersion
  #error Define AppVersion, NumericVersion, FriendlyVersion, StageDir, ExampleDir and OutputDir (tools/winpkg does).
#endif

#define AppName "PyxForge"
#define AppExe "PyxForge.exe"
; Not "Documents\PyxForge": that is where people clone PyxForge itself.
#define ProjectsDir "{userdocs}\PyxForge Projects"
; Where Windows keeps the user's variables, for path.iss.
#define PathKey "Environment"

[Setup]
; Never change AppId: upgrades and uninstall find earlier installations by it.
AppId={{9737575F-C03A-42D7-AD71-EE54622C28BC}
AppName={#AppName}
AppVersion={#AppVersion}
AppVerName={#AppName} {#FriendlyVersion}
AppPublisher=obstinix
AppPublisherURL=https://pyxforge.obstinix.workers.dev/
AppSupportURL=https://github.com/obstinix/PyxForge/issues
AppUpdatesURL=https://github.com/obstinix/PyxForge/releases
AppCopyright=Copyright obstinix and the PyxForge contributors
VersionInfoVersion={#NumericVersion}
VersionInfoProductVersion={#NumericVersion}
VersionInfoProductTextVersion={#AppVersion}
VersionInfoDescription={#AppName} Setup
DefaultDirName={autopf}\{#AppName}
DefaultGroupName={#AppName}
DisableProgramGroupPage=yes
PrivilegesRequired=lowest
PrivilegesRequiredOverridesAllowed=dialog
ArchitecturesAllowed=x64compatible
ArchitecturesInstallIn64BitMode=x64compatible
MinVersion=10.0.17763
LicenseFile={#StageDir}\LICENSE.txt
SetupIconFile=pyxforge.ico
UninstallDisplayIcon={app}\{#AppExe}
UninstallDisplayName={#AppName} {#FriendlyVersion}
OutputDir={#OutputDir}
OutputBaseFilename=PyxForge-Setup-{#AppVersion}
; PyxForge.exe and pyxforge.com are nearly the same bytes. A dictionary that reaches from one to the
; other packs the second into next to nothing.
Compression=lzma2/max
LZMADictionarySize=65536
LZMAUseSeparateProcess=yes
SolidCompression=yes
; The wizard follows Windows' light or dark mode. tools/appicon draws its pictures, one for each scaling
; from 100 to 250 %.
WizardStyle=modern dynamic
WizardImageFile=wizard\tall-*.png
WizardImageFileDynamicDark=wizard\tall-*.png
WizardSmallImageFile=wizard\small-*.png
WizardSmallImageFileDynamicDark=wizard\small-*.png
DisableWelcomePage=no
; A running PyxForge is closed (and asked to save) before its files are replaced.
CloseApplications=yes
RestartApplications=no
ShowLanguageDialog=no
; Programs started from now on see the changed PATH and the changed menus.
ChangesEnvironment=yes
ChangesAssociations=yes

[Languages]
Name: "english"; MessagesFile: "compiler:Default.isl"

[Messages]
WelcomeLabel2=[name/ver] will be installed on your computer.%n%nIt needs no administrator rights, and setup downloads nothing. Git comes with it; compilers, NASM, GDB and QEMU can be installed from inside {#AppName}.%n%nOver an earlier version, your settings, projects and toolchains are kept.

; After half a minute, when {#AppName} has not closed: it asks about unsaved files, and waits for the answer.
ErrorCloseApplications={#AppName} is still open. If it asks whether to save a file, answer it, or close it yourself; then try again.

[Tasks]
Name: "desktopicon"; Description: "{cm:CreateDesktopIcon}"; GroupDescription: "{cm:AdditionalIcons}"; Flags: unchecked
Name: "openwith"; Description: "Add ""&Open with {#AppName}"" to the menu of files and folders in Explorer"; GroupDescription: "In Windows:"; Flags: unchecked
; The user's own PATH, so not for an installation for all users.
Name: "path"; Description: "Add &pyxforge to your PATH, so that any terminal finds it"; GroupDescription: "In Windows:"; Flags: unchecked; Check: not IsAdminInstallMode

[InstallDelete]
; Git is replaced whole on upgrade, so files a newer version dropped do not linger. The nvim
; folder is the Neovim that releases before 3.0's own editor shipped: removed on upgrade.
Type: filesandordirs; Name: "{app}\nvim"
Type: filesandordirs; Name: "{app}\git"

[Dirs]
; Projects belong to the user: kept on uninstall.
Name: "{#ProjectsDir}"; Flags: uninsneveruninstall

[Files]
; The two programs first and next to each other, for the compression.
Source: "{#StageDir}\PyxForge.exe"; DestDir: "{app}"; Flags: ignoreversion
Source: "{#StageDir}\pyxforge.com"; DestDir: "{app}"; Flags: ignoreversion
Source: "{#StageDir}\*"; Excludes: "\PyxForge.exe,\pyxforge.com"; DestDir: "{app}"; Flags: ignoreversion recursesubdirs createallsubdirs
; The example project is copied once and then belongs to the user: never replaced, never removed.
Source: "{#ExampleDir}\*"; DestDir: "{#ProjectsDir}\boot-sector"; Flags: onlyifdoesntexist uninsneveruninstall recursesubdirs createallsubdirs

[Icons]
; Started without a folder, PyxForge shows its Welcome page, or the last folder when Settings says so.
Name: "{autoprograms}\{#AppName}"; Filename: "{app}\{#AppExe}"; WorkingDir: "{#ProjectsDir}"; Comment: "Edit, build, boot in QEMU and debug with GDB"
Name: "{autodesktop}\{#AppName}"; Filename: "{app}\{#AppExe}"; WorkingDir: "{#ProjectsDir}"; Comment: "Edit, build, boot in QEMU and debug with GDB"; Tasks: desktopicon

[Registry]
; "Open with PyxForge" for a file, a folder and the empty part of an open folder. HKA is the user's part
; of the registry, or the computer's after an installation for all users. The dot after %V keeps a
; drive's own backslash from swallowing the quote.
#define Verb(Place) 'Software\Classes\' + Place + '\shell\' + AppName
Root: HKA; Subkey: "{#Verb('*')}"; ValueType: string; ValueData: "Open with {#AppName}"; Flags: uninsdeletekey; Tasks: openwith
Root: HKA; Subkey: "{#Verb('*')}"; ValueType: string; ValueName: "Icon"; ValueData: """{app}\{#AppExe}"",0"; Tasks: openwith
Root: HKA; Subkey: "{#Verb('*')}"; ValueType: string; ValueName: "MultiSelectModel"; ValueData: "Single"; Tasks: openwith
Root: HKA; Subkey: "{#Verb('*')}\command"; ValueType: string; ValueData: """{app}\{#AppExe}"" ""%1"""; Tasks: openwith
Root: HKA; Subkey: "{#Verb('Directory')}"; ValueType: string; ValueData: "Open with {#AppName}"; Flags: uninsdeletekey; Tasks: openwith
Root: HKA; Subkey: "{#Verb('Directory')}"; ValueType: string; ValueName: "Icon"; ValueData: """{app}\{#AppExe}"",0"; Tasks: openwith
Root: HKA; Subkey: "{#Verb('Directory')}"; ValueType: string; ValueName: "MultiSelectModel"; ValueData: "Single"; Tasks: openwith
Root: HKA; Subkey: "{#Verb('Directory')}\command"; ValueType: string; ValueData: """{app}\{#AppExe}"" ""%1"""; Tasks: openwith
Root: HKA; Subkey: "{#Verb('Directory\Background')}"; ValueType: string; ValueData: "Open with {#AppName}"; Flags: uninsdeletekey; Tasks: openwith
Root: HKA; Subkey: "{#Verb('Directory\Background')}"; ValueType: string; ValueName: "Icon"; ValueData: """{app}\{#AppExe}"",0"; Tasks: openwith
Root: HKA; Subkey: "{#Verb('Directory\Background')}\command"; ValueType: string; ValueData: """{app}\{#AppExe}"" ""%V\."""; Tasks: openwith
; An installation over this one with the box empty takes them out again.
Root: HKA; Subkey: "{#Verb('*')}"; ValueType: none; Flags: deletekey dontcreatekey; Tasks: not openwith
Root: HKA; Subkey: "{#Verb('Directory')}"; ValueType: none; Flags: deletekey dontcreatekey; Tasks: not openwith
Root: HKA; Subkey: "{#Verb('Directory\Background')}"; ValueType: none; Flags: deletekey dontcreatekey; Tasks: not openwith

[Run]
Filename: "{app}\{#AppExe}"; WorkingDir: "{#ProjectsDir}"; Description: "{cm:LaunchProgram,{#AppName}}"; Flags: nowait postinstall skipifsilent

#include "path.iss"

[Code]
procedure CurStepChanged(CurStep: TSetupStep);
begin
  if CurStep = ssInstall then
    PlanPath(ExpandConstant('{app}'), WizardIsTaskSelected('path'));
end;

// Settings, caches and toolchains live in the user's profile, not in {app}. They are
// removed only when the user asks; a silent uninstall keeps them.
procedure CurUninstallStepChanged(CurUninstallStep: TUninstallStep);
begin
  if CurUninstallStep = usUninstall then
    ForgetPath;
  if (CurUninstallStep = usPostUninstall) and not UninstallSilent then
  begin
    if MsgBox('Also delete your {#AppName} settings, caches and the toolchains that {#AppName} installed?' + #13#10 + #13#10 +
              'Your projects (Documents\PyxForge Projects and any other folders you opened) are not touched.',
              mbConfirmation, MB_YESNO or MB_DEFBUTTON2) = IDYES then
    begin
      DelTree(ExpandConstant('{userappdata}\PyxForge'), True, True, True);
      DelTree(ExpandConstant('{userappdata}\fyne\io.github.obstinix.pyxforge'), True, True, True);
      DelTree(ExpandConstant('{localappdata}\PyxForge'), True, True, True);
      DelTree(ExpandConstant('{localappdata}\pyxforge-data'), True, True, True);
    end;
  end;
end;
