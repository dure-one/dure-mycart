package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"sync"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/github"
	"golang.org/x/oauth2/google"

	"github.com/dure-one/dure-mycart/internal/models"
	"github.com/dure-one/dure-mycart/internal/queries"
)

type providerDef struct {
	Config    *oauth2.Config
	FetchUser func(ctx context.Context, client *http.Client) (email, name string, err error)
}

var oauthConfigs sync.Map // map[string]*providerDef

func callbackURL(base, providerName string) string {
	return base + "/api/customer/oauth/" + providerName + "/callback"
}

// RegisterOAuthProviders loads enabled providers from DB and stores their configs.
// Safe to call multiple times; replaces registered set on each call.
func RegisterOAuthProviders(ctx context.Context, baseURL string) error {
	db := queries.DB()
	stored, err := db.GetOAuthProviders(ctx)
	if err != nil {
		return err
	}
	oauthConfigs.Range(func(k, _ any) bool { oauthConfigs.Delete(k); return true })
	for _, p := range stored {
		if !p.Enabled {
			continue
		}
		def := buildProviderDef(p, callbackURL(baseURL, p.Name))
		if def != nil {
			oauthConfigs.Store(p.Name, def)
		} else {
			slog.Warn("oauth: unknown or misconfigured provider, skipping", "name", p.Name)
		}
	}
	return nil
}

func getProviderDef(name string) *providerDef {
	v, ok := oauthConfigs.Load(name)
	if !ok {
		return nil
	}
	return v.(*providerDef)
}

func buildProviderDef(p models.OAuthProvider, cb string) *providerDef {
	scopes := p.Scopes
	switch p.Name {
	case "google":
		if len(scopes) == 0 {
			scopes = []string{"openid", "email", "profile"}
		}
		return &providerDef{
			Config:    &oauth2.Config{ClientID: p.Key, ClientSecret: p.Secret, RedirectURL: cb, Scopes: scopes, Endpoint: google.Endpoint},
			FetchUser: fetchGoogleUser,
		}
	case "github":
		if len(scopes) == 0 {
			scopes = []string{"read:user", "user:email"}
		}
		return &providerDef{
			Config:    &oauth2.Config{ClientID: p.Key, ClientSecret: p.Secret, RedirectURL: cb, Scopes: scopes, Endpoint: github.Endpoint},
			FetchUser: fetchGitHubUser,
		}
	case "kakao":
		if len(scopes) == 0 {
			scopes = []string{"profile_nickname", "account_email"}
		}
		return &providerDef{
			Config: &oauth2.Config{
				ClientID: p.Key, ClientSecret: p.Secret, RedirectURL: cb, Scopes: scopes,
				Endpoint: oauth2.Endpoint{
					AuthURL:  "https://kauth.kakao.com/oauth/authorize",
					TokenURL: "https://kauth.kakao.com/oauth/token",
				},
			},
			FetchUser: fetchKakaoUser,
		}
	case "discord":
		if len(scopes) == 0 {
			scopes = []string{"identify", "email"}
		}
		return &providerDef{
			Config:    &oauth2.Config{ClientID: p.Key, ClientSecret: p.Secret, RedirectURL: cb, Scopes: scopes, Endpoint: oauth2.Endpoint{AuthURL: "https://discord.com/oauth2/authorize", TokenURL: "https://discord.com/api/oauth2/token"}},
			FetchUser: makeSimpleFetcher("https://discord.com/api/users/@me", "email", "username"),
		}
	case "facebook":
		if len(scopes) == 0 {
			scopes = []string{"email", "public_profile"}
		}
		return &providerDef{
			Config:    &oauth2.Config{ClientID: p.Key, ClientSecret: p.Secret, RedirectURL: cb, Scopes: scopes, Endpoint: oauth2.Endpoint{AuthURL: "https://www.facebook.com/dialog/oauth", TokenURL: "https://graph.facebook.com/oauth/access_token"}},
			FetchUser: makeSimpleFetcher("https://graph.facebook.com/me?fields=email,name", "email", "name"),
		}
	case "gitlab":
		if len(scopes) == 0 {
			scopes = []string{"read_user", "email"}
		}
		return &providerDef{
			Config:    &oauth2.Config{ClientID: p.Key, ClientSecret: p.Secret, RedirectURL: cb, Scopes: scopes, Endpoint: oauth2.Endpoint{AuthURL: "https://gitlab.com/oauth/authorize", TokenURL: "https://gitlab.com/oauth/token"}},
			FetchUser: makeOIDCFetcher("https://gitlab.com/oauth/userinfo"),
		}
	case "auth0":
		domain := p.Extra["domain"]
		if domain == "" {
			return nil
		}
		return &providerDef{
			Config:    &oauth2.Config{ClientID: p.Key, ClientSecret: p.Secret, RedirectURL: cb, Scopes: scopes, Endpoint: oauth2.Endpoint{AuthURL: "https://" + domain + "/authorize", TokenURL: "https://" + domain + "/oauth/token"}},
			FetchUser: makeOIDCFetcher("https://" + domain + "/userinfo"),
		}
	case "azuread", "microsoftonline", "onedrive":
		tenant := p.Extra["tenant"]
		if tenant == "" {
			tenant = "common"
		}
		return &providerDef{
			Config:    &oauth2.Config{ClientID: p.Key, ClientSecret: p.Secret, RedirectURL: cb, Scopes: scopes, Endpoint: oauth2.Endpoint{AuthURL: "https://login.microsoftonline.com/" + tenant + "/oauth2/v2.0/authorize", TokenURL: "https://login.microsoftonline.com/" + tenant + "/oauth2/v2.0/token"}},
			FetchUser: makeOIDCFetcher("https://graph.microsoft.com/oidc/userinfo"),
		}
	case "line":
		if len(scopes) == 0 {
			scopes = []string{"profile", "openid", "email"}
		}
		return &providerDef{
			Config:    &oauth2.Config{ClientID: p.Key, ClientSecret: p.Secret, RedirectURL: cb, Scopes: scopes, Endpoint: oauth2.Endpoint{AuthURL: "https://access.line.me/oauth2/v2.1/authorize", TokenURL: "https://api.line.me/oauth2/v2.1/token"}},
			FetchUser: makeSimpleFetcher("https://api.line.me/v2/profile", "email", "displayName"),
		}
	case "salesforce":
		if len(scopes) == 0 {
			scopes = []string{"id", "openid", "email", "profile"}
		}
		return &providerDef{
			Config:    &oauth2.Config{ClientID: p.Key, ClientSecret: p.Secret, RedirectURL: cb, Scopes: scopes, Endpoint: oauth2.Endpoint{AuthURL: "https://login.salesforce.com/services/oauth2/authorize", TokenURL: "https://login.salesforce.com/services/oauth2/token"}},
			FetchUser: makeOIDCFetcher("https://login.salesforce.com/services/oauth2/userinfo"),
		}
	case "spotify":
		if len(scopes) == 0 {
			scopes = []string{"user-read-email"}
		}
		return &providerDef{
			Config:    &oauth2.Config{ClientID: p.Key, ClientSecret: p.Secret, RedirectURL: cb, Scopes: scopes, Endpoint: oauth2.Endpoint{AuthURL: "https://accounts.spotify.com/authorize", TokenURL: "https://accounts.spotify.com/api/token"}},
			FetchUser: makeSimpleFetcher("https://api.spotify.com/v1/me", "email", "display_name"),
		}
	case "twitter":
		if len(scopes) == 0 {
			scopes = []string{"tweet.read", "users.read"}
		}
		return &providerDef{
			Config:    &oauth2.Config{ClientID: p.Key, ClientSecret: p.Secret, RedirectURL: cb, Scopes: scopes, Endpoint: oauth2.Endpoint{AuthURL: "https://twitter.com/i/oauth2/authorize", TokenURL: "https://api.twitter.com/2/oauth2/token"}},
			FetchUser: fetchTwitterUser,
		}
	case "amazon":
		if len(scopes) == 0 {
			scopes = []string{"profile", "profile:user_id"}
		}
		return &providerDef{
			Config:    &oauth2.Config{ClientID: p.Key, ClientSecret: p.Secret, RedirectURL: cb, Scopes: scopes, Endpoint: oauth2.Endpoint{AuthURL: "https://www.amazon.com/ap/oa", TokenURL: "https://api.amazon.com/auth/o2/token"}},
			FetchUser: makeSimpleFetcher("https://api.amazon.com/user/profile", "email", "name"),
		}
	case "apple":
		if len(scopes) == 0 {
			scopes = []string{"name", "email"}
		}
		return &providerDef{
			Config:    &oauth2.Config{ClientID: p.Key, ClientSecret: p.Secret, RedirectURL: cb, Scopes: scopes, Endpoint: oauth2.Endpoint{AuthURL: "https://appleid.apple.com/auth/authorize", TokenURL: "https://appleid.apple.com/auth/token"}},
			FetchUser: fetchAppleUser,
		}
	case "battlenet":
		return &providerDef{
			Config:    &oauth2.Config{ClientID: p.Key, ClientSecret: p.Secret, RedirectURL: cb, Scopes: scopes, Endpoint: oauth2.Endpoint{AuthURL: "https://oauth.battle.net/authorize", TokenURL: "https://oauth.battle.net/token"}},
			FetchUser: makeSimpleFetcher("https://oauth.battle.net/userinfo", "email", "battletag"),
		}
	case "bitbucket":
		if len(scopes) == 0 {
			scopes = []string{"account", "email"}
		}
		return &providerDef{
			Config:    &oauth2.Config{ClientID: p.Key, ClientSecret: p.Secret, RedirectURL: cb, Scopes: scopes, Endpoint: oauth2.Endpoint{AuthURL: "https://bitbucket.org/site/oauth2/authorize", TokenURL: "https://bitbucket.org/site/oauth2/access_token"}},
			FetchUser: fetchBitbucketUser,
		}
	case "box":
		if len(scopes) == 0 {
			scopes = []string{"root_readwrite"}
		}
		return &providerDef{
			Config:    &oauth2.Config{ClientID: p.Key, ClientSecret: p.Secret, RedirectURL: cb, Scopes: scopes, Endpoint: oauth2.Endpoint{AuthURL: "https://account.box.com/api/oauth2/authorize", TokenURL: "https://api.box.com/oauth2/token"}},
			FetchUser: makeSimpleFetcher("https://api.box.com/2.0/users/me", "login", "name"),
		}
	case "cloudfoundry":
		apiv := p.Extra["apiv"]
		if apiv == "" {
			return nil
		}
		return &providerDef{
			Config:    &oauth2.Config{ClientID: p.Key, ClientSecret: p.Secret, RedirectURL: cb, Scopes: scopes, Endpoint: oauth2.Endpoint{AuthURL: apiv + "/oauth/authorize", TokenURL: apiv + "/oauth/token"}},
			FetchUser: makeOIDCFetcher(apiv + "/userinfo"),
		}
	case "dropbox":
		if len(scopes) == 0 {
			scopes = []string{"account_info.read"}
		}
		return &providerDef{
			Config:    &oauth2.Config{ClientID: p.Key, ClientSecret: p.Secret, RedirectURL: cb, Scopes: scopes, Endpoint: oauth2.Endpoint{AuthURL: "https://www.dropbox.com/oauth2/authorize", TokenURL: "https://api.dropboxapi.com/oauth2/token"}},
			FetchUser: fetchDropboxUser,
		}
	case "eveonline":
		if len(scopes) == 0 {
			scopes = []string{"publicData"}
		}
		return &providerDef{
			Config:    &oauth2.Config{ClientID: p.Key, ClientSecret: p.Secret, RedirectURL: cb, Scopes: scopes, Endpoint: oauth2.Endpoint{AuthURL: "https://login.eveonline.com/v2/oauth/authorize", TokenURL: "https://login.eveonline.com/v2/oauth/token"}},
			FetchUser: fetchEveUser,
		}
	case "fitbit":
		if len(scopes) == 0 {
			scopes = []string{"profile"}
		}
		return &providerDef{
			Config:    &oauth2.Config{ClientID: p.Key, ClientSecret: p.Secret, RedirectURL: cb, Scopes: scopes, Endpoint: oauth2.Endpoint{AuthURL: "https://www.fitbit.com/oauth2/authorize", TokenURL: "https://api.fitbit.com/oauth2/token"}},
			FetchUser: fetchFitbitUser,
		}
	case "gitea":
		customURL := p.Extra["custom_url"]
		if customURL == "" {
			return nil
		}
		return &providerDef{
			Config:    &oauth2.Config{ClientID: p.Key, ClientSecret: p.Secret, RedirectURL: cb, Scopes: scopes, Endpoint: oauth2.Endpoint{AuthURL: customURL + "/login/oauth/authorize", TokenURL: customURL + "/login/oauth/access_token"}},
			FetchUser: makeSimpleFetcher(customURL+"/api/v1/user", "email", "full_name"),
		}
	case "heroku":
		if len(scopes) == 0 {
			scopes = []string{"identity"}
		}
		return &providerDef{
			Config:    &oauth2.Config{ClientID: p.Key, ClientSecret: p.Secret, RedirectURL: cb, Scopes: scopes, Endpoint: oauth2.Endpoint{AuthURL: "https://id.heroku.com/oauth/authorize", TokenURL: "https://id.heroku.com/oauth/token"}},
			FetchUser: fetchHerokuUser,
		}
	case "nextcloud":
		customURL := p.Extra["custom_url"]
		if customURL == "" {
			return nil
		}
		return &providerDef{
			Config:    &oauth2.Config{ClientID: p.Key, ClientSecret: p.Secret, RedirectURL: cb, Scopes: scopes, Endpoint: oauth2.Endpoint{AuthURL: customURL + "/apps/oauth2/authorize", TokenURL: customURL + "/apps/oauth2/api/v1/token"}},
			FetchUser: makeOIDCFetcher(customURL + "/index.php/apps/user_oidc/api/v1/userinfo"),
		}
	case "openidConnect":
		userInfoURL := p.Extra["userinfo_url"]
		authURL := p.Extra["auth_url"]
		tokenURL := p.Extra["token_url"]
		if authURL == "" || tokenURL == "" || userInfoURL == "" {
			return nil
		}
		return &providerDef{
			Config:    &oauth2.Config{ClientID: p.Key, ClientSecret: p.Secret, RedirectURL: cb, Scopes: scopes, Endpoint: oauth2.Endpoint{AuthURL: authURL, TokenURL: tokenURL}},
			FetchUser: makeOIDCFetcher(userInfoURL),
		}
	case "vk":
		if len(scopes) == 0 {
			scopes = []string{"email"}
		}
		return &providerDef{
			Config:    &oauth2.Config{ClientID: p.Key, ClientSecret: p.Secret, RedirectURL: cb, Scopes: scopes, Endpoint: oauth2.Endpoint{AuthURL: "https://id.vk.com/authorize", TokenURL: "https://id.vk.com/oauth2/auth"}},
			FetchUser: fetchVKUser,
		}
	case "xero":
		if len(scopes) == 0 {
			scopes = []string{"openid", "profile", "email"}
		}
		return &providerDef{
			Config:    &oauth2.Config{ClientID: p.Key, ClientSecret: p.Secret, RedirectURL: cb, Scopes: scopes, Endpoint: oauth2.Endpoint{AuthURL: "https://login.xero.com/identity/connect/authorize", TokenURL: "https://identity.xero.com/connect/token"}},
			FetchUser: makeOIDCFetcher("https://identity.xero.com/connect/userinfo"),
		}
	default:
		return nil
	}
}

// ── Primitives ────────────────────────────────────────────────────────────────

func getJSON(ctx context.Context, client *http.Client, url string, v any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("userinfo %s: HTTP %d", url, resp.StatusCode)
	}
	return json.NewDecoder(resp.Body).Decode(v)
}

func postNoBody(ctx context.Context, client *http.Client, url string, v any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, nil)
	if err != nil {
		return err
	}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("userinfo %s: HTTP %d", url, resp.StatusCode)
	}
	return json.NewDecoder(resp.Body).Decode(v)
}

// ── Factory helpers ───────────────────────────────────────────────────────────

// makeSimpleFetcher GETs userInfoURL and extracts emailField + nameField from a flat JSON object.
func makeSimpleFetcher(userInfoURL, emailField, nameField string) func(context.Context, *http.Client) (string, string, error) {
	return func(ctx context.Context, client *http.Client) (string, string, error) {
		var r map[string]any
		if err := getJSON(ctx, client, userInfoURL, &r); err != nil {
			return "", "", err
		}
		email, _ := r[emailField].(string)
		name, _ := r[nameField].(string)
		return email, name, nil
	}
}

// makeOIDCFetcher GETs userInfoURL expecting an OIDC {email, name} response.
func makeOIDCFetcher(userInfoURL string) func(context.Context, *http.Client) (string, string, error) {
	return func(ctx context.Context, client *http.Client) (string, string, error) {
		var r struct {
			Email string `json:"email"`
			Name  string `json:"name"`
		}
		if err := getJSON(ctx, client, userInfoURL, &r); err != nil {
			return "", "", err
		}
		return r.Email, r.Name, nil
	}
}

// ── Custom fetchers ───────────────────────────────────────────────────────────

func fetchGoogleUser(ctx context.Context, client *http.Client) (email, name string, err error) {
	var r struct {
		Email string `json:"email"`
		Name  string `json:"name"`
	}
	if err = getJSON(ctx, client, "https://www.googleapis.com/oauth2/v2/userinfo", &r); err != nil {
		return
	}
	return r.Email, r.Name, nil
}

func fetchGitHubUser(ctx context.Context, client *http.Client) (email, name string, err error) {
	var u struct {
		Email string `json:"email"`
		Login string `json:"login"`
		Name  string `json:"name"`
	}
	if err = getJSON(ctx, client, "https://api.github.com/user", &u); err != nil {
		return
	}
	email, name = u.Email, u.Name
	if name == "" {
		name = u.Login
	}
	if email != "" {
		return
	}
	// Primary email may be private — fallback to /user/emails.
	var emails []struct {
		Email   string `json:"email"`
		Primary bool   `json:"primary"`
	}
	if err = getJSON(ctx, client, "https://api.github.com/user/emails", &emails); err != nil {
		return
	}
	for _, e := range emails {
		if e.Primary {
			email = e.Email
			break
		}
	}
	return
}

func fetchKakaoUser(ctx context.Context, client *http.Client) (email, name string, err error) {
	var r struct {
		KakaoAccount struct {
			Email string `json:"email"`
		} `json:"kakao_account"`
		Properties struct {
			Nickname string `json:"nickname"`
		} `json:"properties"`
	}
	if err = getJSON(ctx, client, "https://kapi.kakao.com/v2/user/me", &r); err != nil {
		return
	}
	return r.KakaoAccount.Email, r.Properties.Nickname, nil
}

func fetchTwitterUser(ctx context.Context, client *http.Client) (email, name string, err error) {
	var r struct {
		Data struct {
			ID   string `json:"id"`
			Name string `json:"name"`
		} `json:"data"`
	}
	if err = getJSON(ctx, client, "https://api.twitter.com/2/users/me?user.fields=id,name", &r); err != nil {
		return
	}
	// Twitter OAuth2 does not expose email without the email scope.
	return r.Data.ID + "@twitter.placeholder", r.Data.Name, nil
}

func fetchAppleUser(_ context.Context, _ *http.Client) (string, string, error) {
	// Apple has no userinfo endpoint; email is in the id_token JWT from Exchange.
	// shortcut: returns empty email; upgrade with JWT decode of id_token.
	return "", "", nil
}

func fetchBitbucketUser(ctx context.Context, client *http.Client) (email, name string, err error) {
	var u struct {
		DisplayName string `json:"display_name"`
	}
	if err = getJSON(ctx, client, "https://api.bitbucket.org/2.0/user", &u); err != nil {
		return
	}
	name = u.DisplayName
	var r struct {
		Values []struct {
			Email     string `json:"email"`
			IsPrimary bool   `json:"is_primary"`
		} `json:"values"`
	}
	if err = getJSON(ctx, client, "https://api.bitbucket.org/2.0/user/emails", &r); err != nil {
		return
	}
	for _, e := range r.Values {
		if e.IsPrimary {
			email = e.Email
			break
		}
	}
	return
}

func fetchDropboxUser(ctx context.Context, client *http.Client) (email, name string, err error) {
	var r struct {
		Email string `json:"email"`
		Name  struct {
			DisplayName string `json:"display_name"`
		} `json:"name"`
	}
	if err = postNoBody(ctx, client, "https://api.dropboxapi.com/2/users/get_current_account", &r); err != nil {
		return
	}
	return r.Email, r.Name.DisplayName, nil
}

func fetchHerokuUser(ctx context.Context, client *http.Client) (email, name string, err error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://api.heroku.com/account", nil)
	if err != nil {
		return
	}
	req.Header.Set("Accept", "application/vnd.heroku+json; version=3")
	resp, err := client.Do(req)
	if err != nil {
		return
	}
	defer resp.Body.Close()
	var r struct {
		Email string `json:"email"`
		Name  string `json:"name"`
	}
	if err = json.NewDecoder(resp.Body).Decode(&r); err != nil {
		return
	}
	return r.Email, r.Name, nil
}

func fetchEveUser(ctx context.Context, client *http.Client) (email, name string, err error) {
	// Eve access token is a JWT; sub = "CHARACTER:EVE:<id>". No email available.
	// shortcut: returns ID placeholder; upgrade with ESI character lookup.
	var r struct {
		Sub string `json:"sub"`
	}
	if err = getJSON(ctx, client, "https://login.eveonline.com/v2/oauth/verify", &r); err != nil {
		return
	}
	return r.Sub + "@eve.placeholder", r.Sub, nil
}

func fetchFitbitUser(ctx context.Context, client *http.Client) (email, name string, err error) {
	// Fitbit profile does not include email without the email scope.
	// shortcut: returns fullName only; add "profile email" to scopes to get email.
	var r struct {
		User struct {
			FullName string `json:"fullName"`
		} `json:"user"`
	}
	if err = getJSON(ctx, client, "https://api.fitbit.com/1/user/-/profile.json", &r); err != nil {
		return
	}
	return "", r.User.FullName, nil
}

func fetchVKUser(ctx context.Context, client *http.Client) (email, name string, err error) {
	var r struct {
		User struct {
			Email     string `json:"email"`
			FirstName string `json:"first_name"`
			LastName  string `json:"last_name"`
		} `json:"user"`
	}
	if err = postNoBody(ctx, client, "https://id.vk.com/oauth2/user_info", &r); err != nil {
		return
	}
	return r.User.Email, r.User.FirstName + " " + r.User.LastName, nil
}
