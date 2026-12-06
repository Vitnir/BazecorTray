; Inno Setup script for the Windows installer.
; Built by .github/workflows/build.yml:
;   iscc /DAppVersion=<version> /DSourceDir=<dir with BazecorTray.exe> /DOutputDir=<dir> BazecorTray.iss
; Wizard images are resolved relative to this script.
;
; Installs for all users into Program Files (administrator rights required)
; and starts BazecorTray at every user's logon through the Run key in HKLM.

#ifndef AppVersion
  #define AppVersion "0.0.0"
#endif
; Windows version resources accept only numbers: 1.3.0-pr.7 -> 1.3.0,
; 1.4.0+72c75ae -> 1.4.0. Build metadata (+) is removed first, then the
; pre-release suffix (-).
#define VersionCore Copy(AppVersion, 1, Pos("+", AppVersion + "+") - 1)
#define NumericVersion Copy(VersionCore, 1, Pos("-", VersionCore + "-") - 1)

[Setup]
AppId={{6F0B2C4E-8D1A-4C55-9B7E-3A2F1D9C8E41}
AppName=BazecorTray
AppVersion={#AppVersion}
AppPublisher=Lars Faier
AppCopyright=Copyright 2025 Lars Faier
AppPublisherURL=https://github.com/Vitnir/BazecorTray
AppSupportURL=https://github.com/Vitnir/BazecorTray/issues
DefaultDirName={autopf}\BazecorTray
DisableDirPage=yes
DefaultGroupName=BazecorTray
DisableProgramGroupPage=yes
PrivilegesRequired=admin
ArchitecturesAllowed=x64compatible
ArchitecturesInstallIn64BitMode=x64compatible
OutputDir={#OutputDir}
OutputBaseFilename=BazecorTray-{#AppVersion}-windows-amd64-setup
SetupIconFile={#SourceDir}\icon.ico
UninstallDisplayIcon={app}\BazecorTray.exe
Compression=lzma2
SolidCompression=yes
WizardStyle=modern
WizardImageFile=wizard-large-100.bmp,wizard-large-200.bmp
WizardSmallImageFile=wizard-small-100.bmp,wizard-small-200.bmp
DisableWelcomePage=no
; Version information of the setup program itself (file properties).
VersionInfoVersion={#NumericVersion}
VersionInfoProductVersion={#NumericVersion}
VersionInfoProductTextVersion={#AppVersion}
VersionInfoCompany=Lars Faier
VersionInfoCopyright=Copyright 2025 Lars Faier
VersionInfoDescription=BazecorTray Setup
VersionInfoProductName=BazecorTray
; Close a running instance before files are replaced or removed.
CloseApplications=yes
RestartApplications=no

[Files]
Source: "{#SourceDir}\BazecorTray.exe"; DestDir: "{app}"; Flags: ignoreversion
Source: "{#SourceDir}\LICENSE"; DestDir: "{app}"
Source: "{#SourceDir}\NOTICE"; DestDir: "{app}"
Source: "{#SourceDir}\README.MD"; DestDir: "{app}"; DestName: "README.md"

[Icons]
Name: "{autoprograms}\BazecorTray"; Filename: "{app}\BazecorTray.exe"

[Registry]
; Autostart for every user. Removed again on uninstall.
Root: HKLM; Subkey: "Software\Microsoft\Windows\CurrentVersion\Run"; ValueType: string; ValueName: "BazecorTray"; ValueData: """{app}\BazecorTray.exe"""; Flags: uninsdeletevalue

[Run]
Filename: "{app}\BazecorTray.exe"; Description: "Start BazecorTray now"; Flags: nowait postinstall skipifsilent runasoriginaluser
