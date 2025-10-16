package utils

import "time"

// GetCurrentUTCTime returns current UTC time in ISO 8601 format
func GetCurrentUTCTime() string {
    return time.Now().UTC().Format(time.RFC3339Nano)
}
