package utils

import (
	crytorand "crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"math/rand"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"
)

func Random6Digit() int {
	return rand.Intn(900000) + 100000 // 100000–999999
}

func GenerateState() (string, error) {
	b := make([]byte, 32)
	_, err := crytorand.Read(b)
	if err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func DiffFromNowLargestUnit(t time.Time) string {
	now := time.Now()

	// Ensure t is before now for diff calculation
	if t.After(now) {
		t, now = now, t
	}

	years := 0
	months := 0

	// Count years
	for tmp := t.AddDate(1, 0, 0); !tmp.After(now); tmp = tmp.AddDate(1, 0, 0) {
		years++
		t = tmp
	}

	if years > 0 {
		return format(years, "y")
	}

	// Count months
	for tmp := t.AddDate(0, 1, 0); !tmp.After(now); tmp = tmp.AddDate(0, 1, 0) {
		months++
		t = tmp
	}

	if months > 0 {
		return format(months, "m")
	}

	// Remaining days
	days := int(now.Sub(t).Hours() / 24)
	return format(days, "d")
}

func format(value int, unit string) string {
	return strconv.Itoa(value) + unit
}

func GenerateUniqueString() string {
	b := make([]byte, 8) // 16 hex chars
	_, _ = crytorand.Read(b)
	return hex.EncodeToString(b)
}

func GetEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func SanitizeK8sName(name string) string {
	// Convert to lowercase
	name = strings.ToLower(name)

	// Remove all characters except a-z, 0-9, '-', '.'
	re := regexp.MustCompile(`[^a-z0-9\-.]`)
	name = re.ReplaceAllString(name, "")

	// Trim leading non-alphanumeric characters
	reStart := regexp.MustCompile(`^[^a-z0-9]+`)
	name = reStart.ReplaceAllString(name, "")

	// Trim trailing non-alphanumeric characters
	reEnd := regexp.MustCompile(`[^a-z0-9]+$`)
	name = reEnd.ReplaceAllString(name, "")

	return name
}

func EncodeBase64(input string) string {
	return base64.StdEncoding.EncodeToString([]byte(input))
}

func DecodeBase64(input string) (string, error) {
	decodedBytes, err := base64.StdEncoding.DecodeString(input)
	if err != nil {
		return "", err
	}
	return string(decodedBytes), nil
}

func AddPrefixS(input string) string {
	return "s" + input
}

func RemovePrefixS(input string) string {
	return strings.TrimPrefix(input, "s")
}
