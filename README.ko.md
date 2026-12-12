# 러스트 문신 자동 그리기 · Rust Tattoo for Windows 11

사진이나 PNG 도안을 러스트 캐릭터에 문신으로 그려 보세요. Rust Tattoo는 Windows 11용 프로그램입니다. PNG·JPG 이미지를 캐릭터의 가슴이나 어깨에 맞게 늘리고 돌려 놓으면 게임 속 브러시와 잉크로 한 획씩 그립니다.

**[Windows 11 최신 버전 다운로드](https://github.com/Trophy198/rust-tattoo/releases/latest)** · [English](README.md)

| 원본 PNG 도안 | 러스트에서 그린 결과 |
| :---: | :---: |
| <img src="examples/snake-dagger.png" width="330" alt="뱀이 단검을 휘감고 있는 흑백 문신 도안"> | <img src="docs/images/snake-dagger-in-rust.png" width="330" alt="러스트 캐릭터의 가슴 중앙에 세로로 그린 뱀과 단검 문신"> |

가슴 중앙에서 뱀이 칼날을 감는 모양을 원본과 비교해 보세요. 같은 도안으로 직접 그려볼 수 있습니다. [뱀과 단검 원본 PNG 열기](https://raw.githubusercontent.com/Trophy198/rust-tattoo/main/examples/snake-dagger.png)

## 다운로드 및 실행

| 사용하는 Windows 11 PC | v6.7.0 다운로드 |
| --- | --- |
| 인텔·AMD PC (x64) | [x64 ZIP 받기](https://github.com/Trophy198/rust-tattoo/releases/download/v6.7.0/RustTattoo-v6.7-Win11-x64.zip) |
| 스냅드래곤 등 ARM PC | [ARM64 ZIP 받기](https://github.com/Trophy198/rust-tattoo/releases/download/v6.7.0/RustTattoo-v6.7-Win11-arm64.zip) |

압축을 풀고 **RustTattoo.exe**를 실행하세요. 두 ZIP 모두 어깨용 용, 도깨비 가면, 수풀 도안과 그림 사용법이 들어 있습니다. **언어 / Language**에서 한국어·영어를 바꾸면 다음 실행에도 선택을 기억합니다.

## PNG 도안으로 러스트 캐릭터에 문신 그리는 방법

1. **이미지 열기**에서 도안을 고르세요. 사진 일부만 쓰려면 **사진 자르기**로 범위를 잡으세요. 흑백 선화는 **흑백 정밀**과 게임의 검은 잉크로 시작하고, 여러 색을 쓰는 그림은 **컬러 · 잉크 자동 선택**을 고르세요.
2. **게임 단축키 켜기**를 누르고 창 모드 또는 테두리 없는 창으로 실행한 러스트 문신 편집기로 돌아가세요. 캐릭터의 자세를 맞추고 일반 브러시를 선택해 **BRUSH**를 펼치세요. 컬러 모드에서는 **COLOUR**도 펼칩니다.
3. **F7**로 도안을 띄우고 캐릭터 위로 끌어 놓으세요. 하늘색 손잡이로 가로·세로를 따로 늘리고, 흰 모서리로 비율을 유지하면서 확대합니다. 노란 손잡이는 회전입니다.
4. **F9**로 테두리를 확인하고 **F8**로 그리세요. 그리는 동안 마우스를 놓아두세요. 끝나면 게임에서 결과를 확인하고 **Save Changes**를 누르세요.

| 스티커 배치 예시 | 러스트 브러시 화면 |
| :---: | :---: |
| <img src="docs/images/sticker-placement.png" width="345" alt="어깨에 놓인 도깨비 도안 주변의 이동·크기·회전 손잡이를 보여주는 배치 예시"> | <img src="testdata/brush-partial.png" width="315" alt="러스트 BRUSH 패널에 표시된 SIZE, SPACING, OPACITY 막대"> |

왼쪽은 F7로 어깨에 도안을 맞추는 방식을 보여주는 예시입니다. **게임 브러시 자동 설정**을 켜면 오른쪽처럼 막대가 일부만 차 있어도 세 줄을 찾아 조절합니다. 화면 배치가 특이할 때는 **F4**로 위치를 보정할 수 있습니다.

### 마우스를 움직여서 멈췄을 때

마우스 버튼을 놓고 같은 편집 화면에서 **F5**를 누르면 끊긴 지점부터 이어 그립니다. 카메라·캐릭터 자세·도안 위치는 그대로 두세요. 단색 모드에서는 같은 잉크를 유지하세요. **F10 / Esc**는 일시정지, **F8**은 처음부터 그리기입니다. 이어 그릴 위치는 앱이 열려 있고 게임 단축키가 켜져 있는 동안 기억합니다.

[브러시·속도 설정을 포함한 한국어 전체 사용법](사용법.txt) · [소스 빌드 방법](README.md#build-from-source)
