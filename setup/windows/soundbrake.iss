; ============================================================================
;  SoundBrake — Inno Setup Script
;  Run via:  setup\windows\build.bat   (from the project root)
; ============================================================================

#define AppName      "SoundBrake"
#define AppVersion   "1.0.0"
#define AppPublisher "SoundBrake"
#define AppURL       "https://github.com/eneswritescode/soundbrake"
#define AppExeName   "soundbrake.exe"
#define AppID        "{{A3F1B2C4-D5E6-47F8-9012-3456789ABCDE}"

[Setup]
AppId={#AppID}
AppName={#AppName}
AppVersion={#AppVersion}
AppVerName={#AppName} {#AppVersion}
AppPublisher={#AppPublisher}
AppPublisherURL={#AppURL}
AppSupportURL={#AppURL}
AppUpdatesURL={#AppURL}
DefaultDirName={autopf}\{#AppName}
DisableProgramGroupPage=yes
LicenseFile=..\..\assets\LICENSE.txt
OutputDir=Output
OutputBaseFilename=SoundBrake-Setup-{#AppVersion}
SetupIconFile=..\..\assets\icon.ico
WizardImageFile=..\..\assets\wizard_banner.bmp
WizardSmallImageFile=..\..\assets\wizard_small.bmp
Compression=lzma2/ultra64
SolidCompression=yes
WizardStyle=modern
PrivilegesRequired=lowest
PrivilegesRequiredOverridesAllowed=dialog
UninstallDisplayIcon={app}\{#AppExeName}
UninstallDisplayName={#AppName}
VersionInfoVersion={#AppVersion}
VersionInfoCompany={#AppPublisher}
VersionInfoDescription=SoundBrake - Hearing Protection Monitor
VersionInfoCopyright=© 2026 {#AppPublisher}
MinVersion=10.0
ArchitecturesInstallIn64BitMode=x64compatible
ArchitecturesAllowed=x64compatible

; Write the selected language into the registry so the app can read it.
[Registry]
Root: HKCU; Subkey: "Software\SoundBrake"; ValueType: string; \
    ValueName: "Language"; ValueData: "{language}"; Flags: createvalueifdoesntexist

[Languages]
Name: "english";    MessagesFile: "compiler:Default.isl"
Name: "turkish";    MessagesFile: "compiler:Languages\Turkish.isl"
Name: "german";     MessagesFile: "compiler:Languages\German.isl"
Name: "french";     MessagesFile: "compiler:Languages\French.isl"
Name: "spanish";    MessagesFile: "compiler:Languages\Spanish.isl"
Name: "italian";    MessagesFile: "compiler:Languages\Italian.isl"
Name: "russian";    MessagesFile: "compiler:Languages\Russian.isl"
Name: "portuguese"; MessagesFile: "compiler:Languages\BrazilianPortuguese.isl"
Name: "dutch";      MessagesFile: "compiler:Languages\Dutch.isl"
Name: "polish";     MessagesFile: "compiler:Languages\Polish.isl"
Name: "japanese";   MessagesFile: "compiler:Languages\Japanese.isl"
Name: "korean";     MessagesFile: "compiler:Languages\Korean.isl"
; ChineseSimplified.isl is bundled locally — not included in Inno Setup 6 by default
Name: "chinese";    MessagesFile: "Languages\ChineseSimplified.isl"

[Tasks]
Name: "desktopicon"; Description: "{cm:CreateDesktopIcon}"; GroupDescription: "{cm:AdditionalIcons}"

[Files]
; Main executable — compiled by build.bat before ISCC is called
Source: "..\..\soundbrake.exe"; DestDir: "{app}"; Flags: ignoreversion

; Icon file for toast notifications (notification_windows.go looks for icon.ico next to the EXE)
Source: "..\..\assets\icon.ico";  DestDir: "{app}"; Flags: ignoreversion

[Icons]
Name: "{autoprograms}\{#AppName}"; Filename: "{app}\{#AppExeName}"
Name: "{autodesktop}\{#AppName}";  Filename: "{app}\{#AppExeName}"; Tasks: desktopicon

[Run]
; Launch SoundBrake after install (non-elevated, no console window)
Filename: "{app}\{#AppExeName}"; \
    Description: "{cm:LaunchProgram,{#StringChange(AppName, '&', '&&')}}"; \
    Flags: nowait postinstall skipifsilent shellexec

[UninstallRun]
; Kill any running instance before uninstalling
Filename: "taskkill.exe"; Parameters: "/f /im {#AppExeName}"; Flags: runhidden; RunOnceId: "KillApp"

[UninstallDelete]
; Clean up the silence persistence file written by the app
Type: files; Name: "{userappdata}\SoundBrake\silence.dat"
Type: files; Name: "{userappdata}\SoundBrake\soundbrake.log"
Type: files; Name: "{userappdata}\SoundBrake\soundbrake.log.old"
Type: dirifempty; Name: "{userappdata}\SoundBrake"

[Code]
// Kill any running instance before the installer overwrites the EXE.
function InitializeSetup(): Boolean;
var
  RC: Integer;
begin
  Exec('taskkill.exe', '/f /im {#AppExeName}', '', SW_HIDE, ewWaitUntilTerminated, RC);
  Result := True;
end;

// Remove the startup registry entry on uninstall (the app may have written it).
procedure CurUninstallStepChanged(CurUninstallStep: TUninstallStep);
begin
  if CurUninstallStep = usPostUninstall then
    RegDeleteValue(HKCU, 'Software\Microsoft\Windows\CurrentVersion\Run', '{#AppName}');
end;
