Unicode true
Name "DiscreetFS Preview"
OutFile "${INSTALLER}"
InstallDir "$LOCALAPPDATA\Programs\DiscreetFS Preview"
RequestExecutionLevel user

!define UNINSTALL_KEY "Software\Microsoft\Windows\CurrentVersion\Uninstall\DiscreetFSPreview"

InstallDirRegKey HKCU "${UNINSTALL_KEY}" "InstallLocation"

Page directory
Page instfiles
UninstPage uninstConfirm
UninstPage instfiles

Section
  SetOutPath "$INSTDIR"
  File "/oname=discreetfs.exe" "${BINARY}"
  File "/oname=LICENSE.txt" "LICENSES\GPL-3.0-or-later.txt"
  WriteUninstaller "$INSTDIR\uninstall.exe"
  CreateShortCut "$SMPROGRAMS\DiscreetFS Preview.lnk" "$SYSDIR\cmd.exe" '/K ""$INSTDIR\discreetfs.exe""'
  WriteRegStr HKCU "${UNINSTALL_KEY}" "DisplayName" "DiscreetFS Preview"
  WriteRegStr HKCU "${UNINSTALL_KEY}" "InstallLocation" "$INSTDIR"
  WriteRegStr HKCU "${UNINSTALL_KEY}" "DisplayVersion" "${VERSION}"
  WriteRegStr HKCU "${UNINSTALL_KEY}" "UninstallString" '"$INSTDIR\uninstall.exe"'
SectionEnd

Section "Uninstall"
  Delete "$SMPROGRAMS\DiscreetFS Preview.lnk"
  Delete "$INSTDIR\discreetfs.exe"
  Delete "$INSTDIR\LICENSE.txt"
  Delete "$INSTDIR\uninstall.exe"
  RMDir "$INSTDIR"
  DeleteRegKey HKCU "${UNINSTALL_KEY}"
SectionEnd
