// Command synapse_review_recent_signups выводит недавно созданных пользователей
// SYNGO, их IP и текущие join-комнаты. Утилита только читает PostgreSQL.
// Upstream CLI: synapse/_scripts/review_recent_signups.py (pin в NOTICE).
// SPDX-License-Identifier: AGPL-3.0-or-later
package admincli

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	synconfig "github.com/aisa-it/syngo/internal/config"
	"github.com/aisa-it/syngo/internal/synapseutil"
)

type configList []string

func (c *configList) String() string { return strings.Join(*c, ",") }
func (c *configList) Set(value string) error {
	*c = append(*c, value)
	return nil
}

type recentUser struct {
	userID       string
	createdAt    time.Time
	emails       []string
	ips          []string
	publicRooms  []string
	privateRooms []string
}

func ReviewRecentSignups(ctx context.Context, args []string, stdout, stderr io.Writer, now time.Time) error {
	fs := flag.NewFlagSet("synapse_review_recent_signups", flag.ContinueOnError)
	fs.SetOutput(stderr)
	var configs configList
	fs.Var(&configs, "c", "SYNGO YAML config (repeatable)")
	fs.Var(&configs, "config-path", "SYNGO YAML config (repeatable)")
	dsn := fs.String("dsn", "", "PostgreSQL DSN (otherwise $SYNGOD_DATABASE_DSN or database.dsn)")
	since := fs.String("since", "7d", "review registrations since this duration ago (s,m,h,d,w)")
	fs.StringVar(since, "s", "7d", "review duration (shorthand)")
	onlyUsers := fs.Bool("only-users", false, "print only user IDs")
	fs.BoolVar(onlyUsers, "u", false, "print only user IDs (shorthand)")
	excludeEmails := fs.Bool("exclude-emails", false, "exclude users with validated email (no such records in current SYNGO schema)")
	fs.BoolVar(excludeEmails, "e", false, "exclude users with validated email (shorthand)")
	excludeAppservice := fs.Bool("exclude-app-service", false, "exclude appservice users (no such records in current SYNGO schema)")
	fs.BoolVar(excludeAppservice, "a", false, "exclude appservice users (shorthand)")

	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 0 {
		return errors.New("unexpected positional arguments")
	}

	duration, err := parseReviewDuration(*since)
	if err != nil {
		return err
	}

	cfg := map[string]any{}
	if len(configs) > 0 {
		if cfg, err = synapseutil.ReadYAMLFiles(configs); err != nil {
			return err
		}
	}
	databaseDSN := *dsn
	if databaseDSN == "" {
		databaseDSN = os.Getenv(synconfig.EnvDatabaseDSN)
	}
	if databaseDSN == "" {
		databaseDSN = synapseutil.StringAt(cfg, "database", "dsn")
	}
	if databaseDSN == "" {
		return fmt.Errorf("database DSN is required: use --dsn, -c or $%s", synconfig.EnvDatabaseDSN)
	}

	pool, err := pgxpool.New(ctx, databaseDSN)
	if err != nil {
		return fmt.Errorf("configure database: %w", err)
	}
	defer pool.Close()
	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := pool.Ping(pingCtx); err != nil {
		return fmt.Errorf("connect database: %w", err)
	}

	users, err := loadRecentUsers(ctx, pool, now.Add(-duration))
	if err != nil {
		return err
	}
	for i := range users {
		user := &users[i]
		if *excludeEmails && len(user.emails) > 0 {
			continue
		}
		if *onlyUsers {
			if _, err := fmt.Fprintln(stdout, user.userID); err != nil {
				return err
			}
			continue
		}
		if err := printRecentUser(stdout, *user); err != nil {
			return err
		}
	}

	// В текущей схеме нет appservice-признака: -a принимается для совместимости,
	// но не меняет результат. -e выше исключает пользователей с email.
	return nil
}

func parseReviewDuration(raw string) (time.Duration, error) {
	if value, err := time.ParseDuration(strings.TrimSpace(raw)); err == nil && value > 0 {
		return value, nil
	}

	match := regexp.MustCompile(`(?i)^\s*(\d+(?:\.\d+)?)\s*([dw])\s*$`).FindStringSubmatch(raw)
	if match == nil {
		return 0, fmt.Errorf("invalid duration %q: use s, m, h, d or w", raw)
	}
	number, err := strconv.ParseFloat(match[1], 64)
	if err != nil || number <= 0 {
		return 0, fmt.Errorf("invalid duration %q", raw)
	}
	unit := 24 * time.Hour
	if strings.EqualFold(match[2], "w") {
		unit = 7 * 24 * time.Hour
	}
	value := time.Duration(number * float64(unit))
	if value <= 0 {
		return 0, fmt.Errorf("duration %q overflows", raw)
	}
	return value, nil
}

func loadRecentUsers(ctx context.Context, pool *pgxpool.Pool, since time.Time) ([]recentUser, error) {
	rows, err := pool.Query(ctx, `
		SELECT user_id, created_at FROM users
		WHERE created_at >= $1 AND NOT deactivated
		ORDER BY created_at, user_id`, since)
	if err != nil {
		return nil, fmt.Errorf("query recent users: %w", err)
	}
	defer rows.Close()

	var users []recentUser
	for rows.Next() {
		var user recentUser
		if err := rows.Scan(&user.userID, &user.createdAt); err != nil {
			return nil, err
		}
		users = append(users, user)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	for i := range users {
		user := &users[i]
		emailRows, err := pool.Query(ctx, `
			SELECT address FROM user_threepids
			WHERE user_id=$1 AND medium='email' ORDER BY address`, user.userID)
		if err != nil {
			return nil, fmt.Errorf("query user emails: %w", err)
		}
		for emailRows.Next() {
			var address string
			if err := emailRows.Scan(&address); err != nil {
				emailRows.Close()
				return nil, err
			}
			user.emails = append(user.emails, address)
		}
		emailRows.Close()
		if err := emailRows.Err(); err != nil {
			return nil, err
		}

		ipRows, err := pool.Query(ctx, `
			SELECT DISTINCT last_seen_ip FROM devices
			WHERE user_id=$1 AND last_seen_ip IS NOT NULL AND last_seen_ip <> ''
			ORDER BY last_seen_ip`, user.userID)
		if err != nil {
			return nil, fmt.Errorf("query user IPs: %w", err)
		}
		for ipRows.Next() {
			var ip string
			if err := ipRows.Scan(&ip); err != nil {
				ipRows.Close()
				return nil, err
			}
			user.ips = append(user.ips, ip)
		}
		ipRows.Close()
		if err := ipRows.Err(); err != nil {
			return nil, err
		}

		roomRows, err := pool.Query(ctx, `
			SELECT r.room_id, r.is_public,
			       coalesce((SELECT ra.room_alias FROM room_aliases ra
			                 WHERE ra.room_id=r.room_id ORDER BY ra.room_alias LIMIT 1), ''),
			       coalesce(nullif(name_event.content->>'name', ''), '')
			FROM room_state member_state
			JOIN rooms r ON r.room_id=member_state.room_id
			JOIN events member_event ON member_event.event_id=member_state.event_id
			LEFT JOIN room_state name_state
			  ON name_state.room_id=r.room_id AND name_state.type='m.room.name' AND name_state.state_key=''
			LEFT JOIN events name_event ON name_event.event_id=name_state.event_id
			WHERE member_state.type='m.room.member' AND member_state.state_key=$1
			  AND member_event.content->>'membership'='join'
			ORDER BY r.room_id`, user.userID)
		if err != nil {
			return nil, fmt.Errorf("query user rooms: %w", err)
		}
		for roomRows.Next() {
			var roomID, alias, name string
			var public bool
			if err := roomRows.Scan(&roomID, &public, &alias, &name); err != nil {
				roomRows.Close()
				return nil, err
			}
			label := alias
			if label == "" {
				label = name
			}
			if label == "" {
				label = roomID
			}
			if public {
				user.publicRooms = append(user.publicRooms, label)
			} else {
				user.privateRooms = append(user.privateRooms, label)
			}
		}
		roomRows.Close()
		if err := roomRows.Err(); err != nil {
			return nil, err
		}
	}
	return users, nil
}

func printRecentUser(out io.Writer, user recentUser) error {
	publicSuffix := ""
	if len(user.publicRooms) > 0 {
		shown := user.publicRooms
		ellipsis := ""
		if len(shown) > 3 {
			shown = shown[:3]
			ellipsis = ", ..."
		}
		publicSuffix = " (" + strings.Join(shown, ", ") + ellipsis + ")"
	}
	emailText := strings.Join(user.emails, ", ")
	if emailText == "" {
		emailText = "None"
	}
	_, err := fmt.Fprintf(out, `# Created: %s
# Email: %s
# IPs: %s
# Number joined public rooms: %d%s
# Number joined private rooms: %d
#

%s

`, user.createdAt.Local().Format("2006-01-02 15:04:05.999999"), emailText, strings.Join(user.ips, ", "),
		len(user.publicRooms), publicSuffix, len(user.privateRooms), user.userID)
	return err
}
