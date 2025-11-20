package utils

import (
	"regexp"
	"strings"
	"unicode"
)

// ValidateEmail validates an email address format
func ValidateEmail(email string) bool {
	// Simple email validation regex
	emailRegex := regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)
	return emailRegex.MatchString(email)
}

// ValidateName validates a user name
func ValidateName(name string) bool {
	// Name should not be empty and should be between 2 and 100 characters
	trimmedName := strings.TrimSpace(name)
	return len(trimmedName) >= 2 && len(trimmedName) <= 100
}

// ValidatePassword validates password strength
func ValidatePassword(password string) (bool, string) {
	if len(password) < 8 {
		return false, "password must be at least 8 characters long"
	}

	hasUpper := false
	hasLower := false
	hasDigit := false
	hasSpecial := false

	for _, char := range password {
		switch {
		case unicode.IsUpper(char):
			hasUpper = true
		case unicode.IsLower(char):
			hasLower = true
		case unicode.IsDigit(char):
			hasDigit = true
		case !unicode.IsLetter(char) && !unicode.IsDigit(char):
			hasSpecial = true
		}
	}

	if !hasUpper {
		return false, "password must contain at least one uppercase letter"
	}
	if !hasLower {
		return false, "password must contain at least one lowercase letter"
	}
	if !hasDigit {
		return false, "password must contain at least one digit"
	}
	if !hasSpecial {
		return false, "password must contain at least one special character"
	}

	return true, ""
}

// TrimString removes leading and trailing whitespace
func TrimString(s string) string {
	return strings.TrimSpace(s)
}

// IsEmptyString checks if a string is empty or contains only whitespace
func IsEmptyString(s string) bool {
	return len(strings.TrimSpace(s)) == 0
}
