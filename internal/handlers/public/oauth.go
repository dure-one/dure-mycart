package handlers

import (
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	goth_fiber "github.com/shareed2k/goth_fiber/v2"

	"github.com/dure-one/dure-mycart/internal/middleware"
	"github.com/dure-one/dure-mycart/internal/queries"
	"github.com/dure-one/dure-mycart/pkg/jwtutil"
	"github.com/dure-one/dure-mycart/pkg/logging"
	"github.com/dure-one/dure-mycart/pkg/webutil"
)

// OAuthBegin redirects the browser to the provider's authorization page.
func OAuthBegin(c fiber.Ctx) error {
	return goth_fiber.BeginAuthHandler(c)
}

// OAuthCallback completes the provider authorization, finds or creates the
// customer, sets the session cookie, and redirects back to the signin page.
// The signin page detects the ?oauth_done=1 flag and calls /api/customer/refresh
// to exchange the HttpOnly refresh cookie for an in-memory access token.
func OAuthCallback(c fiber.Ctx) error {
	db := queries.DB()
	log := logging.New()

	user, err := goth_fiber.CompleteUserAuth(c)
	if err != nil {
		log.ErrorStack(err)
		return webutil.StatusBadRequest(c, "oauth callback failed")
	}
	if user.Email == "" {
		return webutil.StatusBadRequest(c, "provider did not return an email")
	}

	customer, err := db.FindOrCreateOAuthCustomer(c.Context(), user.Email, user.Name)
	if err != nil {
		log.ErrorStack(err)
		return webutil.StatusInternalServerError(c)
	}

	if !customer.Active {
		return webutil.StatusBadRequest(c, wrongCustomerCredentials)
	}

	secret, err := db.AccountSecret(c.Context())
	if err != nil {
		log.ErrorStack(err)
		return webutil.StatusInternalServerError(c)
	}

	sessionID := uuid.NewString()
	accessToken, refreshToken, accessExp, refreshExp, err := jwtutil.GenerateTokenPair(secret, sessionID, 15, 10080)
	if err != nil {
		log.ErrorStack(err)
		return webutil.StatusInternalServerError(c)
	}

	if err := db.AddSession(c.Context(),
		sessionID, queries.SessionValue(queries.SessionRoleCustomer, customer.ID), accessExp); err != nil {
		log.ErrorStack(err)
		return webutil.StatusInternalServerError(c)
	}

	refreshID := sessionID + ":r:" + time.Now().Format("20060102150405")
	if err := db.AddRefreshToken(c.Context(), refreshID, sessionID, "customer", refreshExp); err != nil {
		log.ErrorStack(err)
		return webutil.StatusInternalServerError(c)
	}

	c.Cookie(&fiber.Cookie{
		Name:     middleware.CookieCustomerToken,
		Value:    refreshToken,
		Expires:  time.Unix(refreshExp, 0),
		HTTPOnly: true,
		Secure:   c.Protocol() == "https",
		SameSite: "Lax",
		Path:     "/api/customer/refresh",
	})

	// Short-lived non-HttpOnly cookie so the SPA can pick up the access token
	// on the redirect target page and move it into JS memory.
	c.Cookie(&fiber.Cookie{
		Name:     "oauth_access_token",
		Value:    accessToken,
		Expires:  time.Unix(accessExp, 0),
		HTTPOnly: false,
		Secure:   c.Protocol() == "https",
		SameSite: "Lax",
		Path:     "/",
	})

	return c.Redirect().To("/signin?oauth_done=1")
}

// OAuthEnabledProviders returns the names of enabled OAuth providers so the
// site can render sign-in buttons without exposing keys or secrets.
func OAuthEnabledProviders(c fiber.Ctx) error {
	db := queries.DB()
	log := logging.New()
	all, err := db.GetOAuthProviders(c.Context())
	if err != nil {
		log.ErrorStack(err)
		return webutil.StatusInternalServerError(c)
	}
	names := []string{}
	for _, p := range all {
		if p.Enabled {
			names = append(names, p.Name)
		}
	}
	return webutil.Response(c, fiber.StatusOK, "OAuth providers", names)
}
