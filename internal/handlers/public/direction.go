package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"

	"github.com/dure-one/dure-mycart/internal/models"
	"github.com/dure-one/dure-mycart/internal/queries"
	"github.com/dure-one/dure-mycart/pkg/logging"
	"github.com/dure-one/dure-mycart/pkg/webutil"
)

var directionHTTPClient = &http.Client{Timeout: 10 * time.Second}

// normalizeAddress strips Korean postal code bracket prefix like "[08756] " from address strings.
// Many Korean address inputs include this prefix which geocoding/routing APIs don't understand.
func normalizeAddress(s string) string {
	s = strings.TrimSpace(s)
	if len(s) > 0 && s[0] == '[' {
		if end := strings.Index(s, "] "); end != -1 {
			return strings.TrimSpace(s[end+2:])
		}
	}
	return s
}

// isLatLng reports whether s is a "float,float" coordinate pair.
func isLatLng(s string) bool {
	parts := strings.SplitN(s, ",", 2)
	if len(parts) != 2 {
		return false
	}
	_, e1 := strconv.ParseFloat(strings.TrimSpace(parts[0]), 64)
	_, e2 := strconv.ParseFloat(strings.TrimSpace(parts[1]), 64)
	return e1 == nil && e2 == nil
}

// These vars are overridden in tests to point at mock servers.
var (
	naverDirectionURL  = "https://naveropenapi.apigw.ntruss.com/map-direction/v1/driving"
	kakaoDirectionURL  = "https://apis-navi.kakaomobility.com/v1/directions"
	googleDirectionURL = "https://routes.googleapis.com/directions/v2:computeRoutes"
)

// DirectionResult is the normalized response returned by any provider.
type DirectionResult struct {
	DistanceM  int    `json:"distance_m"`
	DurationS  int    `json:"duration_s"`
	TaxiFare   int    `json:"taxi_fare,omitempty"`
	FuelPrice  int    `json:"fuel_price,omitempty"`
	Provider   string `json:"provider"`
}

// Direction handles GET /api/direction?origin=lng,lat&destination=lng,lat
func Direction(c fiber.Ctx) error {
	origin := c.Query("origin")
	destination := c.Query("destination")
	if origin == "" || destination == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "origin and destination required (lng,lat)",
		})
	}

	db := queries.DB()
	log := logging.New()

	cfg, err := queries.GetSettingByGroup[models.Routing](c.Context(), db)
	if err != nil || cfg == nil {
		return webutil.StatusOK(c, "No routing configured", nil)
	}

	for _, p := range buildProviderOrder(*cfg) {
		result, provErr := callProvider(c.Context(), p, *cfg, origin, destination)
		if provErr != nil {
			log.ErrorStack(fmt.Errorf("direction provider %s: %w", p, provErr))
			continue
		}
		return webutil.StatusOK(c, "Direction", result)
	}

	return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{
		"error": "all routing providers failed or none configured",
	})
}

// buildProviderOrder returns an ordered, deduplicated list of providers to try.
func buildProviderOrder(cfg models.Routing) []models.RoutingProvider {
	seen := map[models.RoutingProvider]bool{}
	var order []models.RoutingProvider
	if cfg.DefaultProvider != models.RoutingProviderNone {
		seen[cfg.DefaultProvider] = true
		order = append(order, cfg.DefaultProvider)
	}
	if cfg.FallbackOrder != nil {
		for _, p := range *cfg.FallbackOrder {
			if p != models.RoutingProviderNone && !seen[p] {
				seen[p] = true
				order = append(order, p)
			}
		}
	}
	// append any remaining configured providers not yet in list
	all := []models.RoutingProvider{
		models.RoutingProviderNaver,
		models.RoutingProviderKakao,
		models.RoutingProviderGoogle,
	}
	for _, p := range all {
		if !seen[p] {
			// only add if provider has keys
			switch p {
			case models.RoutingProviderNaver:
				if cfg.NaverClientID != "" {
					order = append(order, p)
				}
			case models.RoutingProviderKakao:
				if cfg.KakaoRestAPIKey != "" {
					order = append(order, p)
				}
			case models.RoutingProviderGoogle:
				if cfg.GoogleAPIKey != "" {
					order = append(order, p)
				}
			}
		}
	}
	return order
}

func callProvider(ctx context.Context, p models.RoutingProvider, cfg models.Routing, origin, destination string) (*DirectionResult, error) {
	o, d := normalizeAddress(origin), normalizeAddress(destination)
	// Naver and Kakao direction APIs require lng,lat coordinates.
	// Auto-geocode text addresses using the same provider.
	if p != models.RoutingProviderGoogle && (!isLatLng(o) || !isLatLng(d)) {
		var err error
		if !isLatLng(o) {
			o, err = geocodeToCoords(ctx, p, cfg, o)
			if err != nil {
				return nil, fmt.Errorf("geocoding origin for %s: %w", p, err)
			}
		}
		if !isLatLng(d) {
			d, err = geocodeToCoords(ctx, p, cfg, d)
			if err != nil {
				return nil, fmt.Errorf("geocoding destination for %s: %w", p, err)
			}
		}
	}
	switch p {
	case models.RoutingProviderNaver:
		return callNaver(ctx, cfg, o, d)
	case models.RoutingProviderKakao:
		return callKakao(ctx, cfg, o, d)
	case models.RoutingProviderGoogle:
		return callGoogle(ctx, cfg, o, d)
	}
	return nil, fmt.Errorf("unknown provider: %s", p)
}

func callNaver(ctx context.Context, cfg models.Routing, origin, destination string) (*DirectionResult, error) {
	params := url.Values{"start": {origin}, "goal": {destination}, "option": {"traoptimal"}}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet,
		naverDirectionURL+"?"+params.Encode(), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("x-ncp-apigw-api-key-id", cfg.NaverClientID)
	req.Header.Set("x-ncp-apigw-api-key", cfg.NaverClientSecret)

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
		return nil, fmt.Errorf("naver returned %d", resp.StatusCode)
	}

	var parsed struct {
		Code  int `json:"code"`
		Route map[string][]struct {
			Summary struct {
				Distance int `json:"distance"`
				Duration int `json:"duration"`
				TaxiFare int `json:"taxiFare"`
				FuelPrice int `json:"fuelPrice"`
			} `json:"summary"`
		} `json:"route"`
	}
	if err := json.Unmarshal(body, &parsed); err != nil {
		return nil, err
	}
	if parsed.Code != 0 {
		return nil, fmt.Errorf("naver error code %d", parsed.Code)
	}
	for _, routes := range parsed.Route {
		if len(routes) > 0 {
			s := routes[0].Summary
			return &DirectionResult{
				DistanceM: s.Distance,
				DurationS: s.Duration / 1000,
				TaxiFare:  s.TaxiFare,
				FuelPrice: s.FuelPrice,
				Provider:  "naver",
			}, nil
		}
	}
	return nil, fmt.Errorf("naver: no routes")
}

func callKakao(ctx context.Context, cfg models.Routing, origin, destination string) (*DirectionResult, error) {
	params := url.Values{
		"origin":      {origin},
		"destination": {destination},
		"summary":     {"true"},
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet,
		kakaoDirectionURL+"?"+params.Encode(), nil)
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
		return nil, fmt.Errorf("kakao returned %d", resp.StatusCode)
	}

	var parsed struct {
		Routes []struct {
			ResultCode int `json:"result_code"`
			Summary    struct {
				Distance int `json:"distance"`
				Duration int `json:"duration"`
				Fare     struct {
					Taxi int `json:"taxi"`
				} `json:"fare"`
			} `json:"summary"`
		} `json:"routes"`
	}
	if err := json.Unmarshal(body, &parsed); err != nil {
		return nil, err
	}
	if len(parsed.Routes) == 0 {
		return nil, fmt.Errorf("kakao: no routes")
	}
	r := parsed.Routes[0]
	if r.ResultCode != 0 {
		return nil, fmt.Errorf("kakao result_code %d", r.ResultCode)
	}
	return &DirectionResult{
		DistanceM: r.Summary.Distance,
		DurationS: r.Summary.Duration,
		TaxiFare:  r.Summary.Fare.Taxi,
		Provider:  "kakao",
	}, nil
}

func callGoogle(ctx context.Context, cfg models.Routing, origin, destination string) (*DirectionResult, error) {
	type waypoint struct {
		Address string `json:"address"`
	}
	body := struct {
		Origin      waypoint `json:"origin"`
		Destination waypoint `json:"destination"`
		TravelMode  string   `json:"travelMode"`
	}{
		Origin:      waypoint{Address: origin},
		Destination: waypoint{Address: destination},
		TravelMode:  "DRIVE",
	}
	bodyBytes, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost,
		googleDirectionURL,
		strings.NewReader(string(bodyBytes)))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Goog-Api-Key", cfg.GoogleAPIKey)
	req.Header.Set("X-Goog-FieldMask", "routes.distanceMeters,routes.duration")

	resp, err := directionHTTPClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("google returned %d", resp.StatusCode)
	}

	var parsed struct {
		Routes []struct {
			DistanceMeters int    `json:"distanceMeters"`
			Duration       string `json:"duration"` // e.g. "3600s"
		} `json:"routes"`
	}
	if err := json.Unmarshal(respBody, &parsed); err != nil {
		return nil, err
	}
	if len(parsed.Routes) == 0 {
		return nil, fmt.Errorf("google: no routes")
	}
	r := parsed.Routes[0]
	// Duration format: "NNNs" — parse seconds
	durationS := 0
	if _, err := fmt.Sscanf(r.Duration, "%ds", &durationS); err != nil {
		durationS = 0
	}
	return &DirectionResult{
		DistanceM: r.DistanceMeters,
		DurationS: durationS,
		Provider:  "google",
	}, nil
}
