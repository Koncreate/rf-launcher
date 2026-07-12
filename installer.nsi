!define PRODUCT_NAME "Rhodesian Front Launcher"
!define PRODUCT_EXE "launcher.exe"
!define PRODUCT_VERSION "0.2.0"
OutFile "RhodesianFrontLauncher-Setup.exe"
InstallDir "$PROGRAMFILES64\Rhodesian Front Launcher"
Page directory
Page instfiles

Section
  SetOutPath "$INSTDIR"
  File "bin\${PRODUCT_EXE}"
  CreateShortCut "$DESKTOP\${PRODUCT_NAME}.lnk" "$INSTDIR\${PRODUCT_EXE}"
  WriteRegStr HKLM "SOFTWARE\${PRODUCT_NAME}" "InstallDir" "$INSTDIR"
SectionEnd

Section "uninstall"
  Delete "$INSTDIR\${PRODUCT_EXE}"
  RMDir "$INSTDIR"
  Delete "$DESKTOP\${PRODUCT_NAME}.lnk"
  DeleteRegKey HKLM "SOFTWARE\${PRODUCT_NAME}"
SectionEnd