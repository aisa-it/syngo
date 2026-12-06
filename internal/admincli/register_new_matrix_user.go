// Command register_new_matrix_user создаёт пользователя через совместимый с
// Synapse /_synapse/admin/v1/register без установки Synapse или Python.
//
// Upstream CLI: synapse/_scripts/register_new_matrix_user.py (pin в NOTICE).
// SPDX-License-Identifier: AGPL-3.0-or-later
package admincli

import (
	"bufio"
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha1" //nolint:gosec // HMAC-SHA1 предписан Synapse registration API.
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"strings"
	"time"

	synconfig "github.com/aisa-it/syngo/internal/config"
	"github.com/aisa-it/syngo/internal/synapseutil"
	"golang.org/x/term"
)

const defaultServerURL = "http://localhost:8008"

var errUserExists = errors.New("user already exists")

type stringList []string

func (s *stringList) String() string { return strings.Join(*s, ",") }
func (s *stringList) Set(value string) error {
	*s = append(*s, value)
	return nil
}

func RegisterNewMatrixUser(args []string, stdin *os.File, stdout, stderr io.Writer) error {
	fs := flag.NewFlagSet("register_new_matrix_user", flag.ContinueOnError)
	fs.SetOutput(stderr)

	var configs stringList
	fs.Var(&configs, "c", "path to server YAML config (repeatable; shallow merge)")
	fs.Var(&configs, "config", "path to server YAML config (repeatable)")

	user := fs.String("user", "", "localpart of the new user (prompted if omitted)")
	fs.StringVar(user, "u", "", "localpart of the new user (shorthand)")
	password := fs.String("password", "", "new password (prompted if omitted)")
	fs.StringVar(password, "p", "", "new password (shorthand)")
	passwordFile := fs.String("password-file", "", "file containing the new password")
	secret := fs.String("shared-secret", "", "registration shared secret")
	fs.StringVar(secret, "k", "", "registration shared secret (shorthand)")
	admin := fs.Bool("admin", false, "register as admin (prompted if role is omitted)")
	fs.BoolVar(admin, "a", false, "register as admin (shorthand)")
	noAdmin := fs.Bool("no-admin", false, "register as a regular user")
	existsOK := fs.Bool("exists-ok", false, "succeed without changes if the user exists")
	userType := fs.String("user_type", "", "Synapse user type (not supported by the shared-secret endpoint)")
	fs.StringVar(userType, "user-type", "", "Synapse user type (not supported by the shared-secret endpoint)")
	fs.StringVar(userType, "t", "", "Synapse user type (not supported by the shared-secret endpoint; shorthand)")

	if err := fs.Parse(args); err != nil {
		return err
	}

	if fs.NArg() > 1 {
		return fmt.Errorf("expected at most one server_url, got %d", fs.NArg())
	}

	if *userType != "" {
		return errors.New("user_type is not supported by the shared-secret registration endpoint; use the Synapse admin API for typed users")
	}

	if len(configs) > 0 && *secret != "" {
		return errors.New("-c/--config and -k/--shared-secret are mutually exclusive")
	}

	if *password != "" && *passwordFile != "" {
		return errors.New("-p/--password and --password-file are mutually exclusive")
	}

	adminSet, noAdminSet := false, false
	fs.Visit(func(f *flag.Flag) {
		switch f.Name {
		case "a", "admin":
			adminSet = true
		case "no-admin":
			noAdminSet = true
		}
	})
	if adminSet && noAdminSet {
		return errors.New("--admin and --no-admin are mutually exclusive")
	}

	cfg := map[string]any{}
	var err error
	if len(configs) > 0 {
		if cfg, err = synapseutil.ReadYAMLFiles(configs); err != nil {
			return err
		}
	}

	sharedSecret := *secret
	if sharedSecret == "" {
		sharedSecret = os.Getenv(synconfig.EnvRegistrationSharedSecret)
	}
	if sharedSecret == "" {
		sharedSecret, err = secretFromConfig(cfg)
		if err != nil {
			return err
		}
	}
	if sharedSecret == "" {
		return fmt.Errorf("no registration shared secret: use -k, -c or $%s", synconfig.EnvRegistrationSharedSecret)
	}

	newPassword := *password
	if *passwordFile != "" {
		newPassword, err = synapseutil.ReadTrimmedFile(*passwordFile)
		if err != nil {
			return err
		}
	}

	input := bufio.NewReader(stdin)
	if *user == "" {
		defaultUser := os.Getenv("USER")
		if defaultUser != "" {
			_, _ = fmt.Fprintf(stdout, "New user localpart [%s]: ", defaultUser)
		} else {
			_, _ = fmt.Fprint(stdout, "New user localpart: ")
		}

		line, readErr := input.ReadString('\n')
		if readErr != nil && !errors.Is(readErr, io.EOF) {
			return readErr
		}
		line = strings.TrimSpace(line)
		if line == "" {
			line = defaultUser
		}
		if line == "" {
			return errors.New("invalid user name")
		}
		*user = line
	}

	if newPassword == "" {
		newPassword, err = synapseutil.PromptPassword(stdin, input, stdout, true)
		if err != nil {
			return err
		}
	}

	isAdmin := *admin && !*noAdmin
	if !adminSet && !noAdminSet {
		// В пакетном режиме безопасный дефолт — обычный пользователь. Вопрос нужен
		// только человеку за терминалом, как в upstream CLI.
		if term.IsTerminal(int(stdin.Fd())) {
			_, _ = fmt.Fprint(stdout, "Make admin [no]: ")
			answer, readErr := input.ReadString('\n')
			if readErr != nil && !errors.Is(readErr, io.EOF) {
				return readErr
			}
			switch strings.ToLower(strings.TrimSpace(answer)) {
			case "y", "yes", "true":
				isAdmin = true
			default:
				isAdmin = false
			}
		} else {
			isAdmin = false
		}
	}

	serverURL := defaultServerURL
	if fs.NArg() == 1 {
		serverURL = fs.Arg(0)
	} else {
		serverURL = configuredServerURL(cfg)
		if serverURL == "" {
			serverURL = defaultServerURL
			_, _ = fmt.Fprintf(stderr, "No server url or suitable listener found. Defaulting to %s.\n", defaultServerURL)
		}
	}

	return requestRegistration(context.Background(), http.DefaultClient, serverURL, sharedSecret, *user, newPassword, isAdmin, *existsOK, stdout)
}

func secretFromConfig(cfg map[string]any) (string, error) {
	if value := synapseutil.StringAt(cfg, "auth", "registration_shared_secret"); value != "" {
		return value, nil
	}

	inline := synapseutil.StringAt(cfg, "registration_shared_secret")
	path := synapseutil.StringAt(cfg, "registration_shared_secret_path")
	if inline != "" && path != "" {
		return "", errors.New("registration_shared_secret and registration_shared_secret_path are both defined")
	}
	if inline != "" {
		return inline, nil
	}
	if path != "" {
		value, err := synapseutil.ReadTrimmedFile(path)
		if err != nil {
			return "", err
		}
		if value == "" {
			return "", errors.New("registration_shared_secret_path is empty")
		}
		return value, nil
	}

	return "", nil
}

func configuredServerURL(cfg map[string]any) string {
	if value := synapseutil.StringAt(cfg, "server", "public_baseurl"); value != "" {
		return value
	}

	address := synapseutil.StringAt(cfg, "server", "addr")
	if env := os.Getenv(synconfig.EnvServerAddr); env != "" {
		address = env
	}
	if address != "" {
		if strings.HasPrefix(address, "http://") || strings.HasPrefix(address, "https://") {
			return address
		}
		_, port, err := net.SplitHostPort(address)
		if err == nil && port != "" {
			return "http://localhost:" + port
		}
		return "http://" + address
	}

	// Legacy Synapse homeserver.yaml: первый не-TLS client listener.
	if listeners, ok := cfg["listeners"].([]any); ok {
		for _, raw := range listeners {
			listener, ok := raw.(map[string]any)
			if !ok || listener["type"] != "http" || listener["tls"] == true {
				continue
			}
			resources, _ := listener["resources"].([]any)
			for _, rawResource := range resources {
				resource, _ := rawResource.(map[string]any)
				names, _ := resource["names"].([]any)
				for _, name := range names {
					if name == "client" {
						if port, ok := listener["port"].(int); ok {
							return fmt.Sprintf("http://localhost:%d", port)
						}
					}
				}
			}
		}
	}

	return ""
}

func requestRegistration(ctx context.Context, client *http.Client, serverURL, secret, user, password string, admin, existsOK bool, out io.Writer) error {
	url := strings.TrimRight(serverURL, "/") + "/_synapse/admin/v1/register"
	requestCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(requestCtx, http.MethodGet, url, http.NoBody)
	if err != nil {
		return err
	}

	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("get registration nonce: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return registrationHTTPError(resp, false)
	}

	var nonceBody struct {
		Nonce string `json:"nonce"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&nonceBody); err != nil {
		return fmt.Errorf("decode registration nonce: %w", err)
	}
	if nonceBody.Nonce == "" {
		return errors.New("registration nonce is empty")
	}

	role := "notadmin"
	if admin {
		role = "admin"
	}
	mac := hmac.New(sha1.New, []byte(secret))
	for i, part := range []string{nonceBody.Nonce, user, password, role} {
		if i > 0 {
			_, _ = mac.Write([]byte{0})
		}
		_, _ = mac.Write([]byte(part))
	}

	payload := map[string]any{
		"nonce": nonceBody.Nonce, "username": user, "password": password,
		"admin": admin, "mac": hex.EncodeToString(mac.Sum(nil)),
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	_, _ = fmt.Fprintln(out, "Sending registration request...")
	post, err := http.NewRequestWithContext(requestCtx, http.MethodPost, url, bytes.NewReader(raw))
	if err != nil {
		return err
	}
	post.Header.Set("Content-Type", "application/json")

	resp, err = client.Do(post)
	if err != nil {
		return fmt.Errorf("register user: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		err := registrationHTTPError(resp, existsOK)
		if errors.Is(err, errUserExists) {
			_, _ = fmt.Fprintln(out, "User already exists. Skipping.")
			return nil
		}
		return err
	}

	_, _ = fmt.Fprintln(out, "Success!")
	return nil
}

func registrationHTTPError(resp *http.Response, existsOK bool) error {
	var body struct {
		ErrCode string `json:"errcode"`
		Error   string `json:"error"`
	}
	_ = json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&body)
	if existsOK && body.ErrCode == "M_USER_IN_USE" {
		return errUserExists
	}
	if body.Error != "" {
		return fmt.Errorf("registration failed: %s: %s", resp.Status, body.Error)
	}
	return fmt.Errorf("registration failed: %s", resp.Status)
}
