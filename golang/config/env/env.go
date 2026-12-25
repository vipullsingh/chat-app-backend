// Package env reads configuration from environment variables. On first use
// it also loads a .env file from the working directory, if one exists.
package env

import (
	"bufio"
	"os"
	"strings"
	"sync"
)

var loadOnce sync.Once

// loadDotEnv sets variables from ./.env. Variables already present in the
// process environment win, so real environment settings override the file.
func loadDotEnv() {
	f, err := os.Open(".env")
	if err != nil {
		return
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, found := strings.Cut(line, "=")
		if !found {
			continue
		}
		key = strings.TrimSpace(key)
		value = strings.TrimSpace(value)
		if len(value) >= 2 && (value[0] == '"' || value[0] == '\'') && value[len(value)-1] == value[0] {
			value = value[1 : len(value)-1]
		}
		if _, exists := os.LookupEnv(key); !exists {
			os.Setenv(key, value)
		}
	}
}

// Get returns the value of key, or fallback if it is unset or empty.
func Get(key, fallback string) string {
	loadOnce.Do(loadDotEnv)
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

// MustGet returns the value of key and panics if it is unset or empty.
func MustGet(key string) string {
	v := Get(key, "")
	if v == "" {
		panic("missing required environment variable " + key + " (set it in the environment or in a .env file)")
	}
	return v
}
