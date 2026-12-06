package admincli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/aisa-it/syngo/internal/auth"
)

func inputFile(t *testing.T, value string) *os.File {
	t.Helper()
	path := filepath.Join(t.TempDir(), "input")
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

func TestHashPasswordArgon2(t *testing.T) {
	var out, errOut strings.Builder
	if err := HashPassword([]string{"-p", "password-1"}, inputFile(t, ""), &out, &errOut); err != nil {
		t.Fatal(err)
	}
	hash := strings.TrimSpace(out.String())
	if !strings.HasPrefix(hash, "$argon2id$") {
		t.Fatalf("hash = %q", hash)
	}
	ok, err := auth.NewMultiHasher().Verify(hash, "password-1")
	if err != nil || !ok {
		t.Fatalf("Verify = %v, %v", ok, err)
	}
}

func TestHashPasswordBcryptConfig(t *testing.T) {
	configPath := filepath.Join(t.TempDir(), "homeserver.yaml")
	if err := os.WriteFile(configPath, []byte("bcrypt_rounds: 4\npassword_config:\n  pepper: pepper-value\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	var out, errOut strings.Builder
	if err := HashPassword([]string{"--bcrypt", "-c", configPath, "-p", "password-1"}, inputFile(t, ""), &out, &errOut); err != nil {
		t.Fatal(err)
	}
	hash := strings.TrimSpace(out.String())
	if !strings.HasPrefix(hash, "$2") {
		t.Fatalf("hash = %q", hash)
	}
	ok, err := auth.NewMultiHasher().WithBcryptPepper("pepper-value").Verify(hash, "password-1")
	if err != nil || !ok {
		t.Fatalf("Verify = %v, %v", ok, err)
	}
}

func TestHashPasswordReadsNonTerminalInput(t *testing.T) {
	var out strings.Builder
	if err := HashPassword([]string{}, inputFile(t, "stdin-password\n"), &out, &strings.Builder{}); err != nil {
		t.Fatal(err)
	}
	hash := strings.TrimSpace(out.String())
	ok, err := auth.NewMultiHasher().Verify(hash, "stdin-password")
	if err != nil || !ok {
		t.Fatalf("Verify = %v, %v", ok, err)
	}
}

func TestHashPasswordRejectsHighBcryptCost(t *testing.T) {
	err := HashPassword([]string{"--bcrypt", "--bcrypt-rounds=16", "-p", "password"}, inputFile(t, ""), &strings.Builder{}, &strings.Builder{})
	if err == nil || !strings.Contains(err.Error(), "between 4 and 15") {
		t.Fatalf("error = %v", err)
	}
}
