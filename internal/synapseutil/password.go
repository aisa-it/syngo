package synapseutil

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"golang.org/x/term"
)

// PromptPassword читает непустой пароль. На терминале ввод скрыт и подтверждается;
// в неинтерактивном stdin читается одна строка без повторного подтверждения.
func PromptPassword(in *os.File, buffered *bufio.Reader, out io.Writer, confirm bool) (string, error) {
	if buffered == nil {
		buffered = bufio.NewReader(in)
	}

	read := func(prompt string) (string, error) {
		if _, err := fmt.Fprint(out, prompt); err != nil {
			return "", err
		}

		if term.IsTerminal(int(in.Fd())) {
			data, err := term.ReadPassword(int(in.Fd()))
			_, _ = fmt.Fprintln(out)

			return string(data), err
		}

		line, err := buffered.ReadString('\n')
		if err != nil && !errors.Is(err, io.EOF) {
			return "", err
		}
		if len(line) == 0 && errors.Is(err, io.EOF) {
			return "", errors.New("password is required on stdin")
		}

		return strings.TrimSuffix(strings.TrimSuffix(line, "\n"), "\r"), nil
	}

	password, err := read("Password: ")
	if err != nil {
		return "", err
	}

	if password == "" {
		return "", errors.New("password cannot be blank")
	}

	if confirm && term.IsTerminal(int(in.Fd())) {
		confirmation, err := read("Confirm password: ")
		if err != nil {
			return "", err
		}

		if password != confirmation {
			return "", errors.New("passwords do not match")
		}
	}

	return password, nil
}
