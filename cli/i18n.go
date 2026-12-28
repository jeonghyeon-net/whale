package main

import (
	"fmt"
	"os"
	"strings"
	"time"
)

var activeLanguage = "en"
var activeLocation = time.Local

func currentLocation() *time.Location {
	if activeLocation == nil {
		return time.Local
	}
	return activeLocation
}

func nowLocal() time.Time {
	return time.Now().In(currentLocation())
}

func normalizeLanguage(raw string) string {
	value := strings.ToLower(strings.TrimSpace(raw))
	if index := strings.IndexAny(value, ".@"); index >= 0 {
		value = value[:index]
	}
	value = strings.ReplaceAll(value, "_", "-")
	switch {
	case value == "ko" || value == "kr" || strings.HasPrefix(value, "ko-"):
		return "ko"
	case value == "ja" || value == "jp" || strings.HasPrefix(value, "ja-"):
		return "ja"
	case value == "zh-tw" || value == "zh-hk" || value == "zh-mo" || value == "zh-hant" || strings.HasPrefix(value, "zh-hant-"):
		return "zh-Hant"
	case value == "zh" || value == "zh-cn" || value == "zh-sg" || value == "zh-hans" || strings.HasPrefix(value, "zh-hans-") || strings.HasPrefix(value, "zh-cn-"):
		return "zh-Hans"
	case value == "en" || strings.HasPrefix(value, "en-"):
		return "en"
	case value == "" || value == "c" || value == "posix":
		return ""
	default:
		return ""
	}
}

func systemLanguage() string {
	for _, name := range []string{"WHALE_LANG", "LC_ALL", "LC_MESSAGES", "LANG"} {
		raw, set := os.LookupEnv(name)
		if !set || strings.TrimSpace(raw) == "" {
			continue
		}
		if value := normalizeLanguage(raw); value != "" {
			return value
		}
		return "en"
	}
	return "en"
}

func configureLocale(language, timezone string) error {
	language = strings.TrimSpace(language)
	if language == "" {
		language = systemLanguage()
	} else {
		normalized := normalizeLanguage(language)
		if normalized == "" {
			return fmt.Errorf("unknown language %q (use en, ko, ja, zh-Hans, or zh-Hant)", language)
		}
		language = normalized
	}
	if _, ok := localeTexts[language]; !ok {
		language = "en"
	}
	location := time.Local
	timezone = strings.TrimSpace(timezone)
	if timezone != "" {
		loaded, err := time.LoadLocation(timezone)
		if err != nil {
			return fmt.Errorf("unknown timezone %q", timezone)
		}
		location = loaded
	}
	activeLanguage = language
	activeLocation = location
	return nil
}

func tr(key string) string {
	if catalog := localeTexts[activeLanguage]; catalog != nil {
		if text, ok := catalog[key]; ok {
			return text
		}
	}
	if text, ok := localeTexts["en"][key]; ok {
		return text
	}
	return key
}

func trf(key string, args ...any) string {
	return fmt.Sprintf(tr(key), args...)
}

func trLines(key string) []string {
	var lines []string
	for line := range strings.SplitSeq(tr(key), "\n") {
		line = strings.TrimSpace(line)
		if line != "" {
			lines = append(lines, line)
		}
	}
	return lines
}

func mascot() string { return tr("mascot") }

func countLabel(count int, unit string) string {
	if activeLanguage == "en" {
		return countOf(count, unit)
	}
	key := "count_" + unit
	if count == 1 {
		key += "_one"
	} else {
		key += "_many"
	}
	return trf(key, count)
}

func humanDuration(duration time.Duration) string {
	if activeLanguage == "en" {
		return duration.Round(time.Second).String()
	}
	total := int(duration.Round(time.Second).Seconds())
	if total < 0 {
		total = 0
	}
	if total < 60 {
		return trf("duration_seconds_fmt", total)
	}
	minutes, seconds := total/60, total%60
	if seconds == 0 {
		return trf("duration_minutes_fmt", minutes)
	}
	return trf("duration_min_sec_fmt", minutes, seconds)
}

func formatSessionTime(when time.Time) string {
	return when.In(currentLocation()).Format("01-02 15:04")
}
