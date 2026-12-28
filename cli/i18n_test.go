package main

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

func preserveLocale(t *testing.T) {
	t.Helper()
	previousLanguage, previousLocation := activeLanguage, activeLocation
	t.Cleanup(func() {
		activeLanguage, activeLocation = previousLanguage, previousLocation
	})
}

func TestLanguageNormalization(t *testing.T) {
	cases := map[string]string{
		"ko_KR.UTF-8": "ko", "ko": "ko", "ja_JP.UTF-8": "ja",
		"zh_CN.UTF-8": "zh-Hans", "zh-Hans": "zh-Hans", "zh": "zh-Hans",
		"zh_TW.UTF-8": "zh-Hant", "zh-HK": "zh-Hant", "zh-Hant": "zh-Hant",
		"en_US.UTF-8": "en", "C": "", "POSIX": "", "xx": "",
	}
	for input, expected := range cases {
		if got := normalizeLanguage(input); got != expected {
			t.Errorf("normalizeLanguage(%q) = %q, want %q", input, got, expected)
		}
	}
}

func TestLocalePacksHaveCoreStrings(t *testing.T) {
	keys := []string{
		"mascot", "active_fmt", "startup_fmt", "progress_suffix", "wait_helpers",
		"busy_starting", "busy_default_fmt", "footer_leaving", "footer_showing",
		"feed_interrupted", "finish_fmt", "notif_finished_fmt", "notif_help_fmt",
		"placeholder_queued", "picker_session", "clean_done_fmt", "help_skill",
		"active_moments", "startup_moments", "placeholder_day", "placeholder_night",
		"placeholder_morning", "running_phrases", "subagent_thoughts",
		"finish_flavors", "notif_flavors", "key_help",
	}
	for language, catalog := range localeTexts {
		for _, key := range keys {
			if catalog[key] == "" {
				t.Errorf("%s is missing %q", language, key)
			}
		}
		for _, key := range []string{"cmd_model", "cmd_clean", "cmd_resume", "cmd_help"} {
			if catalog[key] == "" {
				t.Errorf("%s is missing %q", language, key)
			}
		}
	}
}

func TestMascotNamesByLanguage(t *testing.T) {
	preserveLocale(t)
	wants := map[string]string{
		"en": "Whale-chan", "ko": "딥식쟝", "ja": "ホエールチャン",
		"zh-Hans": "鲸鱼娘", "zh-Hant": "鯨魚娘",
	}
	for language, want := range wants {
		if err := configureLocale(language, "UTC"); err != nil {
			t.Fatal(err)
		}
		if got := mascot(); got != want {
			t.Errorf("%s mascot = %q, want %q", language, got, want)
		}
		if got := tr("app_name"); got != want {
			t.Errorf("%s app_name = %q, want %q", language, got, want)
		}
		if !containsPlaceholder(tr("finish_fmt")) || !containsPlaceholder(tr("active_fmt")) {
			t.Errorf("%s format strings lost their placeholder", language)
		}
	}
}

func containsPlaceholder(text string) bool {
	for index := 0; index+1 < len(text); index++ {
		if text[index] == '%' && text[index+1] == 's' {
			return true
		}
	}
	return false
}

func TestTimeZoneFormatting(t *testing.T) {
	preserveLocale(t)
	if err := configureLocale("en", "Asia/Seoul"); err != nil {
		t.Fatal(err)
	}
	when := time.Date(2026, 1, 1, 0, 30, 0, 0, time.UTC)
	if got := formatSessionTime(when); got != "01-01 09:30" {
		t.Fatalf("Seoul time = %q", got)
	}
	if got := nowLocal().Location().String(); got != "Asia/Seoul" {
		t.Fatalf("location = %q", got)
	}
	if err := configureLocale("en", "America/New_York"); err != nil {
		t.Fatal(err)
	}
	if got := formatSessionTime(when); got != "12-31 19:30" {
		t.Fatalf("New York time = %q", got)
	}
	if err := configureLocale("en", "No/Such_Zone"); err == nil {
		t.Fatal("invalid timezone was accepted")
	}
	if activeLocation.String() != "America/New_York" {
		t.Fatalf("failed timezone changed state: %s", activeLocation)
	}
}

func TestReadLaunchAppliesLanguageAndTimezone(t *testing.T) {
	preserveLocale(t)
	home := homeWith(t, `{"language":"ja","timezone":"Asia/Tokyo"}`)
	launched, err := readLaunch(home, "/work", nil)
	if err != nil {
		t.Fatal(err)
	}
	if activeLanguage != "ja" || activeLocation.String() != "Asia/Tokyo" {
		t.Fatalf("locale = %s / %s", activeLanguage, activeLocation)
	}
	if launched.options.Location == nil || launched.options.Location.String() != "Asia/Tokyo" {
		t.Fatalf("agent location = %v", launched.options.Location)
	}
}

func TestKoreanStatusUsesCharacterMemeCopy(t *testing.T) {
	preserveLocale(t)
	if err := configureLocale("ko", "Asia/Seoul"); err != nil {
		t.Fatal(err)
	}
	shown := &chat{feed: newFeed("."), seed: 7, busy: "summarizing the conversation"}
	lines := shown.status(80)
	if len(lines) == 0 || !containsText(lines[0], "딥식쟝") || !containsText(lines[0], "일기") {
		t.Fatalf("status = %q", lines)
	}
}

func containsText(text, part string) bool {
	for index := 0; index+len(part) <= len(text); index++ {
		if text[index:index+len(part)] == part {
			return true
		}
	}
	return false
}

func TestHumanDurationLocalized(t *testing.T) {
	preserveLocale(t)
	if err := configureLocale("en", "UTC"); err != nil {
		t.Fatal(err)
	}
	if got := humanDuration(11 * time.Second); got != "11s" {
		t.Fatalf("en got %q", got)
	}
	if err := configureLocale("ko", "Asia/Seoul"); err != nil {
		t.Fatal(err)
	}
	if got := humanDuration(11 * time.Second); got != "11초" {
		t.Fatalf("ko got %q", got)
	}
	if got := humanDuration(65 * time.Second); got != "1분 5초" {
		t.Fatalf("ko minutes got %q", got)
	}
}

func TestDurationFormattingNeverLeaksKeys(t *testing.T) {
	preserveLocale(t)
	for _, language := range []string{"en", "ko", "ja", "zh-Hans", "zh-Hant"} {
		if err := configureLocale(language, "UTC"); err != nil {
			t.Fatal(err)
		}
		got := humanDuration(2 * time.Second)
		if got == "" || containsText(got, "duration_") || containsText(got, "%!") {
			t.Errorf("%s duration = %q", language, got)
		}
	}
	if err := configureLocale("ko", "Asia/Seoul"); err != nil {
		t.Fatal(err)
	}
	for range 20 {
		got := turnNotificationMessage(2*time.Second, nil)
		if !containsText(got, "2초 만에 끝냈어요") || containsText(got, "duration_") || containsText(got, "%!") {
			t.Fatalf("korean notification = %q", got)
		}
	}
}

func TestKoreanToolSummaryGrammar(t *testing.T) {
	preserveLocale(t)
	if err := configureLocale("ko", "UTC"); err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		key  string
		args []any
		want string
	}{
		{"result_read_fmt", []any{countLabel(43, "line")}, "43줄 읽었어요"},
		{"result_found_files_fmt", []any{countLabel(3, "file")}, "3개 파일 찾았어요"},
		{"result_fetched_fmt", []any{30.1, ""}, "30.1KB 받았어요"},
		{"result_written_fmt", []any{countLabel(2, "line"), "a.go"}, "2줄을 a.go에 썼어요"},
		{"change_both_fmt", []any{countLabel(2, "line"), countLabel(1, "line")}, "2줄 추가하고 1줄 삭제했어요"},
	}
	for _, one := range cases {
		if got := trf(one.key, one.args...); got != one.want {
			t.Errorf("%s = %q, want %q", one.key, got, one.want)
		}
	}
}

func TestLocalizedFormatsRenderWithoutDiagnostics(t *testing.T) {
	preserveLocale(t)
	formats := map[string][]any{
		"finish_fmt": {"2초"}, "result_read_fmt": {"2줄"}, "result_found_files_fmt": {"2개 파일"},
		"result_found_lines_fmt": {"2줄"}, "result_search_fmt": {" · 2초"},
		"result_fetched_fmt": {30.1, ""}, "result_waited_fmt": {""}, "result_error_fmt": {"boom"},
		"result_written_fmt": {"2줄", "a.go"}, "in_time_fmt": {"2초"}, "picker_api_key_fmt": {"ollama"},
		"feed_retry_fmt": {"2초", "boom"}, "clean_empty_fmt": {50, "전체에서"},
		"clean_done_fmt": {1, 2, 50, "전체에서"}, "result_more_fmt": {"+2줄"},
		"result_expand_fmt": {"+2줄"}, "active_fmt": {"x"}, "busy_default_fmt": {"x"},
		"startup_fmt": {"x"}, "footer_ctx_fmt": {"1", "200k"}, "notif_help_fmt": {"x"},
		"notif_finished_fmt": {"2초"}, "range_lines_fmt": {1, 2}, "range_from_fmt": {2},
		"change_added_fmt": {"2줄"}, "change_removed_fmt": {"2줄"}, "change_both_fmt": {"2줄", "1줄"},
		"duration_seconds_fmt": {2}, "duration_minutes_fmt": {2}, "duration_min_sec_fmt": {1, 2},
		"count_line_one": {1}, "count_line_many": {2}, "count_file_one": {1}, "count_file_many": {2},
		"fork_created_fmt": {"abc"}, "fork_failed_fmt": {"boom"}, "fork_finished_fmt": {"abc"},
		"fork_running_fmt": {"abc", "prompt"}, "fork_canceling_fmt": {"abc"}, "fork_not_found_fmt": {"abc"},
		"fork_list_fmt": {"abc", "2s", "prompt"}, "signed_in_fmt": {"provider", "main"},
		"login_no_login_fmt": {"provider", "/tmp/settings.json"}, "notice_agent_fmt": {"one", "finished"},
		"notice_job_fmt": {"ls", "completed", "exit code: 0"}, "job_exit_fmt": {"0"},
		"job_detail_signal_fmt": {"terminated"},
	}
	for _, language := range []string{"en", "ko", "ja", "zh-Hans", "zh-Hant"} {
		if err := configureLocale(language, "UTC"); err != nil {
			t.Fatal(err)
		}
		for key, args := range formats {
			format := tr(key)
			if format == key {
				t.Errorf("%s missing format key %q", language, key)
				continue
			}
			rendered := fmt.Sprintf(format, args...)
			if strings.Contains(rendered, "%!") {
				t.Errorf("%s %s rendered bad format: %q", language, key, rendered)
			}
		}
	}
	if err := configureLocale("ko", "UTC"); err != nil {
		t.Fatal(err)
	}
	if got := trf("clean_done_fmt", 1, 1, 50, tr("clean_scope_all")); got != "오래된 세션 1개를 정리했어요 (1개 디렉터리, 전체에서 최신 50개 유지)." {
		t.Fatalf("clean_done_fmt = %q", got)
	}
	if got := trf("clean_empty_fmt", 50, tr("clean_scope_all")); got != "정리할 오래된 세션이 없어요 (전체에서 최신 50개 유지)." {
		t.Fatalf("clean_empty_fmt = %q", got)
	}
}

func TestLCAllTakesPrecedenceOverLang(t *testing.T) {
	preserveLocale(t)
	t.Setenv("WHALE_LANG", "")
	t.Setenv("LC_ALL", "C")
	t.Setenv("LANG", "ko_KR.UTF-8")
	if err := configureLocale("", "UTC"); err != nil {
		t.Fatal(err)
	}
	if activeLanguage != "en" {
		t.Fatalf("LC_ALL=C fell through to %s", activeLanguage)
	}
}
