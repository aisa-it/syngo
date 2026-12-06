package admincli

import (
	"crypto/ed25519"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/aisa-it/syngo/internal/federation/signing"
)

func writeTestKey(t *testing.T) (string, signing.Key) {
	t.Helper()
	key := signing.Key{KeyID: "ed25519:a_test", Private: ed25519.NewKeyFromSeed(make([]byte, ed25519.SeedSize))}
	content, err := signing.EncodeKeyFile(key)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "key")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path, key
}

func TestExportSigningKey(t *testing.T) {
	path, key := writeTestKey(t)
	if err := os.Chmod(path, 0o640); err != nil { // upstream generate_signing_key использует 0640.
		t.Fatal(err)
	}
	var out strings.Builder
	if err := ExportSigningKey([]string{path}, strings.NewReader(""), &out, time.Now()); err != nil {
		t.Fatal(err)
	}
	if got, want := out.String(), key.KeyID+" "+key.Public()+"\n"; got != want {
		t.Fatalf("output = %q, want %q", got, want)
	}
}

func TestExportSigningKeyForConfigAfterFilename(t *testing.T) {
	path, key := writeTestKey(t)
	var out strings.Builder
	if err := ExportSigningKey([]string{path, "-x", "--expiry-ts", "123"}, strings.NewReader(""), &out, time.Now()); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), `"ed25519:a_test": { key: "`+key.Public()+`", expired_ts: 123 }`) {
		t.Fatalf("output = %q", out.String())
	}
}

func TestExportSigningKeyStdin(t *testing.T) {
	_, key := writeTestKey(t)
	content, _ := signing.EncodeKeyFile(key)
	var out strings.Builder
	if err := ExportSigningKey([]string{"-"}, strings.NewReader(content), &out, time.Now()); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), key.Public()) {
		t.Fatalf("output = %q", out.String())
	}
}
