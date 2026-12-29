package main

import (
	"cmp"
	"fmt"
	"maps"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestLanguagesAreRecognized(t *testing.T) {
	for name, wanted := range map[string]language{
		"ko_KR.UTF-8": "ko", "ko": "ko", "ja_JP.UTF-8": "ja", "zh_CN.UTF-8": "zh-Hans", "zh": "zh-Hans", "zh-Hans": "zh-Hans",
		"zh_TW.UTF-8": "zh-Hant", "zh-HK": "zh-Hant", "zh-Hant": "zh-Hant", "en_US.UTF-8": "en", "C": "", "POSIX": "", "xx": "",
	} {
		want(t, languageOf(name), wanted)
	}
	t.Setenv("LC_ALL", "C")
	t.Setenv("LANG", "ko_KR.UTF-8")
	want(t, systemLanguage(), "en")
}

func TestEveryLanguageSaysEverything(t *testing.T) {
	texts := textsIn(&english)
	for name, one := range locales {
		wantTranslated(t, name, textsIn(one), texts)
	}
}

func wantTranslated(t *testing.T, name language, translated, texts map[string]string) {
	t.Helper()
	want(t, len(translated), len(texts))
	for field, text := range texts {
		wantFitting(t, string(name)+" "+field, translated[field], text)
	}
}

func wantFitting(t *testing.T, name, translated, text string) {
	t.Helper()
	if translated == "" || !maps.Equal(verbsIn(translated), verbsIn(text)) {
		t.Errorf("%s: %q does not fit %q", name, translated, text)
	}
}

var verb = regexp.MustCompile(`%(?:\[(\d+)\])?(\.?\d*[a-z%])`)

func verbsIn(text string) map[string]string {
	verbs := map[string]string{}
	for index, found := range verb.FindAllStringSubmatch(text, -1) {
		verbs[cmp.Or(found[1], fmt.Sprint(index+1))] = found[2]
	}
	return verbs
}

func textsIn(spoken *locale) map[string]string {
	texts := map[string]string{}
	fields := reflect.ValueOf(spoken).Elem()
	for index := range fields.NumField() {
		addTexts(texts, fields.Type().Field(index).Name, fields.Field(index))
	}
	return texts
}

func addTexts(texts map[string]string, name string, value reflect.Value) {
	switch value.Kind() {
	case reflect.String:
		texts[name] = value.String()
	case reflect.Slice:
		texts[name] = strings.Repeat("some", amount(value.Len() > 3)) + "text"
	case reflect.Struct:
		addTexts(texts, name+" one", value.Field(0))
		addTexts(texts, name+" many", value.Field(1))
	case reflect.Map:
		addEntries(texts, name, value)
	}
}

func addEntries(texts map[string]string, name string, entries reflect.Value) {
	for _, key := range entries.MapKeys() {
		addTexts(texts, name+" "+key.String(), entries.MapIndex(key))
	}
}

func TestEveryCommandIsDescribed(t *testing.T) {
	var names []string
	for _, one := range builtIn() {
		names = append(names, one.name)
	}
	slices.Sort(names)
	wantLines(t, names, slices.Sorted(maps.Keys(english.commands))...)
}

func TestTimesFollowTheLanguageAndTheTimezone(t *testing.T) {
	speak(t, "ko")
	for duration, wanted := range map[time.Duration]string{11 * time.Second: "11초", 65 * time.Second: "1분 5초", 2 * time.Minute: "2분", 125 * time.Minute: "2시간 5분"} {
		want(t, humanDuration(duration), wanted)
	}
	when := time.Date(2026, 1, 1, 0, 30, 0, 0, time.UTC)
	for name, wanted := range map[string]string{"Asia/Seoul": "01-01 09:30", "America/New_York": "12-31 19:30"} {
		want(t, chooseTimezone(name), nil)
		want(t, formatSessionTime(when), wanted)
	}
}

func TestSettingsChooseTheLanguageAndTheTimezone(t *testing.T) {
	speak(t, "en")
	read, err := readLaunch(homeWith(t, `{"language":"ja","timezone":"Asia/Tokyo"}`), "/work", nil)
	want(t, err, nil)
	want(t, say, &japanese)
	want(t, read.options.Location.String(), "Asia/Tokyo")
}

func TestKoreanSentencesReadWell(t *testing.T) {
	speak(t, "ko")
	want(t, fmt.Sprintf(say.resultRead, say.lines.of(43)), "43줄 읽었어요")
	want(t, fmt.Sprintf(say.errStillBusy, say.busyRunningCommand), "🐳 고래가 만지작거리는 중이에요. 잠시 후 다시 시도해 주세요")
	want(t, fmt.Sprintf(say.changeBoth, say.lines.of(2), say.lines.of(1)), "2줄 추가하고 1줄 삭제했어요")
}
