//go:build !sqlc

package queries

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/dure-one/dure-mycart/internal/models"
	"github.com/dure-one/dure-mycart/pkg/security"
)

const oauthProvidersKey = "oauth_providers"

// GetOAuthProviders returns all configured OAuth providers.
func (q *SettingQueries) GetOAuthProviders(ctx context.Context) ([]models.OAuthProvider, error) {
	var raw string
	err := q.DB.QueryRowContext(ctx, `SELECT value FROM setting WHERE key = ?`, oauthProvidersKey).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) || raw == "" || raw == "[]" {
		return []models.OAuthProvider{}, nil
	}
	if err != nil {
		return nil, err
	}
	var providers []models.OAuthProvider
	if err := json.Unmarshal([]byte(raw), &providers); err != nil {
		return nil, fmt.Errorf("decode %s: %w", oauthProvidersKey, err)
	}
	return providers, nil
}

func (q *SettingQueries) setOAuthProviders(ctx context.Context, providers []models.OAuthProvider) error {
	data, err := json.Marshal(providers)
	if err != nil {
		return err
	}
	_, err = q.DB.ExecContext(ctx, `
		INSERT INTO setting (id, key, value) VALUES (?, ?, ?)
		ON CONFLICT(key) DO UPDATE SET value = excluded.value
	`, security.RandomString(), oauthProvidersKey, string(data))
	return err
}

// AddOAuthProvider appends a new provider and assigns it a random ID.
func (q *SettingQueries) AddOAuthProvider(ctx context.Context, p models.OAuthProvider) (*models.OAuthProvider, error) {
	providers, err := q.GetOAuthProviders(ctx)
	if err != nil {
		return nil, err
	}
	p.ID = security.RandomString()
	providers = append(providers, p)
	if err := q.setOAuthProviders(ctx, providers); err != nil {
		return nil, err
	}
	return &p, nil
}

// UpdateOAuthProvider replaces the provider with the matching ID.
func (q *SettingQueries) UpdateOAuthProvider(ctx context.Context, p models.OAuthProvider) error {
	providers, err := q.GetOAuthProviders(ctx)
	if err != nil {
		return err
	}
	for i, existing := range providers {
		if existing.ID == p.ID {
			providers[i] = p
			return q.setOAuthProviders(ctx, providers)
		}
	}
	return fmt.Errorf("oauth provider %s not found", p.ID)
}

// DeleteOAuthProvider removes the provider with the given ID. Idempotent.
func (q *SettingQueries) DeleteOAuthProvider(ctx context.Context, id string) error {
	providers, err := q.GetOAuthProviders(ctx)
	if err != nil {
		return err
	}
	filtered := providers[:0]
	for _, p := range providers {
		if p.ID != id {
			filtered = append(filtered, p)
		}
	}
	return q.setOAuthProviders(ctx, filtered)
}
