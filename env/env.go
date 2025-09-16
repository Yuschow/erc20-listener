package env

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func GetEnv(key, fallback string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return fallback
}

func GetEnvAsInt(key string, defaultVal int) int {
	if v := os.Getenv(key); v != "" {
		if i, err := strconv.Atoi(v); err == nil {
			return i
		}
	}
	return defaultVal
}

func GetEnvAsBool(key string, defaultVal bool) bool {
	if v := os.Getenv(key); v != "" {
		vv := strings.ToLower(v)
		return vv == "1" || vv == "true" || vv == "yes"
	}
	return defaultVal
}

func GetEnvAsUint(key string, defaultVal uint64) uint64 {
	v := GetEnv(key, "")
	if v == "" {
		return defaultVal
	}
	var n uint64
	_, _ = fmt.Sscan(v, &n)
	return n
}
