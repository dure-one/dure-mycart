// Callers: handlers/private/auth.go:87,142,186,229,247 and
// handlers/public/customer.go:155,244,295,345,363 (AddRefreshToken,
// GetRefreshToken, DeleteRefreshToken, DeleteRefreshTokensByUser).
// No existing file: refresh_token.go switches to //go:build !sqlc by this PR.
// Schema: refresh_tokens(id TEXT PK, user_id TEXT, role TEXT,
// expires_at INTEGER, created_at INTEGER) — 20261128000000_refresh_tokens.sql.
// User verbatim: "plan fix error" jobs 141346105569 / 141346105596.

//go:build sqlc

package queries

import (
	"context"
	"fmt"
	"time"

	pggen "github.com/dure-one/dure-mycart/internal/queries/sqlcgen/postgres"
	sqlitegen "github.com/dure-one/dure-mycart/internal/queries/sqlcgen/sqlite"
)

func (q *SettingQueries) AddRefreshToken(ctx context.Context, id, userID, role string, expiresAt int64) error {
	now := time.Now().Unix()
	return run(q.DB, q.DB,
		func(g *pggen.Queries) error {
			return g.AddRefreshToken(ctx, pggen.AddRefreshTokenParams{ID: id, UserID: userID, Role: role, ExpiresAt: expiresAt, CreatedAt: now})
		},
		func(g *sqlitegen.Queries) error {
			return g.AddRefreshToken(ctx, sqlitegen.AddRefreshTokenParams{ID: id, UserID: userID, Role: role, ExpiresAt: expiresAt, CreatedAt: now})
		})
}

func (q *SettingQueries) GetRefreshToken(ctx context.Context, id string) (userID, role string, err error) {
	now := time.Now().Unix()
	row, err := pick(q.DB, q.DB,
		func(g *pggen.Queries) (pggen.GetRefreshTokenRow, error) {
			return g.GetRefreshToken(ctx, pggen.GetRefreshTokenParams{ID: id, Now: now})
		},
		func(g *sqlitegen.Queries) (pggen.GetRefreshTokenRow, error) {
			r, e := g.GetRefreshToken(ctx, sqlitegen.GetRefreshTokenParams{ID: id, Now: now})
			return pggen.GetRefreshTokenRow{UserID: r.UserID, Role: r.Role}, e
		})
	if err != nil {
		return "", "", fmt.Errorf("refresh token not found or expired: %w", err)
	}
	return row.UserID, row.Role, nil
}

func (q *SettingQueries) DeleteRefreshToken(ctx context.Context, id string) error {
	return run(q.DB, q.DB,
		func(g *pggen.Queries) error { return g.DeleteRefreshToken(ctx, id) },
		func(g *sqlitegen.Queries) error { return g.DeleteRefreshToken(ctx, id) })
}

func (q *SettingQueries) DeleteRefreshTokensByUser(ctx context.Context, userID, role string) error {
	return run(q.DB, q.DB,
		func(g *pggen.Queries) error {
			return g.DeleteRefreshTokensByUser(ctx, pggen.DeleteRefreshTokensByUserParams{UserID: userID, Role: role})
		},
		func(g *sqlitegen.Queries) error {
			return g.DeleteRefreshTokensByUser(ctx, sqlitegen.DeleteRefreshTokensByUserParams{UserID: userID, Role: role})
		})
}
