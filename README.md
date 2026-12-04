# Rust Tattoo

Place an image on the character in Rust’s tattoo editor and paint it using the on-screen brush and palette. Built for Windows 11, with English and Korean controls.

Rust 문신 편집기에서 사진이나 도안을 캐릭터 위에 스티커처럼 배치하고, 게임 브러시와 팔레트로 그리는 Windows 11 프로그램입니다. 한국어와 영어를 지원합니다.

## Download · 다운로드

[Windows 11 releases · Windows 11 다운로드](https://github.com/Trophy198/rust-tattoo/releases/latest)

| PC | Package |
| --- | --- |
| Intel / AMD | Win11-x64.zip |
| Windows on Arm | Win11-arm64.zip |

Extract the ZIP and open **RustTattoo.exe**. Each ZIP includes three sample designs and the illustrated guide. Choose **한국어 / English** in the Language selector above the paint settings. On first launch the app follows the Windows display language for Korean and uses English elsewhere. It remembers your choice.

ZIP을 풀고 **RustTattoo.exe**를 실행하세요. 샘플 도안 세 장과 그림 사용법이 들어 있습니다. 그리기 설정 옆의 **언어 / Language**에서 바로 바꿀 수 있습니다. 첫 실행은 Windows 표시 언어를 기준으로 하며 이후에는 선택한 언어로 열립니다.

## Quick start · 사용 순서

| Step | English | 한국어 |
| --- | --- | --- |
| 1 | Open a PNG or JPEG, then enable hotkeys. | PNG·JPEG를 열고 게임 단축키를 켭니다. |
| 2 | Open Rust's tattoo editor in a window or borderless window. Expand BRUSH and, for color mode, COLOUR. | 창 모드나 테두리 없는 창에서 문신 편집기를 열고 BRUSH를 펼칩니다. 컬러 모드에서는 COLOUR도 펼칩니다. |
| 3 | Press **F7** and drag the sticker onto the character. Edge handles stretch, corners keep the ratio, and the yellow handle rotates. | **F7**로 도안을 열고 모델 위에 놓습니다. 변 손잡이로 가로·세로를 늘리고 모서리로 비율을 유지하며 노란 손잡이로 회전합니다. |
| 4 | Use **F9** to check the outline, **F8** to paint, and **F10 / Esc** to stop. Review the result in Rust and choose **Save Changes**. | **F9**로 테두리를 확인하고 **F8**로 그립니다. **F10 / Esc**는 중단입니다. 결과를 확인하고 게임에서 직접 저장합니다. |

**F5 · Resume / 이어 그리기**

If the mouse moves, or you pause with F10 / Esc, release the mouse buttons and press F5 in the same Rust tattoo editor. Completed strokes are skipped. An interrupted stroke resumes at the last point sent to the game. Keep the camera, model pose and sticker placement unchanged. Keep the same ink in single-ink modes; color mode reselects the required ink. F8 starts over. Closing the app or disabling hotkeys clears the checkpoint.

마우스를 움직여 멈췄거나 F10 / Esc로 일시정지했다면, 마우스 버튼을 놓고 같은 Rust 문신 편집기에서 F5를 누르세요. 완료한 획은 건너뛰고 끊긴 획은 마지막으로 입력한 지점에서 잇습니다. 카메라와 모델 자세, 도안 배치를 유지하세요. 단색은 같은 잉크를 유지하고 컬러는 필요한 잉크를 다시 선택합니다. F8은 처음부터 그립니다. 이어 그리기 기록은 앱을 닫거나 단축키를 끄면 해제됩니다.

The app detects partially filled BRUSH sliders automatically. **F4** is available for optional calibration.

BRUSH 막대가 일부만 채워진 경우에도 자동으로 인식합니다. 위치를 직접 보정하고 싶을 때는 **F4**를 사용할 수 있습니다.

[English guide](Guide.en.txt) · [한국어 사용법](사용법.txt)

## Build · 빌드

Go 1.25 or newer. The application uses the Go standard library and Win32 APIs. Run the tests on the host, then cross-build either Windows architecture. Go 1.25 이상에서 아래 명령으로 테스트하고 빌드할 수 있습니다.

```powershell
go test ./...
$env:CGO_ENABLED = "0"
$env:GOOS = "windows"
$env:GOARCH = "amd64" # or arm64
go build -trimpath -ldflags="-s -w -H=windowsgui" -o RustTattoo.exe .
```
