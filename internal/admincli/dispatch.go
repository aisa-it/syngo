// Package admincli реализует единый operator CLI SYNGO. Команды доступны как
// подкоманды syngo-admin и через upstream-совместимые symlink-имена.
package admincli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/aisa-it/syngo/internal/build"
)

// BinaryName - каноническое имя общего бинаря.
const BinaryName = "syngo-admin"

// Run выбирает реализацию по подкоманде либо по имени symlink, через который
// вызван общий бинарь. now инжектируется для воспроизводимых тестов.
func Run(ctx context.Context, invokedAs string, args []string, stdin *os.File, stdout, stderr io.Writer, now time.Time) error {
	invoked := strings.TrimSuffix(filepath.Base(invokedAs), ".exe")

	switch invoked {
	case "register_new_matrix_user", "hash_password", "generate_signing_key", "export_signing_key", "synapse_review_recent_signups":
		return runCommand(ctx, invoked, args, stdin, stdout, stderr, now)
	}

	if len(args) == 0 {
		printUsage(stderr)
		return errors.New("command is required")
	}

	switch args[0] {
	case "-h", "--help":
		printUsage(stdout)
		return nil
	case "help":
		if len(args) == 1 {
			printUsage(stdout)
			return nil
		}
		if len(args) != 2 {
			return errors.New("usage: syngo-admin help <command>")
		}
		return runCommand(ctx, args[1], []string{"--help"}, stdin, stdout, stderr, now)
	case "version", "--version", "-version":
		if len(args) != 1 {
			return errors.New("version does not accept arguments")
		}
		_, err := fmt.Fprintln(stdout, build.String())
		return err
	default:
		if err := runCommand(ctx, args[0], args[1:], stdin, stdout, stderr, now); err != nil {
			return err
		}
		return nil
	}
}

func runCommand(ctx context.Context, command string, args []string, stdin *os.File, stdout, stderr io.Writer, now time.Time) error {
	switch command {
	case "register-user", "register_new_matrix_user":
		return RegisterNewMatrixUser(ctx, args, stdin, stdout, stderr)
	case "hash-password", "hash_password":
		return HashPassword(args, stdin, stdout, stderr)
	case "generate-signing-key", "generate_signing_key":
		return GenerateSigningKey(args, stdout, stderr)
	case "export-signing-key", "export_signing_key":
		return ExportSigningKey(args, stdin, stdout, now)
	case "review-recent-signups", "synapse_review_recent_signups":
		return ReviewRecentSignups(ctx, args, stdout, stderr, now)
	default:
		return fmt.Errorf("unknown command %q; use syngo-admin --help", command)
	}
}

func printUsage(out io.Writer) {
	_, _ = fmt.Fprintln(out, `Usage: syngo-admin <command> [options]

Commands:
  register-user            Register a user through the Synapse-compatible shared-secret API
  hash-password            Hash a password with Argon2id or Synapse-compatible bcrypt
  generate-signing-key     Generate an ed25519 server signing key
  export-signing-key       Print public signing keys in plain or old_signing_keys format
  review-recent-signups    Review recent users, device IPs and joined rooms (read-only)
  version                  Print build information

Upstream-compatible symlink names:
  register_new_matrix_user, hash_password, generate_signing_key,
  export_signing_key, synapse_review_recent_signups

Use syngo-admin help <command> for command options.`)
}
