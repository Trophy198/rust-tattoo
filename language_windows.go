package main

import (
	"os"
	"path/filepath"
	"unsafe"
)

func languageFile() (string, error) {
	root, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(root, "RustTattoo", "language.txt"), nil
}

func loadLanguage() language {
	system, _, _ := kernel.NewProc("GetUserDefaultUILanguage").Call()
	var saved []byte
	if filename, err := languageFile(); err == nil {
		saved, _ = os.ReadFile(filename)
	}
	return preferredLanguage(string(saved), uint16(system))
}

func saveLanguage(value language) error {
	name, err := languageFile()
	if err != nil {
		return err
	}
	dir := filepath.Dir(name)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, "language-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, err = f.WriteString(string(value) + "\n")
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(f.Name(), name)
}

func setChoices(h uintptr, items []string, selected int) {
	sendMsg.Call(h, 0x14b, 0, 0) // CB_RESETCONTENT
	for _, item := range items {
		sendMsg.Call(h, 0x143, 0, uintptr(unsafe.Pointer(wide(tr(item)))))
	}
	sendMsg.Call(h, 0x14e, uintptr(selected), 0)
}

func switchLanguage() {
	next := korean
	if comboIndex(ui.languageBox) == 1 {
		next = english
	}
	if next == currentLanguage {
		return
	}
	currentLanguage = next
	for _, c := range ui.controls {
		if len(c.items) > 0 {
			setChoices(c.handle, c.items, comboIndex(c.handle))
			continue
		}
		caption := c.caption
		switch c.handle {
		case ui.fileName:
			if ui.customFile {
				continue
			}
		case ui.arm:
			if game.armed {
				caption = "게임 단축키 끄기"
			}
		case ui.cropButton:
			if crop.editing {
				caption = "자르기 취소"
			}
		}
		if caption != "" {
			putText(c.handle, tr(caption))
		}
	}
	refreshPlanText()
	if err := saveLanguage(next); err != nil {
		status(tr("언어를 변경했지만 다음 실행을 위해 저장할 수 없습니다."))
	} else {
		status(tr("언어를 변경했습니다."))
	}
}
