package admincli

import (
	"context"
	"errors"
	"flag"
	"strings"
	"testing"
	"time"
)

func TestRunRootHelp(t *testing.T) {
	var out strings.Builder
	if err := Run(context.Background(), "syngo-admin", []string{"--help"}, nil, &out, &strings.Builder{}, time.Now()); err != nil {
		t.Fatal(err)
	}
	for _, command := range []string{"register-user", "hash-password", "generate-signing-key", "export-signing-key", "review-recent-signups"} {
		if !strings.Contains(out.String(), command) {
			t.Errorf("help does not contain %q", command)
		}
	}
}

func TestRunHashPasswordSubcommand(t *testing.T) {
	var out strings.Builder
	err := Run(context.Background(), "syngo-admin", []string{"hash-password", "-p", "password-1"}, inputFile(t, ""), &out, &strings.Builder{}, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(strings.TrimSpace(out.String()), "$argon2id$") {
		t.Fatalf("output = %q", out.String())
	}
}

func TestRunUpstreamArgv0(t *testing.T) {
	var out strings.Builder
	err := Run(context.Background(), "/usr/local/bin/hash_password", []string{"-p", "password-1"}, inputFile(t, ""), &out, &strings.Builder{}, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(strings.TrimSpace(out.String()), "$argon2id$") {
		t.Fatalf("output = %q", out.String())
	}
}

func TestRunHelpForSubcommand(t *testing.T) {
	err := Run(context.Background(), "syngo-admin", []string{"help", "hash-password"}, nil, &strings.Builder{}, &strings.Builder{}, time.Now())
	if !errors.Is(err, flag.ErrHelp) {
		t.Fatalf("error = %v, want flag.ErrHelp", err)
	}
}

func TestRunUnknownCommand(t *testing.T) {
	err := Run(context.Background(), "syngo-admin", []string{"unknown"}, nil, &strings.Builder{}, &strings.Builder{}, time.Now())
	if err == nil || !strings.Contains(err.Error(), "unknown command") {
		t.Fatalf("error = %v", err)
	}
}
