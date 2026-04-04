package handler

import (
	"regexp"
	"strings"
)

// ValidateUsername checks if username is valid
func ValidateUsername(username string) bool {
	if len(username) < 3 || len(username) > 50 {
		return false
	}
	matched, _ := regexp.MatchString("^[a-zA-Z0-9_-]+$", username)
	return matched
}

// ValidateEmail checks if email is valid
func ValidateEmail(email string) bool {
	matched, _ := regexp.MatchString("^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\\.[a-zA-Z]{2,}$", email)
	return matched
}

// ValidatePassword checks if password meets minimum requirements
func ValidatePassword(password string) bool {
	return len(password) >= 6
}

// TrimSpace removes leading/trailing whitespace from string pointer
func TrimSpace(s *string) {
	if s != nil {
		*s = strings.TrimSpace(*s)
	}
}
