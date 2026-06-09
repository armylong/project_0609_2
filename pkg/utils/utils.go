package utils

import (
	"crypto/sha256"
	"encoding/hex"
	"math/rand"
	"strconv"
	"strings"
	"time"
)

func HashPassword(password string) string {
	h := sha256.New()
	h.Write([]byte(password))
	h.Write([]byte("ecommerce-platform-salt-2024"))
	return hex.EncodeToString(h.Sum(nil))
}

func GenerateOrderNo(prefix string) string {
	now := time.Now()
	ts := now.Format("20060102150405")
	r := rand.New(rand.NewSource(now.UnixNano()))
	suffix := r.Intn(9000) + 1000
	return prefix + ts + strconv.Itoa(suffix)
}

func GenerateSKU() string {
	now := time.Now()
	ts := now.Format("060102")
	r := rand.New(rand.NewSource(now.UnixNano()))
	suffix := r.Intn(900000) + 100000
	return "SKU" + ts + strconv.Itoa(suffix)
}

func ContainsString(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}

func ParseInt(s string, defaultVal int) int {
	v, err := strconv.Atoi(s)
	if err != nil {
		return defaultVal
	}
	return v
}

func ParseInt64(s string, defaultVal int64) int64 {
	v, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return defaultVal
	}
	return v
}

func StringToInt64(s string) (int64, error) {
	return strconv.ParseInt(s, 10, 64)
}

func TruncateString(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen]
}

func SanitizeSearch(s string) string {
	s = strings.TrimSpace(s)
	s = strings.ReplaceAll(s, "%", "\\%")
	s = strings.ReplaceAll(s, "_", "\\_")
	return s
}

func FormatAmount(amount float64) string {
	return strconv.FormatFloat(amount, 'f', 2, 64)
}

func CalculateDiscount(originalPrice, discountRate float64) float64 {
	return originalPrice * (1 - discountRate/100)
}

func InTimeRange(t, start, end time.Time) bool {
	return !t.Before(start) && !t.After(end)
}
