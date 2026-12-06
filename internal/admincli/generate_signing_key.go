// Command generate_signing_key создаёт Synapse-совместимый ed25519 signing key.
// Upstream CLI: synapse/_scripts/generate_signing_key.py (pin в NOTICE).
// SPDX-License-Identifier: AGPL-3.0-or-later
package admincli

import (
	"crypto/rand"
	"errors"
	"flag"
	"fmt"
	"io"
	"math/big"
	"os"

	"github.com/aisa-it/syngo/internal/federation/signing"
)

func GenerateSigningKey(args []string, stdout, stderr io.Writer) error {
	fs := flag.NewFlagSet("generate_signing_key", flag.ContinueOnError)
	fs.SetOutput(stderr)
	out := fs.String("o", "-", "output key file (default: stdout)")
	fs.StringVar(out, "output_file", "-", "output key file")
	fs.StringVar(out, "output-file", "-", "output key file")
	force := fs.Bool("force", false, "replace an existing key file")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 0 {
		return errors.New("unexpected positional arguments")
	}
	if *out == "" {
		return errors.New("output file cannot be empty")
	}

	version, err := randomVersion()
	if err != nil {
		return err
	}
	key, err := signing.Generate(version)
	if err != nil {
		return err
	}
	content, err := signing.EncodeKeyFile(key)
	if err != nil {
		return err
	}

	if *out == "-" {
		_, err = io.WriteString(stdout, content)
		return err
	}
	if !*force {
		if _, statErr := os.Stat(*out); statErr == nil {
			return fmt.Errorf("%s already exists; use --force to replace the server identity", *out)
		} else if !os.IsNotExist(statErr) {
			return statErr
		}
	}

	file, err := os.OpenFile(*out, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o600) //nolint:gosec // путь задаёт оператор
	if err != nil {
		return err
	}
	if err := file.Chmod(0o600); err != nil {
		_ = file.Close()
		return err
	}
	if _, err := file.WriteString(content); err != nil {
		_ = file.Close()
		return err
	}
	return file.Close()
}

func randomVersion() (string, error) {
	const alphabet = "abcdefghijklmnopqrstuvwxyz"
	result := make([]byte, 4)
	for i := range result {
		n, err := rand.Int(rand.Reader, big.NewInt(int64(len(alphabet))))
		if err != nil {
			return "", err
		}
		result[i] = alphabet[n.Int64()]
	}
	return "a_" + string(result), nil
}
