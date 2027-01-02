package handlers

import (
	"context"
	"log/slog"

	"github.com/markbates/goth"
	"github.com/markbates/goth/providers/amazon"
	"github.com/markbates/goth/providers/apple"
	"github.com/markbates/goth/providers/auth0"
	"github.com/markbates/goth/providers/azuread"
	"github.com/markbates/goth/providers/battlenet"
	"github.com/markbates/goth/providers/bitbucket"
	"github.com/markbates/goth/providers/box"
	"github.com/markbates/goth/providers/cloudfoundry"
	"github.com/markbates/goth/providers/dailymotion"
	"github.com/markbates/goth/providers/deezer"
	"github.com/markbates/goth/providers/digitalocean"
	"github.com/markbates/goth/providers/discord"
	"github.com/markbates/goth/providers/dropbox"
	"github.com/markbates/goth/providers/eveonline"
	"github.com/markbates/goth/providers/facebook"
	"github.com/markbates/goth/providers/fitbit"
	"github.com/markbates/goth/providers/gitea"
	"github.com/markbates/goth/providers/github"
	"github.com/markbates/goth/providers/gitlab"
	"github.com/markbates/goth/providers/google"
	"github.com/markbates/goth/providers/gplus"
	"github.com/markbates/goth/providers/heroku"
	"github.com/markbates/goth/providers/influxcloud"
	"github.com/markbates/goth/providers/instagram"
	"github.com/markbates/goth/providers/intercom"
	"github.com/markbates/goth/providers/kakao"
	"github.com/markbates/goth/providers/lastfm"
	"github.com/markbates/goth/providers/line"
	"github.com/markbates/goth/providers/linkedin"
	"github.com/markbates/goth/providers/mailru"
	"github.com/markbates/goth/providers/meetup"
	"github.com/markbates/goth/providers/microsoftonline"
	"github.com/markbates/goth/providers/naver"
	"github.com/markbates/goth/providers/nextcloud"
	"github.com/markbates/goth/providers/onedrive"
	"github.com/markbates/goth/providers/openidConnect"
	"github.com/markbates/goth/providers/paypal"
	"github.com/markbates/goth/providers/salesforce"
	"github.com/markbates/goth/providers/shopify"
	"github.com/markbates/goth/providers/slack"
	"github.com/markbates/goth/providers/soundcloud"
	"github.com/markbates/goth/providers/spotify"
	"github.com/markbates/goth/providers/steam"
	"github.com/markbates/goth/providers/strava"
	"github.com/markbates/goth/providers/stripe"
	"github.com/markbates/goth/providers/tumblr"
	"github.com/markbates/goth/providers/twitch"
	"github.com/markbates/goth/providers/twitter"
	"github.com/markbates/goth/providers/typetalk"
	"github.com/markbates/goth/providers/uber"
	"github.com/markbates/goth/providers/vk"
	"github.com/markbates/goth/providers/wepay"
	"github.com/markbates/goth/providers/xero"
	"github.com/markbates/goth/providers/yahoo"
	"github.com/markbates/goth/providers/yammer"
	"github.com/markbates/goth/providers/yandex"

	"github.com/dure-one/dure-mycart/internal/models"
	"github.com/dure-one/dure-mycart/internal/queries"
)

// callbackURL builds the absolute OAuth callback URL for a provider.
func callbackURL(base, providerName string) string {
	return base + "/api/customer/oauth/" + providerName + "/callback"
}

// RegisterOAuthProviders loads enabled providers from DB and registers them with goth.
// Safe to call multiple times; goth.UseProviders replaces the registered list on each call.
func RegisterOAuthProviders(ctx context.Context, baseURL string) error {
	db := queries.DB()
	stored, err := db.GetOAuthProviders(ctx)
	if err != nil {
		return err
	}

	var ps []goth.Provider
	for _, p := range stored {
		if !p.Enabled {
			continue
		}
		if provider := buildProvider(p, callbackURL(baseURL, p.Name)); provider != nil {
			ps = append(ps, provider)
		} else {
			slog.Warn("oauth: unknown provider name, skipping", "name", p.Name)
		}
	}
	goth.UseProviders(ps...)
	return nil
}

// buildProvider constructs a goth.Provider from a stored OAuthProvider config.
// Returns nil for unrecognized provider names.
func buildProvider(p models.OAuthProvider, cb string) goth.Provider {
	switch p.Name {
	case "amazon":
		return amazon.New(p.Key, p.Secret, cb)
	case "apple":
		return apple.New(p.Key, p.Secret, cb, nil)
	case "auth0":
		domain := p.Extra["domain"]
		if domain == "" {
			slog.Warn("oauth: auth0 requires extra.domain", "id", p.ID)
			return nil
		}
		return auth0.New(p.Key, p.Secret, domain, cb)
	case "azuread":
		return azuread.New(p.Key, p.Secret, cb, nil)
	case "battlenet":
		return battlenet.New(p.Key, p.Secret, cb)
	case "bitbucket":
		return bitbucket.New(p.Key, p.Secret, cb)
	case "box":
		return box.New(p.Key, p.Secret, cb)
	case "cloudfoundry":
		apiv := p.Extra["apiv"]
		if apiv == "" {
			apiv = "https://api.run.pivotal.io"
		}
		return cloudfoundry.New(apiv, p.Key, p.Secret, cb)
	case "dailymotion":
		return dailymotion.New(p.Key, p.Secret, cb)
	case "deezer":
		return deezer.New(p.Key, p.Secret, cb)
	case "digitalocean":
		return digitalocean.New(p.Key, p.Secret, cb)
	case "discord":
		return discord.New(p.Key, p.Secret, cb)
	case "dropbox":
		return dropbox.New(p.Key, p.Secret, cb)
	case "eveonline":
		return eveonline.New(p.Key, p.Secret, cb)
	case "facebook":
		return facebook.New(p.Key, p.Secret, cb)
	case "fitbit":
		return fitbit.New(p.Key, p.Secret, cb)
	case "gitea":
		customURL := p.Extra["custom_url"]
		if customURL == "" {
			customURL = "https://gitea.com"
		}
		return gitea.NewCustomisedURL(p.Key, p.Secret, cb, customURL+"/login/oauth/authorize", customURL+"/login/oauth/access_token", customURL+"/api/v1/user")
	case "github":
		return github.New(p.Key, p.Secret, cb)
	case "gitlab":
		return gitlab.New(p.Key, p.Secret, cb)
	case "google":
		return google.New(p.Key, p.Secret, cb)
	case "gplus":
		return gplus.New(p.Key, p.Secret, cb)
	case "heroku":
		return heroku.New(p.Key, p.Secret, cb)
	case "influxcloud":
		return influxcloud.New(p.Key, p.Secret, cb)
	case "instagram":
		return instagram.New(p.Key, p.Secret, cb)
	case "intercom":
		return intercom.New(p.Key, p.Secret, cb)
	case "kakao":
		return kakao.New(p.Key, p.Secret, cb)
	case "lastfm":
		return lastfm.New(p.Key, p.Secret, cb)
	case "line":
		return line.New(p.Key, p.Secret, cb)
	case "linkedin":
		return linkedin.New(p.Key, p.Secret, cb)
	case "mailru":
		return mailru.New(p.Key, p.Secret, cb)
	case "meetup":
		return meetup.New(p.Key, p.Secret, cb)
	case "microsoftonline":
		return microsoftonline.New(p.Key, p.Secret, cb)
	case "naver":
		return naver.New(p.Key, p.Secret, cb)
	case "nextcloud":
		customURL := p.Extra["custom_url"]
		if customURL == "" {
			slog.Warn("oauth: nextcloud requires extra.custom_url", "id", p.ID)
			return nil
		}
		return nextcloud.NewCustomisedURL(p.Key, p.Secret, cb,
			customURL+"/index.php/apps/oauth2/authorize",
			customURL+"/index.php/apps/oauth2/api/v1/token",
			customURL+"/ocs/v2.php/cloud/user?format=json")
	case "onedrive":
		return onedrive.New(p.Key, p.Secret, cb)
	case "openidConnect":
		discoveryURL := p.Extra["discovery_url"]
		if discoveryURL == "" {
			slog.Warn("oauth: openidConnect requires extra.discovery_url", "id", p.ID)
			return nil
		}
		provider, err := openidConnect.New(p.Key, p.Secret, cb, discoveryURL)
		if err != nil {
			slog.Warn("oauth: openidConnect init failed", "id", p.ID, "err", err)
			return nil
		}
		return provider
	case "paypal":
		return paypal.New(p.Key, p.Secret, cb)
	case "salesforce":
		return salesforce.New(p.Key, p.Secret, cb)
	case "shopify":
		return shopify.New(p.Key, p.Secret, cb)
	case "slack":
		return slack.New(p.Key, p.Secret, cb)
	case "soundcloud":
		return soundcloud.New(p.Key, p.Secret, cb)
	case "spotify":
		return spotify.New(p.Key, p.Secret, cb)
	case "steam":
		return steam.New(p.Key, cb)
	case "strava":
		return strava.New(p.Key, p.Secret, cb)
	case "stripe":
		return stripe.New(p.Key, p.Secret, cb)
	case "tumblr":
		return tumblr.New(p.Key, p.Secret, cb)
	case "twitch":
		return twitch.New(p.Key, p.Secret, cb)
	case "twitter":
		return twitter.New(p.Key, p.Secret, cb)
	case "typetalk":
		return typetalk.New(p.Key, p.Secret, cb)
	case "uber":
		return uber.New(p.Key, p.Secret, cb)
	case "vk":
		return vk.New(p.Key, p.Secret, cb)
	case "wepay":
		return wepay.New(p.Key, p.Secret, cb, "")
	case "xero":
		return xero.New(p.Key, p.Secret, cb)
	case "yahoo":
		return yahoo.New(p.Key, p.Secret, cb)
	case "yammer":
		return yammer.New(p.Key, p.Secret, cb)
	case "yandex":
		return yandex.New(p.Key, p.Secret, cb)
	}
	return nil
}
