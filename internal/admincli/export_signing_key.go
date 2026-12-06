// Command export_signing_key печатает публичную часть Synapse-совместимого
// signing key в plain-формате или в формате old_signing_keys (-x).
// Upstream CLI: synapse/_scripts/export_signing_key.py (pin в NOTICE).
// SPDX-License-Identifier: AGPL-3.0-or-later
package admincli

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/aisa-it/syngo/internal/federation/signing"
)

func ExportSigningKey(args []string, stdin io.Reader, stdout io.Writer, now time.Time) error {
	forConfig := false
	expiry := now.Add(6 * time.Hour).UnixMilli()
	var files []string

	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "-h" || arg == "--help":
			_, _ = fmt.Fprintln(stdout, "usage: export_signing_key [-x] [--expiry-ts MS] key_file...")
			return flag.ErrHelp
		case arg == "-x":
			forConfig = true
		case arg == "--expiry-ts":
			if i+1 >= len(args) {
				return errors.New("--expiry-ts requires milliseconds")
			}
			value, err := strconv.ParseInt(args[i+1], 10, 64) // #nosec G602 -- i+1 проверен непосредственно выше.
			if err != nil {
				return fmt.Errorf("invalid --expiry-ts: %w", err)
			}
			i++
			expiry = value
		case strings.HasPrefix(arg, "--expiry-ts="):
			value, err := strconv.ParseInt(strings.TrimPrefix(arg, "--expiry-ts="), 10, 64)
			if err != nil {
				return fmt.Errorf("invalid --expiry-ts: %w", err)
			}
			expiry = value
		case strings.HasPrefix(arg, "-") && arg != "-":
			return fmt.Errorf("unknown option %s", arg)
		default:
			files = append(files, arg)
		}
	}
	if len(files) == 0 {
		return errors.New("at least one key_file is required")
	}

	for _, path := range files {
		var key signing.Key
		var err error
		if path == "-" {
			var raw []byte
			raw, err = io.ReadAll(io.LimitReader(stdin, 1<<20))
			if err == nil {
				key, err = signing.ParseKeyFile(string(raw))
			}
		} else {
			// Export публичного ключа должен читать и upstream-файлы 0640;
			// строгий режим 0600 обязателен при запуске сервера, а не здесь.
			var raw []byte
			raw, err = os.ReadFile(path) //nolint:gosec // путь явно задаёт оператор
			if err == nil {
				key, err = signing.ParseKeyFile(string(raw))
			}
		}
		if err != nil {
			return fmt.Errorf("read key %s: %w", path, err)
		}

		if forConfig {
			_, err = fmt.Fprintf(stdout, "  %q: { key: %q, expired_ts: %d }\n", key.KeyID, key.Public(), expiry)
		} else {
			_, err = fmt.Fprintf(stdout, "%s %s\n", key.KeyID, key.Public())
		}
		if err != nil {
			return err
		}
	}
	return nil
}
