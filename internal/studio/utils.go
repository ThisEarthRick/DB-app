package studio

import (
	"crypto/rand"
	"encoding/hex"
	"strconv"
	"strings"
	"unicode"
)

func Uid() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "fallback-id"
	}
	return hex.EncodeToString(b)
}

func isIdentRune(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_'
}

func CleanIdentifier(raw, fallback string) string {
	if fallback == "" {
		fallback = "element"
	}
	s := strings.TrimSpace(raw)
	var b strings.Builder
	lastUnderscore := false
	for _, r := range s {
		if unicode.IsSpace(r) || !isIdentRune(r) {
			if !lastUnderscore {
				b.WriteRune('_')
				lastUnderscore = true
			}
			continue
		}
		b.WriteRune(r)
		lastUnderscore = r == '_'
	}
	out := strings.Trim(b.String(), "_")
	if out == "" {
		return fallback
	}
	return out
}

func SnakeName(raw string) string {
	return strings.ToLower(CleanIdentifier(raw, "x"))
}

func UniqueName(base string, taken map[string]bool, fallback string) string {
	if fallback == "" {
		fallback = "element"
	}
	candidate := CleanIdentifier(base, fallback)
	if !taken[strings.ToLower(candidate)] {
		taken[strings.ToLower(candidate)] = true
		return candidate
	}
	i := 2
	for taken[strings.ToLower(candidate)+"_"+strconv.Itoa(i)] {
		i++
	}
	next := candidate + "_" + strconv.Itoa(i)
	taken[strings.ToLower(next)] = true
	return next
}
