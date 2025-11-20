package utils

import (
	"fmt"
	"strings"
)

// GenerateSlug generates a URL-friendly slug from a string
func GenerateSlug(s string) string {
	// Convert to lowercase
	slug := strings.ToLower(s)

	// Replace spaces with hyphens
	slug = strings.ReplaceAll(slug, " ", "-")

	// Remove special characters (keep only alphanumeric and hyphens)
	validSlugChars := ""
	for _, char := range slug {
		if (char >= 'a' && char <= 'z') || (char >= '0' && char <= '9') || char == '-' {
			validSlugChars += string(char)
		}
	}

	// Replace multiple hyphens with single hyphen
	for strings.Contains(validSlugChars, "--") {
		validSlugChars = strings.ReplaceAll(validSlugChars, "--", "-")
	}

	// Remove leading/trailing hyphens
	validSlugChars = strings.Trim(validSlugChars, "-")

	return validSlugChars
}

// StringToPointer converts a string to a pointer
func StringToPointer(s string) *string {
	return &s
}

// PointerToString converts a string pointer to string
func PointerToString(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// TruncateString truncates a string to the specified length
func TruncateString(s string, maxLength int) string {
	if len(s) <= maxLength {
		return s
	}
	return s[:maxLength] + "..."
}

// ContainsIgnoreCase checks if a string contains another string (case-insensitive)
func ContainsIgnoreCase(haystack, needle string) bool {
	return strings.Contains(strings.ToLower(haystack), strings.ToLower(needle))
}

// JoinStrings joins strings with a separator, filtering out empty strings
func JoinStrings(separator string, strs ...string) string {
	var filtered []string
	for _, s := range strs {
		if !IsEmptyString(s) {
			filtered = append(filtered, TrimString(s))
		}
	}
	return strings.Join(filtered, separator)
}

// FormatName formats a name by capitalizing first letter of each word
func FormatName(name string) string {
	words := strings.Fields(name)
	for i, word := range words {
		if len(word) > 0 {
			words[i] = strings.ToUpper(string(word[0])) + strings.ToLower(word[1:])
		}
	}
	return strings.Join(words, " ")
}

// ReplaceMultiple replaces multiple substrings in a string
func ReplaceMultiple(s string, replacements map[string]string) string {
	result := s
	for old, new := range replacements {
		result = strings.ReplaceAll(result, old, new)
	}
	return result
}

// SplitAndTrim splits a string and trims each part
func SplitAndTrim(s, separator string) []string {
	parts := strings.Split(s, separator)
	trimmed := make([]string, 0, len(parts))
	for _, part := range parts {
		trimmedPart := strings.TrimSpace(part)
		if trimmedPart != "" {
			trimmed = append(trimmed, trimmedPart)
		}
	}
	return trimmed
}

// StringToInt converts a string to int with a default value
func StringToInt(s string, defaultValue int) int {
	var num int
	_, err := fmt.Sscanf(s, "%d", &num)
	if err != nil {
		return defaultValue
	}
	return num
}
