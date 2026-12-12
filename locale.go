package main

import "strings"

type language string

const (
	korean  language = "ko"
	english language = "en"
)

var currentLanguage = korean

// Use the Windows display language until the user chooses one explicitly.
func preferredLanguage(saved string, windowsLanguage uint16) language {
	switch language(strings.TrimSpace(saved)) {
	case english:
		return english
	case korean:
		return korean
	}
	if windowsLanguage&0x3ff == 0x12 {
		return korean
	}
	return english
}

func tr(message string) string {
	if currentLanguage == english {
		if text, ok := englishText[message]; ok {
			return text
		}
	}
	return message
}

// Keep sentinel identity stable while resolving its language when displayed.
type messageError string

func (e messageError) Error() string { return tr(string(e)) }

var englishText = map[string]string{
	"F5 이어 그리기 단축키가 사용 중입니다. 다른 앱의 F5를 해제한 뒤 단축키를 다시 켜세요.": "F5 is in use. Free it in the other app and enable hotkeys again.",
	"이어 그릴 작업이 없습니다. F8로 시작하세요.":                           "No paused painting. Press F8 to start.",
	"도안이나 배치가 바뀌었습니다. 원래 설정으로 되돌려 F5를 누르거나, F8로 새로 시작하세요.": "The design or placement changed. Restore the settings and press F5, or start fresh with F8.",
	"모든 획을 마쳤습니다. 게임에서 결과를 확인하세요.":                         "All strokes are complete. Check the result in Rust.",
	"게임 편집기 배치 또는 팔레트가 달라졌습니다. 원래 화면으로 되돌려 F5를 누르세요.":      "The editor layout or palette changed. Restore the original view and press F5.",
	"  ·  F5 이어 그리기":                                                 "  ·  F5 to resume",
	"일시정지 · 같은 화면에서 F5로 이어 그리기":                                      "Paused · Press F5 in the same view to resume",
	"게임 브러시 · 슬라이더 위치   Size %d%%     Spacing %d%%     Opacity %d%%": "Brush sliders   Size %d%%     Spacing %d%%     Opacity %d%%",
	"BRUSH 세 줄의 위치를 찾지 못했습니다. 오른쪽의 막대와 숫자가 모두 보일 때 다시 시도하세요.":        "Couldn't locate the three BRUSH sliders. Try again when all three bars and values are visible.",
	"오른쪽 BRUSH 안에서 세 위치를 다시 지정하세요.":                                  "Mark all three points inside the BRUSH panel on the right.",
	"SIZE 막대 양끝은 같은 높이로, 세 번째 점은 아래 OPACITY 숫자 가운데로 지정하세요.":          "Mark both ends of SIZE at the same height, then the center of the OPACITY number below.",
	"세 번째 점을 OPACITY 숫자 가운데에 지정하세요.":                                 "Mark the center of the OPACITY number.",
	"%s 숫자를 읽지 못했습니다. 세 번째 점은 OPACITY 막대 오른쪽에 표시된 숫자 가운데입니다.":        "Couldn't read %s. The third point is the center of the number to the right of OPACITY.",
	"마우스 버튼을 놓고 커서만 올린 뒤 F4를 누르세요.":                                  "Release the mouse buttons, hover over the point, then press F4.",
	"오른쪽 BRUSH의 막대 위에 커서를 놓고 F4를 누르세요.":                              "Hover over a slider in the BRUSH panel on the right and press F4.",
	"2/3  SIZE 막대 오른쪽 끝(숫자 직전)에서 F4":                                 "2/3  Press F4 at the right end of SIZE, just before the number.",
	"2/3  첫 점과 같은 높이의 SIZE 막대 오른쪽 끝에서 F4":                            "2/3  Mark the right end of SIZE, level with the first point. Press F4.",
	"3/3  OPACITY 오른쪽 숫자 가운데에서 F4":                                   "3/3  Press F4 over the center of the OPACITY number.",
	" SIZE 왼쪽 끝에서 F4로 다시 시작하세요.":                                     " Press F4 at the left end of SIZE to start again.",
	"브러시 위치 지정 완료 · F7 배치 / F8 그리기":                                  "Brush positions saved · F7 to place / F8 to paint",
	"브러시 숫자 영역을 읽지 못했습니다":                                            "Couldn't read the brush value",
	"%s 숫자를 읽지 못했습니다. F4로 브러시 위치를 다시 지정하세요.":                         "Couldn't read %s. Press F4 to mark the brush positions again.",
	"%s가 설정 직후 달라졌습니다. 값을 확인하고 F8로 다시 시도하세요.":                        "%s changed after adjustment. Check the value and press F8 to retry.",
	"%s 막대 위치가 가려졌거나 게임 창이 바뀌었습니다.":                                  "The %s slider is covered or the game window has changed.",
	"%s 숫자가 계속 변합니다. 마우스를 놓고 다시 시도하세요.":                              "%s keeps changing. Release the mouse and try again.",
	"%s 막대를 양끝으로 움직였지만 숫자가 그대로입니다. F4로 막대 양끝을 다시 지정하세요.":             "%s stayed the same at both ends. Press F4 to mark the slider again.",
	"%s 숫자가 최댓값에서 바뀌지 않았습니다. F4로 막대 양끝을 다시 지정하세요.":                   "%s stayed at maximum. Press F4 to mark the slider again.",
	"사진 자르기":       "Crop image",
	"자르기를 취소했습니다.": "Crop canceled.",
	"자르기 취소":       "Cancel crop",
	"왼쪽 원본 사진에서 사용할 부분을 드래그하세요. 버튼을 놓으면 적용됩니다.": "Drag over the part of the image you want to use. Release to apply the crop.",
	"사진 전체를 사용합니다.": "Using the whole image.",
	"선택한 부분을 도안에 적용했습니다. ‘원본 전체’로 되돌릴 수 있습니다.": "Crop applied. Select Full image to restore the original.",
	"%d시간 %02d분 %02d초": "%dh %02dm %02ds",
	"%d분 %02d초":        "%dm %02ds",
	"%d초":              "%ds",
	"게임 단축키 켜기":        "Enable hotkeys",
	"단축키를 껐습니다.":       "Hotkeys disabled.",
	"F%d 단축키를 등록할 수 없습니다. 다른 프로그램의 단축키를 해제한 뒤 다시 시도하세요.": "F%d is already in use. Release the shortcut in the other app and try again.",
	"게임 단축키 끄기": "Disable hotkeys",
	"Rust 문신 편집기에서 F7을 눌러 스티커를 띄우세요.":                           "Press F7 in the Rust tattoo editor to open the sticker.",
	"일부 크기 단축키가 사용 중입니다. 앱의 가로·세로 입력란을 사용하세요.":                  "Some resize shortcuts are in use. Enter the width and height in the app.",
	"F4 위치 지정 단축키가 사용 중입니다. 다른 프로그램의 F4 단축키를 해제하고 단축키를 다시 켜세요.": "F4 is in use. Release it in the other app, then enable hotkeys again.",
	"게임의 모델 영역을 찾지 못했습니다.":                                      "Couldn't locate the character area.",
	"스티커를 드래그해 맞춘 뒤 F8로 그리세요.":                                  "Drag the sticker into place, then press F8 to paint.",
	"커서를 Rust 게임 화면 안에 놓으세요.":                                   "Move the cursor inside the Rust game window.",
	"첫 모서리를 기록했습니다. 반대쪽 모서리에서 F7을 누르세요.":                        "First corner saved. Press F7 at the opposite corner.",
	"현재 게임 창에서 F6으로 첫 모서리를 다시 지정하세요.":                           "Press F6 to mark the first corner in this game window again.",
	"BRUSH 미인식 · 세 줄이 보이면 다시 시도하세요.":                            "BRUSH not found · Try again with all three sliders visible.",
	"게임에서 F7로 스티커를 먼저 띄우세요.":                                    "Press F7 in the game to open the sticker first.",
	"영역을 지정한 Rust 창으로 돌아가세요. 창 크기나 위치가 바뀌었다면 다시 지정하세요.":         "Return to the selected Rust window. If it moved or resized, place the sticker again.",
	"마우스 왼쪽 버튼을 놓고 다시 시작하세요.":                                   "Release the left mouse button and try again.",
	"칠할 부분이 없습니다. 밝기 기준이나 반전 설정을 바꾸세요.":                         "Nothing to paint. Adjust the threshold or invert the selected tones.",
	"선택 영역이 화면을 벗어났습니다. 다시 지정하세요.":                              "The selection is outside the screen. Place it again.",
	"입력 타이머를 시작할 수 없습니다.":                                       "Couldn't start the input timer.",
	"버튼 해제 입력을 보내지 못했습니다. 마우스 왼쪽 버튼을 직접 눌렀다 떼세요.":               "Couldn't release the mouse button. Click and release the left button.",
	"작업을 중단했습니다.":                                               "Stopped.",
	"게임 창이 바뀌어 중단했습니다.":                                         "Stopped because the game window changed.",
	"위치 확인을 마쳤습니다. 도안과 브러시를 확인한 뒤 F8로 그리세요.":                    "Outline checked. Check the design and brush, then press F8 to paint.",
	"그리기를 마쳤습니다. 게임에서 결과를 확인한 뒤 직접 저장하세요.":                      "Painting finished. Check the result and select Save Changes in Rust.",
	"사진에서 범위를 드래그하거나 자르기를 취소한 뒤 단축키를 사용하세요.":                    "Finish or cancel the crop before using game hotkeys.",
	"브러시 위치 지정 중입니다. F4로 다음 점을 지정하거나 F10으로 취소하세요.":              "Marking brush positions. Press F4 for the next point or F10 to cancel.",
	"게임에서 선택한 잉크의 흰 테두리를 확인하지 못해 중단했습니다.":                       "Stopped because the selected ink's white outline could not be verified.",
	"작업 중 선택된 잉크가 바뀌어 중단했습니다.":                                  "Stopped because the selected ink changed during painting.",
	"Rust 게임 창을 활성화하세요.":                                        "Bring the Rust game window to the foreground.",
	"RustClient.exe 게임 창에서 단축키를 누르세요.":                          "Use this shortcut inside the RustClient.exe game window.",
	"게임 창 위치를 읽지 못했습니다.":                                        "Couldn't read the game window position.",
	"마우스 위치가 화면을 벗어났습니다.":                                       "The mouse position is outside the screen.",
	"Windows가 마우스 입력을 전달하지 못했습니다.":                              "Windows couldn't send the mouse input.",
	"이미지 (PNG, JPEG)":    "Images (PNG, JPEG)",
	"모든 파일":              "All files",
	"파일 선택 창을 열지 못했습니다.": "Couldn't open the file picker.",
	"미리보기 창을 열 수 없습니다. F9로 위치를 확인하세요.":                              "Couldn't open the preview. Use F9 to check the outline.",
	"미리보기를 띄우지 못했습니다. F9로 위치를 확인하세요.":                               "Couldn't display the preview. Use F9 to check the outline.",
	"컬러 자동 선택에 필요한 COLOUR 4×8 색판을 읽지 못했습니다. 오른쪽 색판을 펼친 뒤 F8을 누르세요.": "Couldn't read the 4×8 COLOUR palette. Expand it on the right and press F8.",
	"크기는 1 이상의 픽셀 수로 입력하세요.":                                        "Enter a size of at least one pixel.",
	"Windows가 표현할 수 있는 픽셀 범위를 넘었습니다.":                               "The dimensions exceed the Windows pixel range.",
	"48 MB 이하의 이미지를 선택하세요.":                                         "Choose an image of 48 MB or less.",
	"PNG 또는 JPEG 파일을 읽을 수 없습니다.":                                    "Couldn't read the PNG or JPEG file.",
	"1,200만 픽셀 이하의 이미지를 선택하세요.":                                     "Choose an image of 12 megapixels or less.",
	"예상 총시간  ":              "Estimated time  ",
	"놓으면 예상 시간 갱신":          "Release to update the estimate",
	"그리는 중":                 "Painting",
	"시작 대기":                 "Starting",
	"브러시 조절":                "Adjusting brush",
	"테두리 확인":                "Checking outline",
	"잉크 %d/%d":              "Ink %d/%d",
	"%s · %d%% · 남은 시간 %s":  "%s · %d%% · %s left",
	"   F10 / Esc 중단":       "   F10 / Esc to stop",
	"%v 왼쪽 버튼을 직접 눌렀다 떼세요.": "%v Click and release the left mouse button.",
	"커서 위치가 달라져 중단했습니다.":    "Stopped because the cursor moved.",
	"그릴 위치를 다른 창이 가리거나 게임 영역을 벗어났습니다.":                     "Another window covers the target, or the point is outside the game.",
	"게임 화면 색상을 읽지 못했습니다. Rust를 창 모드 또는 테두리 없는 창으로 열어 주세요.": "Couldn't capture the game. Run Rust in windowed or borderless mode.",
	"Rust 문신 편집기 창으로 돌아가세요.":                               "Return to the Rust tattoo editor.",
	"Rust 창이 바뀌어 브러시 설정을 중단했습니다.":                          "Brush adjustment stopped because the Rust window changed.",
	"Windows가 표현할 수 있는 양의 픽셀 수를 입력하세요.":                    "Enter a positive pixel count within the Windows range.",
	"크기를 적용했습니다. Rust에서 F7을 누르면 도안이 보입니다.":                 "Size applied. Press F7 in Rust to view the design.",
	"Rust에서 F7을 누르면 이 크기로 스티커가 열립니다.":                      "Press F7 in Rust to open the sticker at this size.",
	"가로와 세로에 양의 정수를 입력하세요.":                                "Enter positive whole numbers for width and height.",
	"Rust 화면에서 F7로 스티커를 먼저 여세요.":                           "Press F7 in Rust to open the sticker first.",
	"도안 중심을 모델 위에 다시 지정하세요.":                               "Place the center of the design on the character again.",
	"각도를 숫자로 입력하세요. 예: -27.5":                              "Enter a numeric angle, such as -27.5.",
	"방향을 적용했습니다. Rust에서 F7로 확인하세요.":                        "Orientation applied. Press F7 in Rust to check it.",
	"Windows 화면 컨트롤을 만들 수 없습니다.":                           "Couldn't create a Windows control.",
	"문신 도안":      "Tattoo design",
	"원본 전체":      "Full image",
	"이미지 열기…":    "Open image…",
	"컬러 번개 예제":   "Lightning sample",
	"그리기 설정":     "Paint settings",
	"칠할 부분":      "Paint areas",
	"어두운 부분":     "Dark areas",
	"밝은 부분 (반전)": "Light areas (invert)",
	"밝기 기준":      "Threshold",
	"행 간격":       "Row spacing",
	"입력 속도":      "Input speed",
	"끌기 3 px":    "Drag 3 px",
	"끌기 6 px":    "Drag 6 px",
	"끌기 12 px":   "Drag 12 px",
	"빠른 누름":      "Fast press",
	"색 혼합 끔":     "Blend off",
	"색 혼합 약":     "Blend low",
	"색 혼합 강":     "Blend high",
	"가까운 두세 잉크를 번갈아 찍어 중간 톤을 만듭니다. 획이 잘게 나뉘어 시간이 더 걸립니다.":               "Alternates the two or three nearest inks to make in-between tones. Strokes get shorter, so painting takes longer.",
	"%d ms 입력은 게임이 약 %d FPS 이상을 유지할 때 사용하세요. 획이 빠지거나 서로 이어지면 간격을 늘리세요.": "Use %d ms input when Rust holds about %d FPS or more. Increase the interval if strokes go missing or join together.",
	"끌기 폭을 넓히면 긴 획이 빨라집니다. 굴곡진 부위에서 선이 끊기면 3 px로 되돌리세요.":                "A wider drag step speeds up long strokes. Return to 3 px if lines break on curved areas.",
	"획의 첫 지점으로 이동하면서 바로 누릅니다. 획 사이에 원치 않는 선이 생기면 끄세요.":                  "Each stroke now moves and presses in one input. Turn this off if unwanted lines appear between strokes.",
	"표현 방식":              "Mode",
	"선화 · 단색":            "Line art · One ink",
	"사진 · 점묘":            "Photo · Dither",
	"컬러 · 잉크 자동 선택":      "Color · Auto ink",
	"흑백 정밀 · 한 색 (1 px)": "Fine B&W · One ink (1 px)",
	"게임 브러시 자동 설정":       "Auto-adjust brush",
	"가로 px":              "Width px",
	"세로 px":              "Height px",
	"숫자 비율 유지":           "Lock ratio",
	"크기 적용":              "Set size",
	"화면 맞춤":              "Fit to view",
	"각도 °":               "Angle °",
	"좌우 반전":              "Flip X",
	"상하 반전":              "Flip Y",
	"각도 적용":              "Set angle",
	"F7 스티커   ·   하늘색 가로/세로   ·   흰 모서리 비율 유지   ·   노란색 회전":            "F7 sticker   ·   Blue edges stretch   ·   White corners keep ratio   ·   Yellow rotates",
	"F4 브러시 보정    F5 이어 그리기    F8 처음부터    F9 테두리 확인    F10 / Esc 일시정지": "F4 calibrate     F5 resume     F8 start over     F9 outline     F10 / Esc pause",
	"단축키를 켜고 Rust 문신 편집기로 이동하세요.":                                      "Enable hotkeys, then switch to the Rust tattoo editor.",
	"게임 브러시 수동 · Rust에 설정한 값을 사용합니다.":                                  "Manual brush · Using the current Rust settings.",
	" · 잉크 %d색": " · %d inks",
	"%d × %d px · %g°%s   ·   %d획   ·   예상 %s":     "%d × %d px · %g°%s   ·   %d strokes   ·   Est. %s",
	"예시 크기로 미리보기 중  ·  영역 지정 후 획 수와 예상 시간이 표시됩니다.": "Sample preview · Place the sticker to see the stroke count and estimated time.",
	"도안을 불러왔습니다.":                                  "Design loaded.",
	"게임에서 검은 잉크를 고르세요. 가는 선과 명암을 1px 간격으로 그립니다.":   "Select black ink in Rust. Fine lines and shading use 1 px row spacing.",
	"Rust 창을 벗어나 중단했습니다.":                          "Stopped because Rust lost focus.",
	"앱 창을 등록할 수 없습니다.":                             "Couldn't register the app window.",
	"앱 창을 열 수 없습니다.":                               "Couldn't open the app window.",
	"언어를 변경했습니다.":                                  "Language changed.",
	"언어를 변경했지만 다음 실행을 위해 저장할 수 없습니다.":              "Language changed for this session. Couldn't save the preference.",
}
