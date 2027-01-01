package models

import validation "github.com/go-ozzo/ozzo-validation/v4"

// RoutingProvider names a supported direction API provider.
type RoutingProvider string

// RoutingFallback is an ordered list of fallback providers stored as a JSON blob.
type RoutingFallback []RoutingProvider

const (
	RoutingProviderNaver  RoutingProvider = "naver"
	RoutingProviderKakao  RoutingProvider = "kakao"
	RoutingProviderGoogle RoutingProvider = "google"
	RoutingProviderNone   RoutingProvider = ""
)

// Routing holds direction API credentials and provider preferences.
type Routing struct {
	DefaultProvider   RoutingProvider  `json:"default_provider"`
	FallbackOrder     *RoutingFallback `json:"fallback_order"`
	NaverClientID     string           `json:"naver_client_id"`
	NaverClientSecret string           `json:"naver_client_secret"`
	KakaoRestAPIKey   string           `json:"kakao_rest_api_key"`
	GoogleAPIKey      string           `json:"google_api_key"`
}

// Validate validates Routing.
func (v Routing) Validate() error {
	return validation.ValidateStruct(&v,
		validation.Field(&v.DefaultProvider,
			validation.In(
				RoutingProviderNaver,
				RoutingProviderKakao,
				RoutingProviderGoogle,
				RoutingProviderNone,
			)),
	)
}
