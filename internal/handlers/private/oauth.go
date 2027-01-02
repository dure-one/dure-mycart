package handlers

import (
	"github.com/gofiber/fiber/v3"

	pubhandlers "github.com/dure-one/dure-mycart/internal/handlers/public"
	"github.com/dure-one/dure-mycart/internal/models"
	"github.com/dure-one/dure-mycart/internal/queries"
	"github.com/dure-one/dure-mycart/pkg/logging"
	"github.com/dure-one/dure-mycart/pkg/webutil"
)

// reloadOAuthProviders re-registers OAuth providers from DB after a config change.
// Failures are logged but do not block the API response.
func reloadOAuthProviders(c fiber.Ctx) {
	db := queries.DB()
	log := logging.New()
	main, err := queries.GetSettingByGroup[models.Main](c.Context(), db)
	if err != nil || main.Domain == "" {
		return
	}
	baseURL := "https://" + main.Domain
	if err := pubhandlers.RegisterOAuthProviders(c.Context(), baseURL); err != nil {
		log.ErrorStack(err)
	}
}

// ListOAuthProviders returns all configured OAuth providers (including secrets — admin only).
func ListOAuthProviders(c fiber.Ctx) error {
	db := queries.DB()
	log := logging.New()
	providers, err := db.GetOAuthProviders(c.Context())
	if err != nil {
		log.ErrorStack(err)
		return webutil.StatusInternalServerError(c)
	}
	return webutil.Response(c, fiber.StatusOK, "OAuth providers", providers)
}

// AddOAuthProvider adds a new OAuth provider configuration.
func AddOAuthProvider(c fiber.Ctx) error {
	db := queries.DB()
	log := logging.New()
	var p models.OAuthProvider
	if err := c.Bind().Body(&p); err != nil {
		return webutil.StatusBadRequest(c, err.Error())
	}
	if err := p.Validate(); err != nil {
		return webutil.StatusBadRequest(c, err.Error())
	}
	added, err := db.AddOAuthProvider(c.Context(), p)
	if err != nil {
		log.ErrorStack(err)
		return webutil.StatusInternalServerError(c)
	}
	reloadOAuthProviders(c)
	return webutil.Response(c, fiber.StatusOK, "OAuth provider added", added)
}

// UpdateOAuthProvider replaces an existing OAuth provider configuration.
func UpdateOAuthProvider(c fiber.Ctx) error {
	db := queries.DB()
	log := logging.New()
	id := c.Params("provider_id")
	var p models.OAuthProvider
	if err := c.Bind().Body(&p); err != nil {
		return webutil.StatusBadRequest(c, err.Error())
	}
	p.ID = id
	if err := p.Validate(); err != nil {
		return webutil.StatusBadRequest(c, err.Error())
	}
	if err := db.UpdateOAuthProvider(c.Context(), p); err != nil {
		log.ErrorStack(err)
		return webutil.StatusInternalServerError(c)
	}
	reloadOAuthProviders(c)
	return webutil.Response(c, fiber.StatusOK, "OAuth provider updated", nil)
}

// DeleteOAuthProvider removes an OAuth provider configuration.
func DeleteOAuthProvider(c fiber.Ctx) error {
	db := queries.DB()
	log := logging.New()
	id := c.Params("provider_id")
	if err := db.DeleteOAuthProvider(c.Context(), id); err != nil {
		log.ErrorStack(err)
		return webutil.StatusInternalServerError(c)
	}
	reloadOAuthProviders(c)
	return webutil.Response(c, fiber.StatusOK, "OAuth provider deleted", nil)
}
