package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func getEnv(key, fallback string) string {
	value, exists := os.LookupEnv(key)
	trimmedValue := strings.TrimSpace(value)

	if !exists || trimmedValue == "" {
		return fallback
	}
	return trimmedValue
}

func getEnvBool(key string, fallback bool) bool {
	value, exists := os.LookupEnv(key)
	if !exists {
		return fallback
	}

	parsedValue, err := strconv.ParseBool(value)
	if err != nil {
		return fallback
	}
	return parsedValue
}

func validatePort(key, value string) error {
	port, err := strconv.Atoi(value)
	if err != nil {
		return fmt.Errorf("%s must be a number: %w", key, err)
	}

	if port < 0 || port > 65535 {
		return fmt.Errorf("%s must be a number between 0 and 65535", key)
	}
	return nil
}
