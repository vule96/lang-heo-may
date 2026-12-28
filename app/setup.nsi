; Bộ cài Windows, build.sh gọi sau khi có tệp exe. Cùng kiểu với hai game Chiếu Hết và Giáp Chiến: cài cho riêng người đang dùng máy,
; không hỏi quyền quản trị, có biểu tượng ở màn hình chính và menu Start, gỡ được trong Cài đặt của Windows.
; Cài đè lên bản cũ hay gỡ đi thì nông trại đã lưu vẫn còn, vì chúng nằm ở %AppData%\LangHeoMay.
;   makensis -DVERSION=1.2.3 -DVERSION4=1.2.3.0 -DSOURCE=game.exe -DLICENSES=giấy-phép.txt -DOUT=nơi-ghi.exe setup.nsi
Unicode true
!include "MUI2.nsh"
!include "LogicLib.nsh"
!include "x64.nsh"

!define APP "Làng Heo May"
!define DIR "Lang Heo May"
!define EXE "Lang Heo May.exe"
!define UNINSTALLER "Go cai dat.exe"
!define KEY "Software\Microsoft\Windows\CurrentVersion\Uninstall\vn.vule.langheomay"
!define RUNNING "LangHeoMay.Running" ; khớp với running trong cmd/heomay/alone_windows.go

Name "${APP}"
OutFile "${OUT}"
InstallDir "$LOCALAPPDATA\Programs\${DIR}"
RequestExecutionLevel user
SetCompressor /SOLID lzma
BrandingText "${APP} ${VERSION}"

!define MUI_ICON "../cmd/heomay/heomay.ico"
!define MUI_UNICON "../cmd/heomay/heomay.ico"
!define MUI_WELCOMEFINISHPAGE_BITMAP "side.bmp" ; art/bo_cai.py vẽ ra
!define MUI_FINISHPAGE_RUN "$INSTDIR\${EXE}"
!insertmacro MUI_PAGE_INSTFILES
!insertmacro MUI_PAGE_FINISH
!insertmacro MUI_UNPAGE_CONFIRM
!insertmacro MUI_UNPAGE_INSTFILES
!insertmacro MUI_LANGUAGE "Vietnamese"

VIProductVersion "${VERSION4}"
VIAddVersionKey /LANG=1066 "ProductName" "${APP}"
VIAddVersionKey /LANG=1066 "FileDescription" "Bộ cài ${APP}"
VIAddVersionKey /LANG=1066 "FileVersion" "${VERSION}"
VIAddVersionKey /LANG=1066 "ProductVersion" "${VERSION}"
VIAddVersionKey /LANG=1066 "LegalCopyright" "Vu Le"

; Game đang mở thì Windows không cho ghi đè hay xóa tệp exe: đợi người chơi thoát ra đã.
!macro WaitForExit
  ${Do}
    System::Call 'kernel32::OpenMutex(i 0x100000, i 0, t "${RUNNING}") p .r0'
    ${If} $0 = 0
      ${Break}
    ${EndIf}
    System::Call 'kernel32::CloseHandle(p r0)'
    MessageBox MB_RETRYCANCEL|MB_ICONEXCLAMATION "${APP} đang mở. Thoát game rồi bấm Retry (Thử lại)." /SD IDCANCEL IDRETRY +2
    Abort
  ${Loop}
!macroend

Function .onInit
  ${IfNot} ${RunningX64}
    MessageBox MB_ICONSTOP "Game cần Windows 64-bit."
    Abort
  ${EndIf}
  !insertmacro WaitForExit
FunctionEnd

Function un.onInit
  !insertmacro WaitForExit
FunctionEnd

Section
  SetOutPath "$INSTDIR"
  File "/oname=${EXE}" "${SOURCE}"
  File "${LICENSES}"
  WriteUninstaller "$INSTDIR\${UNINSTALLER}"
  CreateShortCut "$SMPROGRAMS\${APP}.lnk" "$INSTDIR\${EXE}"
  CreateShortCut "$DESKTOP\${APP}.lnk" "$INSTDIR\${EXE}"

  WriteRegStr HKCU "${KEY}" "DisplayName" "${APP}"
  WriteRegStr HKCU "${KEY}" "DisplayVersion" "${VERSION}"
  WriteRegStr HKCU "${KEY}" "Publisher" "Vu Le"
  WriteRegStr HKCU "${KEY}" "DisplayIcon" "$INSTDIR\${EXE}"
  WriteRegStr HKCU "${KEY}" "InstallLocation" "$INSTDIR"
  WriteRegStr HKCU "${KEY}" "UninstallString" '"$INSTDIR\${UNINSTALLER}"'
  SectionGetSize 0 $0
  WriteRegDWORD HKCU "${KEY}" "EstimatedSize" $0
  WriteRegDWORD HKCU "${KEY}" "NoModify" 1
  WriteRegDWORD HKCU "${KEY}" "NoRepair" 1
SectionEnd

Section "Uninstall"
  Delete "$INSTDIR\${EXE}"
  Delete "$INSTDIR\THIRD-PARTY-LICENSES.txt"
  Delete "$INSTDIR\${UNINSTALLER}"
  RMDir "$INSTDIR"
  Delete "$SMPROGRAMS\${APP}.lnk"
  Delete "$DESKTOP\${APP}.lnk"
  DeleteRegKey HKCU "${KEY}"
SectionEnd
