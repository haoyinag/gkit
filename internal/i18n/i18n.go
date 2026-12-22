package i18n

import (
	"fmt"
	"os"
	"strings"
)

// Lang represents a supported UI language.
type Lang string

const (
	LangEN Lang = "en"
	LangZH Lang = "zh"
)

// Current resolves the active language using:
// 1. GKIT_LANG environment variable (highest priority: zh / en)
// 2. POSIX locale env vars (LC_ALL, LC_MESSAGES, LANG)
// 3. OS-level user locale (e.g. Windows GetUserDefaultLocaleName)
// 4. Fallback to English (en).
func Current() Lang {
	if raw := strings.TrimSpace(os.Getenv("GKIT_LANG")); raw != "" {
		if l, ok := parseLang(raw); ok {
			return l
		}
	}
	for _, key := range []string{"LC_ALL", "LC_MESSAGES", "LANG"} {
		if raw := strings.TrimSpace(os.Getenv(key)); raw != "" {
			if l, ok := parseLang(raw); ok {
				return l
			}
		}
	}
	if raw := strings.TrimSpace(detectOSLocale()); raw != "" {
		if l, ok := parseLang(raw); ok {
			return l
		}
	}
	return LangEN
}

func parseLang(raw string) (Lang, bool) {
	lower := strings.ToLower(strings.TrimSpace(raw))
	switch {
	case strings.HasPrefix(lower, "zh"):
		return LangZH, true
	case strings.HasPrefix(lower, "en"), lower == "c", lower == "posix":
		return LangEN, true
	default:
		return "", false
	}
}

// IsZH reports whether the active language is Chinese.
func IsZH() bool {
	return Current() == LangZH
}

// T returns zh when the active language is Chinese, otherwise en.
func T(en, zh string) string {
	if IsZH() {
		return zh
	}
	return en
}

// Tf formats zh or en with args according to the active language.
func Tf(en, zh string, args ...any) string {
	return fmt.Sprintf(T(en, zh), args...)
}
