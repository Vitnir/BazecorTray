; Inno Setup script for the Windows installer.
; Built by .github/workflows/build.yml:
;   iscc /DAppVersion=<version> /DSourceDir=<dir with BazecorTray.exe> /DOutputDir=<dir> BazecorTray.iss
;
; Installs for all users into Program Files (administrator rights required)
; and starts BazecorTray at every user's logon through the Run key in HKLM.

#ifndef AppVersion
  #define AppVersion "0.0.0"
#endif

[Setup]
AppId={{6F0B2C4E-8D1A-4C55-9B7E-3A2F1D9C8E41}
AppName=BazecorTray
AppVersion={#AppVersion}
AppPublisher=Vitnir
AppPublisherURL=https://github.com/Vitnir/BazecorTray
AppSupportURL=https://github.com/Vitnir/BazecorTray/issues
DefaultDirName={autopf}\BazecorTray
DisableDirPage=yes
DefaultGroupName=BazecorTray
DisableProgramGroupPage=yes
PrivilegesRequired=admin
ArchitecturesAllowed=x64compatible
ArchitecturesInstallIn64BitMode=x64compatible
LicenseFile={#SourceDir}\LICENSE
OutputDir={#OutputDir}
OutputBaseFilename=BazecorTray-{#AppVersion}-windows-amd64-setup
SetupIconFile={#SourceDir}\icon.ico
UninstallDisplayIcon={app}\BazecorTray.exe
Compression=lzma2
SolidCompression=yes
WizardStyle=modern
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
