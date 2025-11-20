package utils

import "testing"

func TestValidateEmail(t *testing.T) {
	testCases := []struct {
		email    string
		expected bool
	}{
		{"test@example.com", true},
		{"user.name@example.co.uk", true},
		{"user+tag@example.com", true},
		{"invalid.email@", false},
		{"invalid@.com", false},
		{"invalid@domain", false},
		{"plainaddress", false},
		{"", false},
	}

	for _, tc := range testCases {
		result := ValidateEmail(tc.email)
		if result != tc.expected {
			t.Errorf("ValidateEmail(%q) = %v, want %v", tc.email, result, tc.expected)
		}
	}
}

func TestValidateName(t *testing.T) {
	testCases := []struct {
		name     string
		expected bool
	}{
		{"John Doe", true},
		{"A", false},
		{"Jo", true},
		{"", false},
		{"  ", false},
		{"ValidName", true},
		{" Valid Name ", true},
	}

	for _, tc := range testCases {
		result := ValidateName(tc.name)
		if result != tc.expected {
			t.Errorf("ValidateName(%q) = %v, want %v", tc.name, result, tc.expected)
		}
	}
}

func TestValidatePassword(t *testing.T) {
	testCases := []struct {
		password  string
		isValid   bool
		hasError  bool
	}{
		{"ValidPass123!", true, false},
		{"weak", false, true},
		{"NoDigit!", false, true},
		{"noupppercase123!", false, true},
		{"NOLOWERCASE123!", false, true},
		{"NoSpecial123", false, true},
		{"Test123", false, true},
	}

	for _, tc := range testCases {
		isValid, errMsg := ValidatePassword(tc.password)
		if isValid != tc.isValid {
			t.Errorf("ValidatePassword(%q) = %v, want %v", tc.password, isValid, tc.isValid)
		}
		if tc.hasError && errMsg == "" {
			t.Errorf("ValidatePassword(%q) expected error message, got empty", tc.password)
		}
	}
}

func TestTrimString(t *testing.T) {
	testCases := []struct {
		input    string
		expected string
	}{
		{"  hello  ", "hello"},
		{"hello", "hello"},
		{"\t\nhello\n\t", "hello"},
		{"", ""},
	}

	for _, tc := range testCases {
		result := TrimString(tc.input)
		if result != tc.expected {
			t.Errorf("TrimString(%q) = %q, want %q", tc.input, result, tc.expected)
		}
	}
}

func TestIsEmptyString(t *testing.T) {
	testCases := []struct {
		input    string
		expected bool
	}{
		{"", true},
		{"  ", true},
		{"\t\n", true},
		{"hello", false},
		{"  hello  ", false},
	}

	for _, tc := range testCases {
		result := IsEmptyString(tc.input)
		if result != tc.expected {
			t.Errorf("IsEmptyString(%q) = %v, want %v", tc.input, result, tc.expected)
		}
	}
}
