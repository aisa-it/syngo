package admincli

import (
	"context"
	"crypto/hmac"
	"crypto/sha1"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func emptyInput(t *testing.T) *os.File {
	t.Helper()
	path := filepath.Join(t.TempDir(), "stdin")
	if err := os.WriteFile(path, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = f.Close() })
	return f
}

func TestRegisterNewMatrixUser(t *testing.T) {
	var registered bool
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/_synapse/admin/v1/register" {
			http.NotFound(w, r)
			return
		}
		switch r.Method {
		case http.MethodGet:
			_ = json.NewEncoder(w).Encode(map[string]string{"nonce": "test-nonce"})
		case http.MethodPost:
			var body map[string]any
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Error(err)
				return
			}
			if body["username"] != "alice" || body["password"] != "secret-password" || body["admin"] != true {
				t.Errorf("unexpected request: %#v", body)
			}
			mac := hmac.New(sha1.New, []byte("shared-secret"))
			for i, part := range []string{"test-nonce", "alice", "secret-password", "admin"} {
				if i > 0 {
					mac.Write([]byte{0})
				}
				mac.Write([]byte(part))
			}
			if body["mac"] != fmt.Sprintf("%x", mac.Sum(nil)) {
				t.Errorf("bad mac: %v", body["mac"])
			}
			registered = true
			_ = json.NewEncoder(w).Encode(map[string]string{"user_id": "@alice:test.local"})
		default:
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
	}))
	defer server.Close()

	var out, errOut strings.Builder
	err := RegisterNewMatrixUser(context.Background(), []string{"-k", "shared-secret", "-u", "alice", "-p", "secret-password", "-a", server.URL}, emptyInput(t), &out, &errOut)
	if err != nil {
		t.Fatal(err)
	}
	if !registered || !strings.Contains(out.String(), "Success!") {
		t.Fatalf("registered=%v output=%q", registered, out.String())
	}
}

func TestRegisterExistsOK(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			_ = json.NewEncoder(w).Encode(map[string]string{"nonce": "nonce"})
			return
		}
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]string{"errcode": "M_USER_IN_USE", "error": "User ID already taken"})
	}))
	defer server.Close()

	var out strings.Builder
	if err := RegisterNewMatrixUser(context.Background(), []string{"-k", "secret", "-u", "alice", "-p", "password", "--no-admin", "--exists-ok", server.URL}, emptyInput(t), &out, &out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "User already exists. Skipping.") || strings.Contains(out.String(), "Success!") {
		t.Fatalf("output = %q", out.String())
	}
}

func TestRegisterConfigAndPasswordFile(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			_ = json.NewEncoder(w).Encode(map[string]string{"nonce": "nonce"})
			return
		}
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		if body["username"] != "bob" || body["password"] != "file-password" || body["admin"] != false {
			t.Errorf("unexpected request: %#v", body)
		}
		_ = json.NewEncoder(w).Encode(map[string]string{"user_id": "@bob:test.local"})
	}))
	defer server.Close()

	dir := t.TempDir()
	configPath := filepath.Join(dir, "config.yaml")
	passwordPath := filepath.Join(dir, "password")
	config := fmt.Sprintf("server:\n  public_baseurl: %q\nauth:\n  registration_shared_secret: config-secret\n", server.URL)
	if err := os.WriteFile(configPath, []byte(config), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(passwordPath, []byte("file-password\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	var out strings.Builder
	if err := RegisterNewMatrixUser(context.Background(), []string{"-c", configPath, "--password-file", passwordPath, "-u", "bob", "--no-admin"}, emptyInput(t), &out, &out); err != nil {
		t.Fatal(err)
	}
}

func TestRegisterRejectsUserType(t *testing.T) {
	err := RegisterNewMatrixUser(context.Background(), []string{"-k", "secret", "-u", "bot", "-p", "password", "-a", "-t", "bot"}, emptyInput(t), &strings.Builder{}, &strings.Builder{})
	if err == nil || !strings.Contains(err.Error(), "not supported") {
		t.Fatalf("error = %v", err)
	}
}

func TestSecretFromLegacyConfig(t *testing.T) {
	path := filepath.Join(t.TempDir(), "secret")
	if err := os.WriteFile(path, []byte("from-file\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg := map[string]any{"registration_shared_secret_path": path}
	if got, err := secretFromConfig(cfg); err != nil || got != "from-file" {
		t.Fatalf("secret = %q, %v", got, err)
	}
}
