package synapseutil

import (
	"os"
	"path/filepath"
	"testing"
)

func TestReadYAMLFilesAndStringAt(t *testing.T) {
	dir := t.TempDir()
	first := filepath.Join(dir, "first.yaml")
	second := filepath.Join(dir, "second.yaml")

	if err := os.WriteFile(first, []byte("auth:\n  registration_shared_secret: first\nserver:\n  addr: ':8008'\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(second, []byte("auth:\n  registration_shared_secret: second\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	cfg, err := ReadYAMLFiles([]string{first, second})
	if err != nil {
		t.Fatal(err)
	}

	if got := StringAt(cfg, "auth", "registration_shared_secret"); got != "second" {
		t.Fatalf("secret = %q", got)
	}

	if got := StringAt(cfg, "server", "addr"); got != ":8008" {
		t.Fatalf("shallow merge lost server.addr: %q", got)
	}
}

func TestReadTrimmedFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "secret")
	if err := os.WriteFile(path, []byte(" value \n"), 0o600); err != nil {
		t.Fatal(err)
	}

	got, err := ReadTrimmedFile(path)
	if err != nil || got != "value" {
		t.Fatalf("ReadTrimmedFile = %q, %v", got, err)
	}
}
