package main

import (
	"bufio"
	"os"
	"strings"
)

// loadEnvFile loads KEY=VALUE pairs from path into the process environment.
// Variables that are already set are never overwritten and a missing file is
// not an error.
func loadEnvFile(path string) {
	file, err := os.Open(path)
	if err != nil {
		return
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		line = strings.TrimPrefix(line, "export ")

		key, value, found := strings.Cut(line, "=")
		if !found {
			continue
		}

		key = strings.TrimSpace(key)
		value = strings.TrimSpace(value)
		value = strings.Trim(value, `"'`)
		if key == "" {
			continue
		}

		if _, ok := os.LookupEnv(key); ok {
			continue
		}

		_ = os.Setenv(key, value)
	}
}
