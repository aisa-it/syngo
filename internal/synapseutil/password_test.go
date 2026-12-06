package synapseutil

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func stdinWith(t *testing.T, value string) *os.File {
	t.Helper()

	path := filepath.Join(t.TempDir(), "stdin")
	if err := os.WriteFile(path, []byte(value), 0o600); err != nil {
		t.Fatal(err)
	}

	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = file.Close() })

	return file
}

func TestPromptPasswordNonTerminal(t *testing.T) {
	var out bytes.Buffer
	got, err := PromptPassword(stdinWith(t, "secret\n"), nil, &out, true)
	if err != nil || got != "secret" {
		t.Fatalf("PromptPassword = %q, %v", got, err)
	}
}

func TestPromptPasswordRejectsBlank(t *testing.T) {
	if _, err := PromptPassword(stdinWith(t, "\n"), nil, &bytes.Buffer{}, false); err == nil {
		t.Fatal("blank password accepted")
	}
}
