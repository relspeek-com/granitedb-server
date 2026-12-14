package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadEnvFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), ".env")
	content := `# comment

MY_TEST_VAR=hello
QUOTED="world"
SINGLE='ok'
PRESET=should-not-be-overwritten
`
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

	t.Setenv("PRESET", "keepme")

	loadEnvFile(path)
	loadEnvFile(path + "-does-not-exist") // missing file must not fail

	if got := os.Getenv("MY_TEST_VAR"); got != "hello" {
		t.Errorf("MY_TEST_VAR: expected hello, got %q", got)
	}

	if got := os.Getenv("QUOTED"); got != "world" {
		t.Errorf("QUOTED: expected world, got %q", got)
	}

	if got := os.Getenv("SINGLE"); got != "ok" {
		t.Errorf("SINGLE: expected ok, got %q", got)
	}

	if got := os.Getenv("PRESET"); got != "keepme" {
		t.Errorf("PRESET: pre-existing env must not be overwritten, got %q", got)
	}
}
