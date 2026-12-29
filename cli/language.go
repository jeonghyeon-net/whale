package main

import (
	"cmp"
	"fmt"
	"os"
	"slices"
	"strings"
	"time"
)

type language string

var zone = time.Local

func chooseLanguage(name string) error {
	chosen := cmp.Or(languageOf(name), "en")
	if name == "" {
		chosen = systemLanguage()
	}
	if name != "" && languageOf(name) == "" {
		return fmt.Errorf("unknown language %q (use en, ko, ja, zh-Hans, or zh-Hant)", name)
	}
	say = locales[chosen]
	return nil
}

func chooseTimezone(name string) error {
	if name == "" {
		zone = time.Local
		return nil
	}
	chosen, err := time.LoadLocation(name)
	if err != nil {
		return fmt.Errorf("unknown timezone %q", name)
	}
	zone = chosen
	return nil
}

func systemLanguage() language {
	return cmp.Or(languageOf(cmp.Or(os.Getenv("LC_ALL"), os.Getenv("LC_MESSAGES"), os.Getenv("LANG"))), "en")
}

var traditional = []string{"hant", "tw", "hk", "mo"}

func languageOf(name string) language {
	name, _, _ = strings.Cut(strings.ToLower(strings.TrimSpace(name)), ".")
	base, region, _ := strings.Cut(strings.ReplaceAll(name, "_", "-"), "-")
	isTraditional := slices.ContainsFunc(traditional, func(one string) bool { return strings.HasPrefix(region, one) })
	switch {
	case base == "zh" && isTraditional:
		return "zh-Hant"
	case base == "zh":
		return "zh-Hans"
	case base == "ko" || base == "kr":
		return "ko"
	case base == "ja" || base == "jp":
		return "ja"
	case base == "en":
		return "en"
	}
	return ""
}
