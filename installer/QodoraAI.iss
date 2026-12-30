; ============================================================================
;  Qodora AI - Offline Model Studio  v1.0.0
;  Inno Setup installer script
;  Designed and Developed by Shiboshree Roy
;  Qodora Software Solution Service, Bangladesh
;
;  Build:  ISCC.exe QodoraAI.iss
;  Output: Output\QodoraAI-Setup-v1.0.0.exe
; ============================================================================

#define MyAppName "Qodora AI"
#define MyAppVersion "1.0.0"
#define MyAppPublisher "Shiboshree Roy / Qodora Software Solution Service"
#define MyAppExeName "QodoraAI.exe"
#define MyAppURL "https://qodora-software-solution-service.xyz"
; Payload = the exact v1.0.0 release folder built earlier (same version).
#define PayloadDir "..\dist\QodoraAI-v1.0.0"

[Setup]
; Stable AppId - never change, so upgrades/uninstall find the same app.
AppId={{8F3A2C41-7B6D-4E91-9A52-51B05EE10000}
AppName={#MyAppName}
AppVersion={#MyAppVersion}
AppVerName={#MyAppName} {#MyAppVersion}
AppPublisher={#MyAppPublisher}
AppPublisherURL={#MyAppURL}
AppSupportURL={#MyAppURL}
AppUpdatesURL={#MyAppURL}
AppCopyright=Copyright (c) 2026 Shiboshree Roy / Qodora Software Solution Service
AppComments=Offline Model Studio - run all your models offline. Designed and Developed by Shiboshree Roy.
VersionInfoVersion=1.0.0.0
VersionInfoProductName={#MyAppName}
VersionInfoProductVersion=1.0.0.0
VersionInfoCompany={#MyAppPublisher}
VersionInfoDescription={#MyAppName} Setup - Offline Model Studio
VersionInfoCopyright=Copyright (c) 2026 Shiboshree Roy
; Per-user install: no admin needed, and the models\ + data\ folders stay
; writable so the user can copy .gguf files in without permission errors.
PrivilegesRequired=lowest
DefaultDirName={localappdata}\Programs\{#MyAppName}
DefaultGroupName={#MyAppName}
DisableProgramGroupPage=yes
AllowNoIcons=yes
LicenseFile=LICENSE.txt
InfoBeforeFile={#PayloadDir}\START-HERE.txt
OutputDir=Output
OutputBaseFilename=QodoraAI-Setup-v1.0.0
SetupIconFile={#PayloadDir}\qodora-ai.ico
UninstallDisplayIcon={app}\{#MyAppExeName}
UninstallDisplayName={#MyAppName} {#MyAppVersion}
WizardImageFile=wizard-image.bmp
WizardSmallImageFile=wizard-small.bmp
WizardStyle=modern
Compression=lzma2/ultra64
SolidCompression=yes
SetupArchitecture=x64
ArchitecturesAllowed=x64compatible
ArchitecturesInstallIn64BitMode=x64compatible
MinVersion=10.0
CloseApplications=yes
RestartApplications=no
; Keep the user's model files and chat history on uninstall (see [Dirs] note).
Uninstallable=yes

[Languages]
Name: "english"; MessagesFile: "compiler:Default.isl"

[Messages]
WelcomeLabel1=Welcome to Qodora AI Setup
WelcomeLabel2=This will install [name/ver] - Offline Model Studio on your computer.%n%nDesigned and Developed by Shiboshree Roy%nQodora Software Solution Service%n%nQodora AI runs all your AI models offline on this PC. No internet needed.%n%nNote: model weights (.gguf files) are not inside this installer. After setup, upload them inside Qodora AI (Upload GGUF button / drag-and-drop) or copy them into the models folder.
FinishedLabel=Setup has finished installing [name] on your computer.%n%nNext step: launch Qodora AI and upload your model .gguf file inside the software (Upload GGUF button or drag-and-drop). Green READY means the model is on this PC.

[Tasks]
Name: "desktopicon"; Description: "Create a &desktop shortcut"; GroupDescription: "Additional shortcuts:"
Name: "launchafter"; Description: "Launch Qodora AI after setup"; GroupDescription: "After setup:"; Flags: checkedonce

[Components]
Name: "main"; Description: "Qodora AI application + bundled llama.cpp engine (required)"; Types: full compact custom; Flags: fixed
Name: "docs"; Description: "Guides (English + Bangla README, About)"; Types: full
Name: "source"; Description: "Source code (Go) for rebuilding the exe"; Types: full

[Dirs]
; Writable folders the app and user need. Uninstall does NOT delete models\
; or data\ contents the user added (GGUF files, history) - Inno only removes
; files it installed, so user model files survive uninstall/upgrade.
Name: "{app}\models"; Permissions: users-modify
Name: "{app}\data"; Permissions: users-modify
Name: "{app}\engines"

[Files]
; --- Main application (same v1.0.0 exe, logo icon embedded) ---
Source: "{#PayloadDir}\QodoraAI.exe"; DestDir: "{app}"; Components: main; Flags: ignoreversion
Source: "{#PayloadDir}\qodora-ai.ico"; DestDir: "{app}"; Components: main; Flags: ignoreversion
Source: "{#PayloadDir}\logo-256.png"; DestDir: "{app}"; Components: main; Flags: ignoreversion
Source: "{#PayloadDir}\START-HERE.txt"; DestDir: "{app}"; Components: main; Flags: ignoreversion
; --- Bundled llama.cpp engine (GGUF runs directly, Ollama optional) ---
Source: "{#PayloadDir}\engines\*"; DestDir: "{app}\engines"; Components: main; Flags: ignoreversion recursesubdirs createallsubdirs
; --- Folder guides (never overwrite a user's edited copies on upgrade) ---
Source: "{#PayloadDir}\models\README.txt"; DestDir: "{app}\models"; Components: main; Flags: ignoreversion onlyifdoesntexist
Source: "{#PayloadDir}\data\README.txt"; DestDir: "{app}\data"; Components: main; Flags: ignoreversion onlyifdoesntexist
; --- Documentation / About ---
Source: "{#PayloadDir}\README.md"; DestDir: "{app}"; Components: docs; Flags: ignoreversion
Source: "{#PayloadDir}\README-BANGLA.md"; DestDir: "{app}"; Components: docs; Flags: ignoreversion
Source: "LICENSE.txt"; DestDir: "{app}"; Components: docs; Flags: ignoreversion
; --- Optional source code ---
Source: "{#PayloadDir}\source\*"; DestDir: "{app}\source"; Components: source; Flags: ignoreversion recursesubdirs createallsubdirs

[Icons]
Name: "{group}\Qodora AI"; Filename: "{app}\{#MyAppExeName}"; WorkingDir: "{app}"; IconFilename: "{app}\qodora-ai.ico"; Comment: "Qodora AI - Offline Model Studio v1.0.0"
Name: "{group}\Qodora AI - Models Folder (.gguf files)"; Filename: "{app}\models"; Comment: "Copy your model .gguf files into this folder"
Name: "{group}\Qodora AI - Guide (English)"; Filename: "{app}\README.md"; Comment: "About Qodora AI - what it does, can do, how to use"
Name: "{group}\Qodora AI - Guide (Bangla)"; Filename: "{app}\README-BANGLA.md"
Name: "{group}\Uninstall Qodora AI"; Filename: "{uninstallexe}"
Name: "{autodesktop}\Qodora AI"; Filename: "{app}\{#MyAppExeName}"; WorkingDir: "{app}"; IconFilename: "{app}\qodora-ai.ico"; Tasks: desktopicon; Comment: "Qodora AI - Offline Model Studio v1.0.0"

[Run]
Filename: "{app}\{#MyAppExeName}"; Description: "Launch Qodora AI now"; WorkingDir: "{app}"; Flags: nowait postinstall skipifsilent; Tasks: launchafter
Filename: "{app}\models"; Description: "Open models folder (copy your .gguf files here)"; Flags: shellexec nowait postinstall skipifsilent unchecked

[UninstallDelete]
; Only app-generated runtime files. User .gguf models and history are kept.
Type: files; Name: "{app}\data\llama-server.log"
Type: dirifempty; Name: "{app}\data\modelfiles"
Type: dirifempty; Name: "{app}\models"
Type: dirifempty; Name: "{app}\data"

[Code]
function InitializeSetup(): Boolean;
begin
  Result := True;
end;

procedure CurStepChanged(CurStep: TSetupStep);
begin
  if CurStep = ssPostInstall then
  begin
    { Nothing to configure: Qodora AI is fully offline and self-contained. }
  end;
end;
