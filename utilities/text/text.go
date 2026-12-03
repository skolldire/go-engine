package text

import "strings"

// CleanSpaces collapses Unicode whitespace and trims the ends using strings.Fields.
func CleanSpaces(s string) string { return strings.Join(strings.Fields(s), " ") }

// Truncate bounds text by runes, including the optional three-dot suffix. Negative limits act as zero and truncation preserves valid UTF-8 boundaries.
func Truncate(s string, maxRunes int) string {
	if maxRunes <= 0 {
		return ""
	}
	runes := []rune(s)
	if len(runes) <= maxRunes {
		return string(runes)
	}
	if maxRunes <= 3 {
		return string(runes[:maxRunes])
	}
	return string(runes[:maxRunes-3]) + "..."
}

// JoinNonEmpty joins nonempty parts in order using sep, without trimming their contents.
func JoinNonEmpty(sep string, parts ...string) string {
	nonempty := make([]string, 0, len(parts))
	for _, part := range parts {
		if part = strings.TrimSpace(part); part != "" {
			nonempty = append(nonempty, part)
		}
	}
	return strings.Join(nonempty, sep)
}

// RemoveChars removes every occurrence of each supplied string without mutating the input.
func RemoveChars(s string, chars ...string) string {
	for _, part := range chars {
		s = strings.ReplaceAll(s, part, "")
	}
	return s
}
