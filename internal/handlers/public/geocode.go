package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"

	"github.com/gofiber/fiber/v3"

	"github.com/dure-one/dure-mycart/internal/models"
	"github.com/dure-one/dure-mycart/internal/queries"
	"github.com/dure-one/dure-mycart/pkg/webutil"
)

// URL vars overridable in tests.
var (
	naverGeocodeURL  = "https://naveropenapi.apigw.ntruss.com/map-geocode/v2/geocode"
	kakaoGeocodeURL  = "https://dapi.kakao.com/v2/local/search/address.json"
	googleGeocodeURL = "https://maps.googleapis.com/maps/api/geocode/json"
)

// GeocodeResult is the normalized geocoding response.
type GeocodeResult struct {
	Lng              string `json:"lng"`
	Lat              string `json:"lat"`
	FormattedAddress string `json:"formatted_address,omitempty"`
	Provider         string `json:"provider"`
}

// Geocode handles GET /api/geocode?address=TEXT
func Geocode(c fiber.Ctx) error {
	address := normalizeAddress(c.Query("address"))
	if address == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "address required"})
	}

	db := queries.DB()
	cfg, err := queries.GetSettingByGroup[models.Routing](c.Context(), db)
	if err != nil || cfg == nil {
		return webutil.StatusOK(c, "No routing configured", nil)
	}

	for _, p := range buildProviderOrder(*cfg) {
		result, provErr := geocodeWithProvider(c.Context(), p, *cfg, address)
		if provErr != nil {
			continue
		}
		return webutil.StatusOK(c, "Geocode", result)
	}

	return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{
		"error": "geocoding failed for all configured providers",
	})
}

// geocodeWithProvider calls the given provider's forward geocoding API.
// Returns "lng,lat" string on success (matching the format direction APIs expect).
func geocodeWithProvider(ctx context.Context, p models.RoutingProvider, cfg models.Routing, address string) (*GeocodeResult, error) {
	switch p {
	case models.RoutingProviderNaver:
		return geocodeNaver(ctx, cfg, address)
	case models.RoutingProviderKakao:
		return geocodeKakao(ctx, cfg, address)
	case models.RoutingProviderGoogle:
		return geocodeGoogle(ctx, cfg, address)
	}
	return nil, fmt.Errorf("unknown provider: %s", p)
}

// geocodeToCoords geocodes a text address to "lng,lat" string.
// Used internally by the direction handler.
func geocodeToCoords(ctx context.Context, p models.RoutingProvider, cfg models.Routing, address string) (string, error) {
	r, err := geocodeWithProvider(ctx, p, cfg, address)
	if err != nil {
		return "", err
	}
	return r.Lng + "," + r.Lat, nil
}

func geocodeNaver(ctx context.Context, cfg models.Routing, address string) (*GeocodeResult, error) {
	params := url.Values{"query": {address}}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, naverGeocodeURL+"?"+params.Encode(), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("x-ncp-apigw-api-key-id", cfg.NaverClientID)
	req.Header.Set("x-ncp-apigw-api-key", cfg.NaverClientSecret)
	req.Header.Set("Accept", "application/json")

	resp, err := directionHTTPClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("naver geocode returned %d", resp.StatusCode)
	}

	var parsed struct {
		Status    string `json:"status"`
		Addresses []struct {
			RoadAddress  string `json:"roadAddress"`
			JibunAddress string `json:"jibunAddress"`
			X            string `json:"x"` // longitude
			Y            string `json:"y"` // latitude
		} `json:"addresses"`
		ErrorMessage string `json:"errorMessage"`
	}
	if err := json.Unmarshal(body, &parsed); err != nil {
		return nil, err
	}
	if parsed.Status != "OK" || len(parsed.Addresses) == 0 {
		return nil, fmt.Errorf("naver geocode: %s (status=%s)", parsed.ErrorMessage, parsed.Status)
	}
	a := parsed.Addresses[0]
	formatted := a.RoadAddress
	if formatted == "" {
		formatted = a.JibunAddress
	}
	return &GeocodeResult{Lng: a.X, Lat: a.Y, FormattedAddress: formatted, Provider: "naver"}, nil
}

func geocodeKakao(ctx context.Context, cfg models.Routing, address string) (*GeocodeResult, error) {
	params := url.Values{"query": {address}}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, kakaoGeocodeURL+"?"+params.Encode(), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "KakaoAK "+cfg.KakaoRestAPIKey)

	resp, err := directionHTTPClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("kakao geocode returned %d", resp.StatusCode)
	}

	var parsed struct {
		Documents []struct {
			AddressName string `json:"address_name"`
			X           string `json:"x"` // longitude
			Y           string `json:"y"` // latitude
		} `json:"documents"`
		Meta struct {
			TotalCount int `json:"total_count"`
		} `json:"meta"`
	}
	if err := json.Unmarshal(body, &parsed); err != nil {
		return nil, err
	}
	if len(parsed.Documents) == 0 {
		return nil, fmt.Errorf("kakao geocode: no results")
	}
	d := parsed.Documents[0]
	return &GeocodeResult{Lng: d.X, Lat: d.Y, FormattedAddress: d.AddressName, Provider: "kakao"}, nil
}

func geocodeGoogle(ctx context.Context, cfg models.Routing, address string) (*GeocodeResult, error) {
	params := url.Values{"address": {address}, "key": {cfg.GoogleAPIKey}}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, googleGeocodeURL+"?"+params.Encode(), nil)
	if err != nil {
		return nil, err
	}

	resp, err := directionHTTPClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("google geocode returned %d", resp.StatusCode)
	}

	var parsed struct {
		Status  string `json:"status"`
		Results []struct {
			FormattedAddress string `json:"formatted_address"`
			Geometry         struct {
				Location struct {
					Lat float64 `json:"lat"`
					Lng float64 `json:"lng"`
				} `json:"location"`
			} `json:"geometry"`
		} `json:"results"`
		ErrorMessage string `json:"error_message,omitempty"`
	}
	if err := json.Unmarshal(body, &parsed); err != nil {
		return nil, err
	}
	if parsed.Status != "OK" || len(parsed.Results) == 0 {
		return nil, fmt.Errorf("google geocode: %s (status=%s)", parsed.ErrorMessage, parsed.Status)
	}
	r := parsed.Results[0]
	lng := fmt.Sprintf("%f", r.Geometry.Location.Lng)
	lat := fmt.Sprintf("%f", r.Geometry.Location.Lat)
	return &GeocodeResult{Lng: lng, Lat: lat, FormattedAddress: r.FormattedAddress, Provider: "google"}, nil
}
