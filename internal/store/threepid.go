// Derived from Synapse 3PID account/storage behaviour at commit
// 40f63e0fb1813161c04a0e2c930ec611466e81f7.
// Copyright 2017 Vector Creations Ltd. Copyright 2015, 2016 OpenMarket Ltd.
// Copyright (C) 2023 New Vector, Ltd.
// Modified and ported to Go by SYNGO contributors on 2026-12-06.
// SPDX-License-Identifier: AGPL-3.0-or-later

package store

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/aisa-it/syngo/internal/core"
)

// 3PID пользователей (user_threepids) и сессии подтверждения адреса
// (threepid_validation_sessions/tokens), как в Synapse.

// ThreepidValidationSession - сессия подтверждения адреса.
type ThreepidValidationSession struct {
	SessionID, Medium, Address, ClientSecret string
	LastSendAttempt                          int64
	// ValidatedAt - мс подтверждения (0 - не подтвержден).
	ValidatedAt int64
}

// ErrThreepidValidation - ссылка подтверждения не подходит (текст - для страницы).
var ErrThreepidValidation = errors.New("store: threepid validation failed")

// UnvalidatedThreepidSession - неподтвержденная сессия адреса с тем же
// client_secret (повтор requestToken продолжает ее); ok == false - нет.
func (db *DB) UnvalidatedThreepidSession(ctx context.Context, medium, clientSecret, address string) (ThreepidValidationSession, bool, error) {
	var sess ThreepidValidationSession

	err := db.pool.QueryRow(ctx, `SELECT session_id, medium, address, client_secret, last_send_attempt
		FROM threepid_validation_sessions
		WHERE medium = $1 AND client_secret = $2 AND address = $3 AND validated_at IS NULL
		ORDER BY created_ts DESC LIMIT 1`, medium, clientSecret, address).
		Scan(&sess.SessionID, &sess.Medium, &sess.Address, &sess.ClientSecret, &sess.LastSendAttempt)
	if errors.Is(err, pgx.ErrNoRows) {
		return ThreepidValidationSession{}, false, nil
	}

	if err != nil {
		return ThreepidValidationSession{}, false, fmt.Errorf("store: threepid session: %w", err)
	}

	return sess, true, nil
}

// StartThreepidValidation создает или продолжает сессию и добавляет токен
// (start_or_continue_validation_session Synapse).
func (db *DB) StartThreepidValidation(ctx context.Context, sess ThreepidValidationSession, token, nextLink string,
	expires time.Time,
) error {
	err := pgx.BeginFunc(ctx, db.pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `INSERT INTO threepid_validation_sessions
			(session_id, medium, address, client_secret, last_send_attempt, created_ts)
			VALUES ($1, $2, $3, $4, $5, $6)
			ON CONFLICT (session_id) DO UPDATE SET last_send_attempt = EXCLUDED.last_send_attempt`,
			sess.SessionID, sess.Medium, sess.Address, sess.ClientSecret, sess.LastSendAttempt, time.Now().UnixMilli()); err != nil {
			return err
		}

		_, err := tx.Exec(ctx, `INSERT INTO threepid_validation_tokens (token, session_id, next_link, expires_ts)
			VALUES ($1, $2, nullif($3, ''), $4)`, token, sess.SessionID, nextLink, expires.UnixMilli())

		return err
	})
	if err != nil {
		return fmt.Errorf("store: start threepid validation: %w", err)
	}

	return nil
}

// ValidateThreepidSession отмечает сессию подтвержденной по токену из ссылки и
// возвращает next_link (validate_threepid_session Synapse).
func (db *DB) ValidateThreepidSession(ctx context.Context, sessionID, clientSecret, token string, now time.Time) (string, error) {
	var (
		secret    string
		validated *int64
		nextLink  *string
		expires   int64
	)

	err := db.pool.QueryRow(ctx, `SELECT client_secret, validated_at FROM threepid_validation_sessions
		WHERE session_id = $1`, sessionID).Scan(&secret, &validated)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", fmt.Errorf("%w: Unknown session_id", ErrThreepidValidation)
	}

	if err != nil {
		return "", fmt.Errorf("store: validate threepid: %w", err)
	}

	err = db.pool.QueryRow(ctx, `SELECT next_link, expires_ts FROM threepid_validation_tokens
		WHERE session_id = $1 AND token = $2`, sessionID, token).Scan(&nextLink, &expires)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", fmt.Errorf("%w: Validation token not found or has expired", ErrThreepidValidation)
	}

	if err != nil {
		return "", fmt.Errorf("store: validate threepid: %w", err)
	}

	if secret != clientSecret {
		return "", fmt.Errorf("%w: This client_secret does not match the provided session_id", ErrThreepidValidation)
	}

	if validated == nil {
		if expires <= now.UnixMilli() {
			return "", fmt.Errorf("%w: This token has expired. Please request a new one", ErrThreepidValidation)
		}

		if _, err := db.pool.Exec(ctx, `UPDATE threepid_validation_sessions SET validated_at = $2 WHERE session_id = $1`,
			sessionID, now.UnixMilli()); err != nil {
			return "", fmt.Errorf("store: validate threepid: %w", err)
		}
	}

	if nextLink == nil {
		return "", nil
	}

	return *nextLink, nil
}

// ValidatedThreepidSession - подтвержденная сессия по client_secret и sid.
func (db *DB) ValidatedThreepidSession(ctx context.Context, clientSecret, sessionID string) (ThreepidValidationSession, bool, error) {
	var sess ThreepidValidationSession

	err := db.pool.QueryRow(ctx, `SELECT session_id, medium, address, client_secret, validated_at
		FROM threepid_validation_sessions
		WHERE session_id = $1 AND client_secret = $2 AND validated_at IS NOT NULL`, sessionID, clientSecret).
		Scan(&sess.SessionID, &sess.Medium, &sess.Address, &sess.ClientSecret, &sess.ValidatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return ThreepidValidationSession{}, false, nil
	}

	if err != nil {
		return ThreepidValidationSession{}, false, fmt.Errorf("store: validated threepid session: %w", err)
	}

	return sess, true, nil
}

// UserIDByThreepid - владелец адреса ("" - никто).
func (db *DB) UserIDByThreepid(ctx context.Context, medium, address string) (string, error) {
	var userID string

	err := db.pool.QueryRow(ctx, `SELECT user_id FROM user_threepids WHERE medium = $1 AND address = $2`, medium, address).Scan(&userID)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil
	}

	if err != nil {
		return "", fmt.Errorf("store: threepid owner: %w", err)
	}

	return userID, nil
}

// AddThreepid привязывает подтвержденный адрес к пользователю; чужой адрес -
// core.ErrConflict.
func (db *DB) AddThreepid(ctx context.Context, userID string, tp core.Threepid) error {
	tag, err := db.pool.Exec(ctx, `INSERT INTO user_threepids (user_id, medium, address, validated_at, added_at)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (medium, address) DO UPDATE SET validated_at = EXCLUDED.validated_at
		WHERE user_threepids.user_id = EXCLUDED.user_id`, userID, tp.Medium, tp.Address, tp.ValidatedAt, tp.AddedAt)
	if err != nil {
		return fmt.Errorf("store: add threepid: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return fmt.Errorf("store: threepid %s of another user: %w", tp.Address, core.ErrConflict)
	}

	return nil
}

// DeleteThreepid отвязывает адрес и удаляет email-пушер на него (как Synapse:
// app_id m.email, pushkey - адрес).
func (db *DB) DeleteThreepid(ctx context.Context, userID, medium, address string) (bool, error) {
	var deleted bool

	err := pgx.BeginFunc(ctx, db.pool, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `DELETE FROM user_threepids WHERE user_id = $1 AND medium = $2 AND address = $3`,
			userID, medium, address)
		if err != nil {
			return err
		}

		deleted = tag.RowsAffected() > 0

		if medium == "email" {
			_, err = tx.Exec(ctx, `DELETE FROM pushers WHERE user_id = $1 AND app_id = 'm.email' AND pushkey = $2`, userID, address)
		}

		return err
	})
	if err != nil {
		return false, fmt.Errorf("store: delete threepid: %w", err)
	}

	return deleted, nil
}
