//go:build !sqlc

package queries

import (
	"context"
	"fmt"
	"strings"

	"github.com/dure-one/dure-mycart/internal/models"
	pkgerrors "github.com/dure-one/dure-mycart/pkg/errors"
	"github.com/dure-one/dure-mycart/pkg/security"
)

// FindOrCreateOAuthCustomer returns the existing customer with the given email, or
// creates a new one. OAuth customers have no password; they can only sign in via OAuth.
func (q *CustomerQueries) FindOrCreateOAuthCustomer(ctx context.Context, email, name string) (*models.Customer, error) {
	email = NormalizeEmail(email)
	customer, err := q.CustomerByEmail(ctx, email)
	if err == nil {
		return customer, nil
	}
	if !pkgerrors.Is(err, pkgerrors.ErrCustomerNotFound) {
		return nil, err
	}

	c := &models.Customer{
		Core:   models.Core{ID: security.RandomString()},
		Email:  email,
		Name:   strings.TrimSpace(name),
		Active: true,
	}

	query := fmt.Sprintf(
		`INSERT INTO customer (id, email, password, name, active) VALUES (?, ?, '', ?, ?) RETURNING %s`,
		q.DB.Dialect().Epoch("created"))

	if err := q.DB.QueryRowContext(ctx, query, c.ID, c.Email, c.Name, c.Active).Scan(&c.Created); err != nil {
		// Race: another concurrent sign-in created the same email just now.
		if existing, lookupErr := q.CustomerByEmail(ctx, email); lookupErr == nil {
			return existing, nil
		}
		return nil, err
	}
	return c, nil
}
