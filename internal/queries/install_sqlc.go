//go:build sqlc

package queries

import (
	"context"
	"database/sql"
	"errors"
	"strconv"

	"github.com/dure-one/dure-mycart/internal/database"
	"github.com/dure-one/dure-mycart/internal/models"
	pggen "github.com/dure-one/dure-mycart/internal/queries/sqlcgen/postgres"
	sqlitegen "github.com/dure-one/dure-mycart/internal/queries/sqlcgen/sqlite"
	"github.com/dure-one/dure-mycart/pkg/security"
)

// ErrAlreadyInstalled is returned by Install if the cart has already been initialized.
var ErrAlreadyInstalled = errors.New("cart already installed")

// InstallQueries is a struct that holds a dialect-aware database handle.
// This allows the struct to perform database operations directly.
type InstallQueries struct {
	DB *database.Conn
}

// IsInstalled reports whether the cart has completed first-time setup.
func (q *InstallQueries) IsInstalled(ctx context.Context) (bool, error) {
	raw, err := pick(q.DB, q.DB,
		func(g *pggen.Queries) (sql.NullString, error) { return g.GetInstalled(ctx) },
		func(g *sqlitegen.Queries) (sql.NullString, error) { return g.GetInstalled(ctx) })
	if err != nil {
		return false, err
	}
	installed, _ := strconv.ParseBool(raw.String)
	return installed, nil
}

// Install performs the installation process for the cart system.
func (q *InstallQueries) Install(ctx context.Context, i *models.Install) error {
	installed, err := q.IsInstalled(ctx)
	if err != nil {
		return err
	}
	if installed {
		return ErrAlreadyInstalled
	}

	tx, err := q.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	passwordHash, err := security.HashPassword(i.Password)
	if err != nil {
		return err
	}
	jwtSecret, err := security.NewSigningKey()
	if err != nil {
		return err
	}

	// Use UPSERT for all core settings so installation works even when the
	// setting rows were not pre-seeded by migrations.
	allSettings := map[string]string{
		"installed":   "true",
		"domain":      i.Domain,
		"email":       i.Email,
		"password":    passwordHash,
		"jwt_secret":  jwtSecret,
		"waf_enabled": "true",
		"waf_mode":    "detection",
	}
	for key, value := range allSettings {
		id := security.RandomString()
		val := sql.NullString{String: value, Valid: true}
		if err := run(q.DB, tx,
			func(g *pggen.Queries) error {
				return g.UpsertSetting(ctx, pggen.UpsertSettingParams{ID: id, Key: key, Value: val})
			},
			func(g *sqlitegen.Queries) error {
				return g.UpsertSetting(ctx, sqlitegen.UpsertSettingParams{ID: id, Key: key, Value: val})
			}); err != nil {
			return err
		}
	}

	if i.Sellerinfo != nil {
		for key, value := range sellerinfoSeedMap(i.Sellerinfo) {
			id := security.RandomString()
			val := sql.NullString{String: value, Valid: true}
			if err := run(q.DB, tx,
				func(g *pggen.Queries) error {
					return g.UpsertSetting(ctx, pggen.UpsertSettingParams{ID: id, Key: key, Value: val})
				},
				func(g *sqlitegen.Queries) error {
					return g.UpsertSetting(ctx, sqlitegen.UpsertSettingParams{ID: id, Key: key, Value: val})
				}); err != nil {
				return err
			}
		}
	}

	return tx.Commit()
}
