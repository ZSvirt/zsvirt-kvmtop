package util

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

// ReadFile reads entire file content as string.
func ReadFile(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

// TimeString returns current local time formatted like the C version.
func TimeString() string {
	return time.Now().Format("2006-01-02 15:04:05")
}

// ParseInt parses a decimal integer string.
func ParseInt(s string) (int, error) {
	v, err := strconv.ParseInt(s, 10, 32)
	if err != nil {
		return 0, fmt.Errorf("invalid data: %w", err)
	}
	return int(v), nil
}

// CalcDelta computes counter delta, discarding the interval when a counter resets.
func CalcDelta(newVal, oldVal, _ uint64) uint64 {
	if newVal >= oldVal {
		return newVal - oldVal
	}
	return 0
}
