package core

import (
	"strings"
	"unicode"
)

// splitWords splits s into words on any run of non-alphanumeric characters
// (e.g. `_`, `-`, ` `, `.`) and on lower→upper case boundaries, so inputs
// like "user_accounts", "user-accounts", "User Accounts" and "userAccounts"
// all produce the same words.
func splitWords(s string) []string {
	var words []string
	var cur []rune

	flush := func() {
		if len(cur) > 0 {
			words = append(words, string(cur))
			cur = cur[:0]
		}
	}

	runes := []rune(s)
	for i, r := range runes {
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) {
			flush()
			continue
		}
		if i > 0 && len(cur) > 0 {
			prev := runes[i-1]
			if (unicode.IsLower(prev) || unicode.IsDigit(prev)) && unicode.IsUpper(r) {
				flush()
			}
		}
		cur = append(cur, r)
	}

	flush()

	return words
}

// capitalize returns w with the first rune uppercased and the rest lowercased.
func capitalize(w string) string {
	if w == "" {
		return w
	}

	runes := []rune(w)
	runes[0] = unicode.ToUpper(runes[0])
	for i := 1; i < len(runes); i++ {
		runes[i] = unicode.ToLower(runes[i])
	}

	return string(runes)
}

func ToCamelCase(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}

	words := splitWords(s)
	var b strings.Builder
	for i, w := range words {
		if i == 0 {
			b.WriteString(strings.ToLower(w))
		} else {
			b.WriteString(capitalize(w))
		}
	}

	return b.String()
}

func ToPascalCase(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}

	words := splitWords(s)
	var b strings.Builder
	for _, w := range words {
		b.WriteString(capitalize(w))
	}

	return b.String()
}

func ToSnakeCase(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}

	words := splitWords(s)
	var b strings.Builder
	for i, w := range words {
		if i > 0 {
			b.WriteByte('_')
		}
		b.WriteString(strings.ToLower(w))
	}

	return b.String()
}

func ToKebabCase(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}

	words := splitWords(s)
	var b strings.Builder
	for i, w := range words {
		if i > 0 {
			b.WriteByte('-')
		}
		b.WriteString(strings.ToLower(w))
	}

	return b.String()
}
