package models

import validation "github.com/go-ozzo/ozzo-validation/v4"

// OAuthProvider holds one configured OAuth2 provider.
type OAuthProvider struct {
	// ID is a stable short random string assigned at creation.
	ID string `json:"id"`
	// Name is the provider name, e.g. "github", "google", "kakao".
	Name    string            `json:"name"`
	Key     string            `json:"key"`
	Secret  string            `json:"secret"`
	// Extra holds optional provider-specific params (e.g. custom tenant for azuread).
	Extra   map[string]string `json:"extra,omitempty"`
	Scopes  []string          `json:"scopes,omitempty"`
	Enabled bool              `json:"enabled"`
}

// Validate checks required fields.
func (v OAuthProvider) Validate() error {
	return validation.ValidateStruct(&v,
		validation.Field(&v.Name, validation.Required, validation.Length(1, 64)),
		validation.Field(&v.Key, validation.Required, validation.Length(1, 512)),
		validation.Field(&v.Secret, validation.Required, validation.Length(1, 512)),
	)
}
