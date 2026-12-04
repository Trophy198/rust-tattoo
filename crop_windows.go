package main

import (
	"image"
	"unsafe"
)

var crop struct {
	editing, dragging bool
	start, end        image.Point
	region, ink       image.Rectangle
	thumbSize         image.Point
	thumb             []uint32
}

func invalidatePreview() {
	box := previewBox()
	user.NewProc("InvalidateRect").Call(ui.window, uintptr(unsafe.Pointer(&box)), 0)
}
func pictureBounds() image.Rectangle {
	box := previewBox()
	inside := image.Rect(int(box.Left)+2, int(box.Top)+2, int(box.Right)-2, int(box.Bottom)-2)
	b := ui.source.Bounds()
	return fitImage(b.Dx(), b.Dy(), inside)
}
func rebuildTone() {
	editor.proxy = nil
	ui.tone = makeToneMap(selectedImage{ui.source, crop.ink}, comboIndex(ui.invert) == 1)
}
func applySourceRegion() {
	crop.ink = inkBounds(ui.source, crop.region)
	ui.meanAlpha = paintedAlpha(ui.source, crop.ink)
	if game.ready && checked(ui.lock) {
		game.area = fitImage(crop.ink.Dx(), crop.ink.Dy(), game.base)
		writeSize(game.area.Size())
	} else if !game.ready {
		sizing.pending = image.Point{}
		writeSize(image.Point{})
	}
	rebuildTone()
}
func setSource(src image.Image) {
	stopCrop()
	ui.source = src
	game.session = nil
	crop.region = src.Bounds()
	crop.thumb = nil
	applySourceRegion()
}
func stopCrop() {
	if crop.dragging {
		crop.dragging = false
		user.NewProc("ReleaseCapture").Call()
	}
	crop.editing = false
	putText(ui.cropButton, tr("사진 자르기"))
	invalidatePreview()
}
func toggleCrop() {
	if crop.editing {
		stopCrop()
		status(tr("자르기를 취소했습니다."))
		return
	}
	crop.editing = true
	putText(ui.cropButton, tr("자르기 취소"))
	status(tr("왼쪽 원본 사진에서 사용할 부분을 드래그하세요. 버튼을 놓으면 적용됩니다."))
	invalidatePreview()
}
func resetCrop() {
	stopCrop()
	crop.region = ui.source.Bounds()
	applySourceRegion()
	rebuild()
	status(tr("사진 전체를 사용합니다."))
}
func localPoint(lp uintptr) image.Point {
	return image.Pt(int(int16(lp&0xffff)), int(int16((lp>>16)&0xffff)))
}
func dragCrop(msg uint32, p image.Point) {
	if !crop.editing {
		return
	}
	switch msg {
	case 0x201: // WM_LBUTTONDOWN
		if !p.In(pictureBounds()) {
			return
		}
		crop.start, crop.end = p, p
		crop.dragging = true
		user.NewProc("SetCapture").Call(ui.window)
	case 0x200: // WM_MOUSEMOVE
		if !crop.dragging {
			return
		}
		crop.end = p
	case 0x202: // WM_LBUTTONUP
		if !crop.dragging {
			return
		}
		crop.dragging = false
		user.NewProc("ReleaseCapture").Call()
		region := sourceSelection(pictureBounds(), ui.source.Bounds(), crop.start, p)
		if region.Empty() || crop.start == p {
			invalidatePreview()
			return
		}
		crop.region = region
		stopCrop()
		applySourceRegion()
		rebuild()
		status(tr("선택한 부분을 도안에 적용했습니다. ‘원본 전체’로 되돌릴 수 있습니다."))
		return
	}
	invalidatePreview()
}
func blit(dc uintptr, dst image.Rectangle, w, h int, pixels []uint32) {
	blitMode(dc, dst, w, h, pixels, 3)
}
func blitMode(dc uintptr, dst image.Rectangle, w, h int, pixels []uint32, mode uintptr) {
	info := bitmapInfo{size: 40, width: int32(w), height: -int32(h), planes: 1, bits: 32}
	gdi.NewProc("SetStretchBltMode").Call(dc, mode)
	if mode == 4 {
		gdi.NewProc("SetBrushOrgEx").Call(dc, 0, 0, 0)
	}
	gdi.NewProc("StretchDIBits").Call(dc, uintptr(dst.Min.X), uintptr(dst.Min.Y), uintptr(dst.Dx()), uintptr(dst.Dy()), 0, 0, uintptr(w), uintptr(h), uintptr(unsafe.Pointer(&pixels[0])), uintptr(unsafe.Pointer(&info)), 0, 0xcc0020)
}
func paintCrop(dc uintptr) {
	view, b := pictureBounds(), ui.source.Bounds()
	size := view.Size()
	if crop.thumb == nil || crop.thumbSize != size {
		crop.thumbSize = size
		crop.thumb = make([]uint32, size.X*size.Y)
		for y := 0; y < size.Y; y++ {
			for x := 0; x < size.X; x++ {
				r, g, blue, a := ui.source.At(b.Min.X+x*b.Dx()/size.X, b.Min.Y+y*b.Dy()/size.Y).RGBA()
				bg := uint32(226)
				if (x/9+y/9)%2 == 0 {
					bg = 250
				}
				back := (65535 - a) * bg / 65535
				crop.thumb[y*size.X+x] = (r/257+back)<<16 | (g/257+back)<<8 | (blue/257 + back)
			}
		}
	}
	blit(dc, view, size.X, size.Y, crop.thumb)
	box := crop.region
	if crop.dragging {
		box = sourceSelection(view, b, crop.start, crop.end)
	}
	if box.Empty() || (box == b && !crop.dragging) {
		return
	}
	box = box.Sub(b.Min)
	r := rect32{
		int32(view.Min.X + box.Min.X*view.Dx()/b.Dx()), int32(view.Min.Y + box.Min.Y*view.Dy()/b.Dy()),
		int32(view.Min.X + (box.Max.X*view.Dx()+b.Dx()-1)/b.Dx()), int32(view.Min.Y + (box.Max.Y*view.Dy()+b.Dy()-1)/b.Dy()),
	}
	user.NewProc("DrawFocusRect").Call(dc, uintptr(unsafe.Pointer(&r)))
}
