package validator

import (
	"regexp"
	"strings"
)

func IsEmail(email string) bool {
	pattern := `^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`
	matched, _ := regexp.MatchString(pattern, email)
	return matched
}

func IsPhone(phone string) bool {
	pattern := `^1[3-9]\d{9}$`
	matched, _ := regexp.MatchString(pattern, phone)
	return matched
}

func IsNotEmpty(s string) bool {
	return strings.TrimSpace(s) != ""
}

func IsInRange(val, min, max int) bool {
	return val >= min && val <= max
}

func IsPositive(val float64) bool {
	return val > 0
}

func IsNonNegative(val int) bool {
	return val >= 0
}

func MinLength(s string, min int) bool {
	return len(s) >= min
}

func MaxLength(s string, max int) bool {
	return len(s) <= max
}

func IsValidStatus(status int, validStatuses []int) bool {
	for _, s := range validStatuses {
		if s == status {
			return true
		}
	}
	return false
}

func IsURL(url string) bool {
	pattern := `^https?://[^\s/$.?#].[^\s]*$`
	matched, _ := regexp.MatchString(pattern, url)
	return matched
}

func IsValidRating(rating int) bool {
	return rating >= 1 && rating <= 5
}
