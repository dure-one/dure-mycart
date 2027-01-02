package handlers

import (
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/session"
	"github.com/google/uuid"
	"golang.org/x/oauth2"

	"github.com/dure-one/dure-mycart/internal/middleware"
	"github.com/dure-one/dure-mycart/internal/queries"
	"github.com/dure-one/dure-mycart/pkg/jwtutil"
	"github.com/dure-one/dure-mycart/pkg/logging"
	"github.com/dure-one/dure-mycart/pkg/security"
	"github.com/dure-one/dure-mycart/pkg/webutil"
)

const (
	sessKeyState    = "oauth_state"
	sessKeyVerifier = "pkce_verifier"
)

// OAuthBegin redirects the browser to the provider's authorization page.
// State and PKCE verifier are stored in the server-side session.
func OAuthBegin(c fiber.Ctx) error {
	name := c.Params("provider")
	def := getProviderDef(name)
	if def == nil {
		return webutil.StatusNotFound(c)
	}

	sess := session.FromContext(c)
	state := security.RandomString()
	verifier := oauth2.GenerateVerifier()

	sess.Set(sessKeyState, state)
	sess.Set(sessKeyVerifier, verifier)

	opts := []oauth2.AuthCodeOption{
		oauth2.AccessTypeOffline,
		oauth2.S256ChallengeOption(verifier),
	}
	return c.Redirect().To(def.Config.AuthCodeURL(state, opts...))
}

// OAuthCallback verifies state, exchanges the authorization code, fetches the
// user's email and name, finds or creates the customer, and sets JWT cookies.
func OAuthCallback(c fiber.Ctx) error {
	name := c.Params("provider")
	def := getProviderDef(name)
	if def == nil {
		return webutil.StatusNotFound(c)
	}

	sess := session.FromContext(c)
	storedState, _ := sess.Get(sessKeyState).(string)
	verifier, _ := sess.Get(sessKeyVerifier).(string)

	if c.Query("state") != storedState || storedState == "" {
		return c.SendStatus(fiber.StatusForbidden)
	}
	sess.Delete(sessKeyState)
	sess.Delete(sessKeyVerifier)

	tok, err := def.Config.Exchange(c.Context(), c.Query("code"), oauth2.VerifierOption(verifier))
	if err != nil {
		logging.New().ErrorStack(err)
		return webutil.Response(c, fiber.StatusBadGateway, "oauth token exchange failed", nil)
	}

	httpClient := def.Config.Client(c.Context(), tok)
	email, userName, err := def.FetchUser(c.Context(), httpClient)
	if err != nil {
		logging.New().ErrorStack(err)
		return webutil.Response(c, fiber.StatusBadGateway, "failed to fetch user info", nil)
	}
	if email == "" {
		return webutil.StatusBadRequest(c, "provider did not return an email")
	}

	db := queries.DB()
	log := logging.New()

	customer, err := db.FindOrCreateOAuthCustomer(c.Context(), email, userName)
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
