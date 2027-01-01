package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/dure-one/dure-mycart/internal/models"
)

// isLatLng tests

func TestIsLatLng(t *testing.T) {
	tests := []struct {
		s    string
		want bool
	}{
		{"127.0,37.5", true},
		{"126.978388,37.566610", true},
		{"-73.935242,40.730610", true},
		{"[42938] 대구광역시 달성군 가창면", false},
		{"Seoul Station", false},
		{"", false},
		{"127.0", false},
		{"127.0,abc", false},
	}
	for _, tt := range tests {
		if got := isLatLng(tt.s); got != tt.want {
			t.Errorf("isLatLng(%q) = %v, want %v", tt.s, got, tt.want)
		}
	}
}

// normalizeAddress tests

func TestNormalizeAddress(t *testing.T) {
	tests := []struct {
		s    string
		want string
	}{
		{"[08756] 서울특별시 관악구 남부순환로191가길 25", "서울특별시 관악구 남부순환로191가길 25"},
		{"[42462] 대구광역시 남구 대경3길 20-12", "대구광역시 남구 대경3길 20-12"},
		{"서울특별시 강남구 테헤란로 152", "서울특별시 강남구 테헤란로 152"},
		{"127.0,37.5", "127.0,37.5"},
		{"[no-close", "[no-close"},
		{"  [08000] 청주시 흥덕구  ", "청주시 흥덕구"},
	}
	for _, tt := range tests {
		if got := normalizeAddress(tt.s); got != tt.want {
			t.Errorf("normalizeAddress(%q) = %q, want %q", tt.s, got, tt.want)
		}
	}
}

// buildProviderOrder tests

func TestBuildProviderOrder_DefaultFirst(t *testing.T) {
	fb := models.RoutingFallback{models.RoutingProviderKakao, models.RoutingProviderGoogle}
	cfg := models.Routing{
		DefaultProvider:   models.RoutingProviderNaver,
		FallbackOrder:     &fb,
		NaverClientID:     "id",
		NaverClientSecret: "sec",
		KakaoRestAPIKey:   "kk",
		GoogleAPIKey:      "gk",
	}
	order := buildProviderOrder(cfg)
	if len(order) != 3 {
		t.Fatalf("want 3 providers, got %d", len(order))
	}
	if order[0] != models.RoutingProviderNaver {
		t.Errorf("first should be naver (default), got %s", order[0])
	}
	if order[1] != models.RoutingProviderKakao {
		t.Errorf("second should be kakao (fallback), got %s", order[1])
	}
	if order[2] != models.RoutingProviderGoogle {
		t.Errorf("third should be google (fallback), got %s", order[2])
	}
}

func TestBuildProviderOrder_NoDuplicates(t *testing.T) {
	// Default already in fallback list — must not appear twice.
	fb := models.RoutingFallback{models.RoutingProviderNaver, models.RoutingProviderKakao}
	cfg := models.Routing{
		DefaultProvider:   models.RoutingProviderNaver,
		FallbackOrder:     &fb,
		NaverClientID:     "id",
		NaverClientSecret: "sec",
		KakaoRestAPIKey:   "kk",
	}
	order := buildProviderOrder(cfg)
	seen := map[models.RoutingProvider]int{}
	for _, p := range order {
		seen[p]++
		if seen[p] > 1 {
			t.Errorf("duplicate provider %s in order", p)
		}
	}
}

func TestBuildProviderOrder_NoKeysSkipped(t *testing.T) {
	// Google configured but no key — must not appear.
	cfg := models.Routing{
		DefaultProvider: models.RoutingProviderNaver,
		NaverClientID:   "id",
		NaverClientSecret: "sec",
	}
	order := buildProviderOrder(cfg)
	for _, p := range order {
		if p == models.RoutingProviderGoogle {
			t.Error("google has no key but appeared in order")
		}
		if p == models.RoutingProviderKakao {
			t.Error("kakao has no key but appeared in order")
		}
	}
}

// callNaver test

func TestCallNaver_Success(t *testing.T) {
	resp := map[string]any{
		"code": 0,
		"route": map[string]any{
			"traoptimal": []any{
				map[string]any{
					"summary": map[string]any{
						"distance":  12345,
						"duration":  600000,
						"taxiFare":  8000,
						"fuelPrice": 1500,
					},
				},
			},
		},
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("x-ncp-apigw-api-key-id") == "" {
			t.Error("missing naver api key id header")
		}
		if r.Header.Get("x-ncp-apigw-api-key") == "" {
			t.Error("missing naver api key header")
		}
		if r.URL.Query().Get("start") != "127.0,37.5" {
			t.Errorf("unexpected start: %s", r.URL.Query().Get("start"))
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer srv.Close()

	orig := naverDirectionURL
	naverDirectionURL = srv.URL
	defer func() { naverDirectionURL = orig }()

	cfg := models.Routing{NaverClientID: "myid", NaverClientSecret: "mysec"}
	result, err := callNaver(context.Background(), cfg, "127.0,37.5", "127.1,37.6")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.DistanceM != 12345 {
		t.Errorf("distance_m: want 12345, got %d", result.DistanceM)
	}
	if result.DurationS != 600 { // 600000ms / 1000
		t.Errorf("duration_s: want 600, got %d", result.DurationS)
	}
	if result.TaxiFare != 8000 {
		t.Errorf("taxi_fare: want 8000, got %d", result.TaxiFare)
	}
	if result.Provider != "naver" {
		t.Errorf("provider: want naver, got %s", result.Provider)
	}
}

func TestCallNaver_ErrorCode(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{"code": 1, "message": "invalid"})
	}))
	defer srv.Close()

	orig := naverDirectionURL
	naverDirectionURL = srv.URL
	defer func() { naverDirectionURL = orig }()

	cfg := models.Routing{NaverClientID: "id", NaverClientSecret: "sec"}
	_, err := callNaver(context.Background(), cfg, "127.0,37.5", "127.1,37.6")
	if err == nil {
		t.Error("expected error for non-zero code")
	}
}

// callKakao test

func TestCallKakao_Success(t *testing.T) {
	resp := map[string]any{
		"routes": []any{
			map[string]any{
				"result_code": 0,
				"summary": map[string]any{
					"distance": 9800,
					"duration": 1200,
					"fare":     map[string]any{"taxi": 12000},
				},
			},
		},
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "KakaoAK mykey" {
			t.Errorf("unexpected auth: %s", r.Header.Get("Authorization"))
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer srv.Close()

	orig := kakaoDirectionURL
	kakaoDirectionURL = srv.URL
	defer func() { kakaoDirectionURL = orig }()

	cfg := models.Routing{KakaoRestAPIKey: "mykey"}
	result, err := callKakao(context.Background(), cfg, "127.0,37.5", "127.1,37.6")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.DistanceM != 9800 {
		t.Errorf("distance_m: want 9800, got %d", result.DistanceM)
	}
	if result.DurationS != 1200 {
		t.Errorf("duration_s: want 1200, got %d", result.DurationS)
	}
	if result.TaxiFare != 12000 {
		t.Errorf("taxi_fare: want 12000, got %d", result.TaxiFare)
	}
	if result.Provider != "kakao" {
		t.Errorf("provider: want kakao, got %s", result.Provider)
	}
}

func TestCallKakao_NonZeroResultCode(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{
			"routes": []any{map[string]any{"result_code": 104}},
		})
	}))
	defer srv.Close()

	orig := kakaoDirectionURL
	kakaoDirectionURL = srv.URL
	defer func() { kakaoDirectionURL = orig }()

	cfg := models.Routing{KakaoRestAPIKey: "key"}
	_, err := callKakao(context.Background(), cfg, "127.0,37.5", "127.1,37.6")
	if err == nil {
		t.Error("expected error for non-zero result_code")
	}
}

// callGoogle test

func TestCallGoogle_Success(t *testing.T) {
	resp := map[string]any{
		"routes": []any{
			map[string]any{
				"distanceMeters": 15000,
				"duration":       "1800s",
			},
		},
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("want POST, got %s", r.Method)
		}
		if r.Header.Get("X-Goog-Api-Key") != "gkey" {
			t.Errorf("unexpected api key: %s", r.Header.Get("X-Goog-Api-Key"))
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer srv.Close()

	orig := googleDirectionURL
	googleDirectionURL = srv.URL
	defer func() { googleDirectionURL = orig }()

	cfg := models.Routing{GoogleAPIKey: "gkey"}
	result, err := callGoogle(context.Background(), cfg, "Seoul", "Busan")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.DistanceM != 15000 {
		t.Errorf("distance_m: want 15000, got %d", result.DistanceM)
	}
	if result.DurationS != 1800 {
		t.Errorf("duration_s: want 1800, got %d", result.DurationS)
	}
	if result.Provider != "google" {
		t.Errorf("provider: want google, got %s", result.Provider)
	}
}

func TestCallGoogle_NoRoutes(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{"routes": []any{}})
	}))
	defer srv.Close()

	orig := googleDirectionURL
	googleDirectionURL = srv.URL
	defer func() { googleDirectionURL = orig }()

	cfg := models.Routing{GoogleAPIKey: "key"}
	_, err := callGoogle(context.Background(), cfg, "A", "B")
	if err == nil {
		t.Error("expected error for empty routes")
	}
}
