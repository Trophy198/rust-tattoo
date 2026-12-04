package main

import (
	"errors"
	"reflect"
	"regexp"
	"strings"
	"testing"
	"time"
)

func TestPreferredLanguage(t *testing.T) {
	for _, tc := range []struct {
		saved  string
		system uint16
		want   language
	}{
		{"", 0x0412, korean}, {"", 0x0409, english}, {"", 0x0411, english},
		{"en\n", 0x0412, english}, {"ko\r\n", 0x0409, korean}, {"broken", 0x0412, korean},
	} {
		if got := preferredLanguage(tc.saved, tc.system); got != tc.want {
			t.Errorf("preferredLanguage(%q, %#x) = %s; want %s", tc.saved, tc.system, got, tc.want)
		}
	}
}

func TestLanguageSwitchUpdatesDurationsBrushAndErrors(t *testing.T) {
	original := currentLanguage
	defer func() { currentLanguage = original }()
	var brushError error = errBrush
	currentLanguage = english
	if durationText(61*time.Second) != "1m 01s" ||
		!strings.HasPrefix(brushError.Error(), "Couldn't locate") ||
		!strings.Contains((brushProfile{4, 12, 100}).description(), "Size 4%") {
		t.Fatal("English formatted messages did not update")
	}
	currentLanguage = korean
	if durationText(61*time.Second) != "1분 01초" ||
		!strings.Contains(brushError.Error(), "위치") || !errors.Is(brushError, errBrush) {
		t.Fatal("Korean text or error identity lost after language switch")
	}
}

func TestTranslatedFormats(t *testing.T) {
	verbs := regexp.MustCompile(`%[0-9.]*[%dsgv]`)
	for ko, en := range englishText {
		if strings.TrimSpace(en) == "" || !reflect.DeepEqual(verbs.FindAllString(ko, -1), verbs.FindAllString(en, -1)) {
			t.Errorf("Format mismatch: %q and %q", ko, en)
		}
	}
}
