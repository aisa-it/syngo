package admincli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/aisa-it/syngo/internal/federation/signing"
)

func TestGenerateSigningKeyStdout(t *testing.T) {
	var out strings.Builder
	if err := GenerateSigningKey(nil, &out, &strings.Builder{}); err != nil {
		t.Fatal(err)
	}
	key, err := signing.ParseKeyFile(out.String())
	if err != nil {
		t.Fatal(err)
	}
	if len(key.KeyID) != len("ed25519:a_")+4 || !strings.HasPrefix(key.KeyID, "ed25519:a_") {
		t.Fatalf("key id = %q", key.KeyID)
	}
}

func TestGenerateSigningKeyProtectsExistingFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "server.key")
	if err := GenerateSigningKey([]string{"-o", path}, &strings.Builder{}, &strings.Builder{}); err != nil {
		t.Fatal(err)
	}
	if _, err := signing.LoadKeyFile(path); err != nil {
		t.Fatal(err)
	}
	if err := GenerateSigningKey([]string{"-o", path}, &strings.Builder{}, &strings.Builder{}); err == nil {
		t.Fatal("existing key overwritten without --force")
	}
	info, err := os.Stat(path)
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("mode = %v, %v", info.Mode(), err)
	}
}
