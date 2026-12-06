// Command hash_password вычисляет хеш пароля без доступа к базе.
// По умолчанию используется argon2id SYNGO; --bcrypt создаёт Synapse-совместимый
// bcrypt с NFKC, pepper и обрезкой до 72 байт.
//
// Upstream CLI: synapse/_scripts/hash_password.py (pin в NOTICE).
// SPDX-License-Identifier: AGPL-3.0-or-later
package admincli

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strconv"

	"golang.org/x/crypto/bcrypt"
	"golang.org/x/text/unicode/norm"

	"github.com/aisa-it/syngo/internal/auth"
	"github.com/aisa-it/syngo/internal/synapseutil"
)

func HashPassword(args []string, stdin *os.File, stdout, stderr io.Writer) error {
	fs := flag.NewFlagSet("hash_password", flag.ContinueOnError)
	fs.SetOutput(stderr)
	password := fs.String("password", "", "password to hash (read from stdin or prompted if omitted)")
	fs.StringVar(password, "p", "", "password to hash (shorthand)")
	passwordFile := fs.String("password-file", "", "file containing the password")
	configPath := fs.String("config", "", "SYNGO or Synapse YAML config for pepper/bcrypt rounds")
	fs.StringVar(configPath, "c", "", "config path (shorthand)")
	format := fs.String("format", "argon2id", "hash format: argon2id or bcrypt")
	bcryptMode := fs.Bool("bcrypt", false, "use Synapse-compatible bcrypt (same as --format=bcrypt)")
	rounds := fs.Int("bcrypt-rounds", 12, "bcrypt cost (4-15; config bcrypt_rounds is the fallback)")

	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 0 {
		return errors.New("unexpected positional arguments")
	}
	if *password != "" && *passwordFile != "" {
		return errors.New("-p/--password and --password-file are mutually exclusive")
	}
	if *bcryptMode {
		*format = "bcrypt"
	}
	if *format != "argon2id" && *format != "bcrypt" {
		return fmt.Errorf("unsupported format %q", *format)
	}

	cfg := map[string]any{}
	var err error
	if *configPath != "" {
		if cfg, err = synapseutil.ReadYAMLFiles([]string{*configPath}); err != nil {
			return err
		}
	}

	if *format == "bcrypt" {
		roundsSet := false
		fs.Visit(func(f *flag.Flag) {
			if f.Name == "bcrypt-rounds" {
				roundsSet = true
			}
		})
		if !roundsSet {
			if raw, ok := cfg["bcrypt_rounds"]; ok {
				parsed, parseErr := strconv.Atoi(fmt.Sprint(raw))
				if parseErr != nil {
					return fmt.Errorf("invalid bcrypt_rounds %q", fmt.Sprint(raw))
				}
				*rounds = parsed
			}
		}
		if *rounds < 4 || *rounds > 15 {
			return errors.New("bcrypt rounds must be between 4 and 15 (SYNGO verification limit)")
		}
	}

	plain := *password
	if *passwordFile != "" {
		if plain, err = synapseutil.ReadTrimmedFile(*passwordFile); err != nil {
			return err
		}
	}
	if plain == "" {
		plain, err = synapseutil.PromptPassword(stdin, nil, stderr, true)
		if err != nil {
			return err
		}
	}

	plain = norm.NFKC.String(plain)
	if *format == "argon2id" {
		hash, err := auth.NewMultiHasher().Hash(plain)
		if err == nil {
			_, err = fmt.Fprintln(stdout, hash)
		}
		return err
	}

	pepper := synapseutil.StringAt(cfg, "auth", "password_pepper")
	if pepper == "" {
		pepper = synapseutil.StringAt(cfg, "password_config", "pepper")
	}
	secret := []byte(plain + pepper)
	if len(secret) > 72 {
		_, _ = fmt.Fprintf(stderr, "Password + pepper is too long (%d bytes); truncating to 72 bytes for bcrypt.\n", len(secret))
		secret = secret[:72]
	}
	hash, err := bcrypt.GenerateFromPassword(secret, *rounds)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintln(stdout, string(hash))
	return err
}
