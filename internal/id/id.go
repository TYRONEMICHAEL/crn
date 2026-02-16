package id

import (
	"fmt"
	"math/rand"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const IDPrefix = "JOB"

var validIDPattern = regexp.MustCompile(`^JOB-[a-f0-9]{4}$`)
var hexSuffixPattern = regexp.MustCompile(`^[a-fA-F0-9]{4}$`)

func Generate(name string) string {
	timestamp := strconv.FormatInt(time.Now().UnixMilli(), 36)
	random := randomString(4)
	content := fmt.Sprintf("%s:%s:%s", name, timestamp, random)

	hash := uint32(5381)
	for i := 0; i < len(content); i++ {
		hash = ((hash << 5) + hash) ^ uint32(content[i])
	}

	suffix := fmt.Sprintf("%04x", hash&0xFFFF)
	return fmt.Sprintf("%s-%s", IDPrefix, suffix)
}

func IsValid(id string) bool {
	return validIDPattern.MatchString(strings.ToLower(id))
}

func Normalize(input string) (string, error) {
	trimmed := strings.TrimSpace(input)

	if strings.HasPrefix(strings.ToUpper(trimmed), "JOB-") {
		suffix := strings.ToLower(trimmed[4:])
		if !hexSuffixPattern.MatchString(suffix) {
			return "", fmt.Errorf("invalid job ID: %s. Expected format: JOB-xxxx (4 hex chars)", input)
		}
		return fmt.Sprintf("JOB-%s", suffix), nil
	}

	if hexSuffixPattern.MatchString(trimmed) {
		return fmt.Sprintf("JOB-%s", strings.ToLower(trimmed)), nil
	}

	return "", fmt.Errorf("invalid job ID: %s. Expected format: JOB-xxxx (4 hex chars)", input)
}

func randomString(n int) string {
	const chars = "abcdefghijklmnopqrstuvwxyz0123456789"
	b := make([]byte, n)
	for i := range b {
		b[i] = chars[rand.Intn(len(chars))]
	}
	return string(b)
}

func init() {
	rand.Seed(time.Now().UnixNano())
}
