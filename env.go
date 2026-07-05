package main

import (
	"log"
	"os"
	"path/filepath"
	"strings"
)

// loadDotEnv loads a .env file sitting next to the binary (the scp-deploy
// case), falling back to the working directory (the `go run .` case).
// Real environment variables take precedence over .env values.
func loadDotEnv() {
	candidates := []string{}
	if exe, err := os.Executable(); err == nil {
		candidates = append(candidates, filepath.Join(filepath.Dir(exe), ".env"))
	}
	candidates = append(candidates, ".env")

	for _, path := range candidates {
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		for _, line := range strings.Split(string(data), "\n") {
			line = strings.TrimSpace(line)
			if line == "" || strings.HasPrefix(line, "#") {
				continue
			}
			key, val, ok := strings.Cut(line, "=")
			if !ok {
				continue
			}
			key = strings.TrimSpace(key)
			val = strings.Trim(strings.TrimSpace(val), `"'`)
			if os.Getenv(key) == "" {
				os.Setenv(key, val)
			}
		}
		log.Printf("loaded config from %s", path)
		return
	}
	log.Printf("no .env file found (looked next to binary and in cwd)")
}
