# Rust Tattoo Painter for Windows 11

Turn a PNG or JPG into a custom tattoo in Facepunch’s survival game Rust. Rust Tattoo lets you resize and rotate the image on your character before it paints the design with the in-game brush and ink palette.

**[Download for Windows 11](https://github.com/Trophy198/rust-tattoo/releases/latest)** · [러스트 문신 자동 그리기 한국어 가이드](README.ko.md)

| Original PNG | In-game result |
| :---: | :---: |
| <img src="examples/snake-dagger.png" width="330" alt="Black-and-white design of a snake coiled around a dagger"> | <img src="docs/images/snake-dagger-in-rust.png" width="330" alt="The same snake and dagger tattoo painted down the center of a Rust character’s chest"> |

The snake and dagger down the center of the chest were painted from the PNG on the left. [Try the same PNG](https://raw.githubusercontent.com/Trophy198/rust-tattoo/main/examples/snake-dagger.png).

## Download and run

| Windows 11 PC | v6.6.0 download |
| --- | --- |
| Intel or AMD (x64) | [Download x64 ZIP](https://github.com/Trophy198/rust-tattoo/releases/download/v6.6.0/RustTattoo-v6.6-Win11-x64.zip) |
| Windows on Arm (for example, Snapdragon) | [Download ARM64 ZIP](https://github.com/Trophy198/rust-tattoo/releases/download/v6.6.0/RustTattoo-v6.6-Win11-arm64.zip) |

Extract the ZIP and run **RustTattoo.exe**. Both packages include a shoulder dragon, a dokkaebi mask, an underbrush design and an illustrated guide. The **Language** selector switches between English and Korean and remembers your choice.

## How to turn an image into a Rust tattoo

1. Choose **Open image**. Use **Crop image** if you only want part of the picture. For black linework, try **Fine B&W** and select black ink in Rust. For a multicolor design, choose **Color · Auto ink**.
2. Choose **Enable hotkeys**. Return to Rust’s tattoo editor in windowed or borderless mode. Position the character, select the normal brush and expand **BRUSH**. In color mode, also expand **COLOUR** so the app can select inks.
3. Press **F7**. Drag the sticker onto the character. A blue edge handle stretches one axis, a white corner keeps the proportions, and the yellow handle rotates the design.
4. Press **F9** to trace the outline, then **F8** to paint. Leave the mouse still. When it finishes, check the tattoo and click **Save Changes** in Rust.

| Sticker placement example | Rust brush controls |
| :---: | :---: |
| <img src="docs/images/sticker-placement.png" width="345" alt="Illustration of F7 placement handles around a mask on a character’s shoulder"> | <img src="testdata/brush-partial.png" width="315" alt="Rust’s BRUSH panel showing the SIZE, SPACING and OPACITY sliders"> |

The shoulder illustration shows where to drag before painting. **Auto-adjust brush** finds the three sliders in the game panel, including partially filled bars. **F4** lets you mark their positions for an unusual layout.

### If the mouse moves

Release the mouse buttons and press **F5** in the same editor view to resume from the last point. Keep the camera, character pose and sticker placement unchanged. For a single-ink tattoo, keep the same ink selected. **F10 / Esc** pauses painting, and **F8** starts from the beginning. The checkpoint lasts while the app is open and hotkeys stay enabled.

[Full English guide, including brush settings and painting speed](Guide.en.txt)

## Build from source

Use Go 1.25 or later. Run the tests on your host, then build the Windows GUI with the Go standard library.

```powershell
go test ./...
$env:CGO_ENABLED = "0"
$env:GOOS = "windows"
$env:GOARCH = "amd64" # use arm64 for Windows on Arm
go build -trimpath -ldflags="-s -w -H=windowsgui" -o RustTattoo.exe .
```
