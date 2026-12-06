// Command syngo-admin объединяет операторские утилиты SYNGO в одном бинаре.
// Upstream-имена поддерживаются через symlink-алиасы и диспетчеризацию argv[0].
// SPDX-License-Identifier: AGPL-3.0-or-later
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/aisa-it/syngo/internal/admincli"
)

func main() {
	err := admincli.Run(context.Background(), os.Args[0], os.Args[1:], os.Stdin, os.Stdout, os.Stderr, time.Now())
	if err == nil || errors.Is(err, flag.ErrHelp) {
		return
	}
	_, _ = fmt.Fprintln(os.Stderr, "syngo-admin:", err)
	os.Exit(1)
}
