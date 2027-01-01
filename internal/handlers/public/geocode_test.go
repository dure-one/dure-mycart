package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/dure-one/dure-mycart/internal/models"
)

func TestGeocodeNaver_Success(t *testing.T) {
	resp := map[string]any{
		"status": "OK",
		"meta":   map[string]any{"totalCount": 1},
		"addresses": []any{
			map[string]any{
				"roadAddress":  "서울특별시 중구 세종대로 110",
				"jibunAddress": "서울특별시 중구 태평로1가 31",
				"x":            "126.977829",
				"y":            "37.566010",
			},
		},
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("x-ncp-apigw-api-key-id") == "" {
			t.Error("missing naver key-id header")
		}
		if r.URL.Query().Get("query") == "" {
			t.Error("missing query param")
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer srv.Close()

	orig := naverGeocodeURL
	naverGeocodeURL = srv.URL
	defer func() { naverGeocodeURL = orig }()

	cfg := models.Routing{NaverClientID: "id", NaverClientSecret: "sec"}
	result, err := geocodeNaver(context.Background(), cfg, "세종대로 110")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Lng != "126.977829" {
		t.Errorf("lng: want 126.977829, got %s", result.Lng)
	}
	if result.Lat != "37.566010" {
		t.Errorf("lat: want 37.566010, got %s", result.Lat)
	}
	if result.Provider != "naver" {
		t.Errorf("provider: want naver, got %s", result.Provider)
	}
}

func TestGeocodeNaver_ZeroResults(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{
			"status":       "NO_RESULTS",
			"addresses":    []any{},
			"errorMessage": "no results",
		})
	}))
	defer srv.Close()

	orig := naverGeocodeURL
	naverGeocodeURL = srv.URL
	defer func() { naverGeocodeURL = orig }()

	cfg := models.Routing{NaverClientID: "id", NaverClientSecret: "sec"}
	_, err := geocodeNaver(context.Background(), cfg, "nonexistent place xyz")
	if err == nil {
		t.Error("expected error for zero results")
	}
}

func TestGeocodeKakao_Success(t *testing.T) {
	resp := map[string]any{
		"meta": map[string]any{"total_count": 1},
		"documents": []any{
			map[string]any{
				"address_name": "서울 중구 태평로1가 31",
				"x":            "126.977829",
				"y":            "37.566010",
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

	orig := kakaoGeocodeURL
	kakaoGeocodeURL = srv.URL
	defer func() { kakaoGeocodeURL = orig }()

	cfg := models.Routing{KakaoRestAPIKey: "mykey"}
	result, err := geocodeKakao(context.Background(), cfg, "서울 중구 세종대로 110")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Lng != "126.977829" {
		t.Errorf("lng: want 126.977829, got %s", result.Lng)
	}
	if result.Provider != "kakao" {
		t.Errorf("provider: want kakao, got %s", result.Provider)
	}
}

func TestGeocodeKakao_NoDocuments(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{
			"meta":      map[string]any{"total_count": 0},
			"documents": []any{},
		})
	}))
	defer srv.Close()

	orig := kakaoGeocodeURL
	kakaoGeocodeURL = srv.URL
	defer func() { kakaoGeocodeURL = orig }()

	cfg := models.Routing{KakaoRestAPIKey: "key"}
	_, err := geocodeKakao(context.Background(), cfg, "nonexistent")
	if err == nil {
		t.Error("expected error for empty documents")
	}
}

func TestGeocodeGoogle_Success(t *testing.T) {
	resp := map[string]any{
		"status": "OK",
		"results": []any{
			map[string]any{
				"formatted_address": "서울특별시 중구 세종대로 110",
				"geometry": map[string]any{
					"location": map[string]any{
						"lat": 37.566010,
						"lng": 126.977829,
					},
				},
			},
		},
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("key") != "gkey" {
			t.Errorf("unexpected key: %s", r.URL.Query().Get("key"))
		}
		if r.URL.Query().Get("address") == "" {
			t.Error("missing address param")
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer srv.Close()

	orig := googleGeocodeURL
	googleGeocodeURL = srv.URL
	defer func() { googleGeocodeURL = orig }()

	cfg := models.Routing{GoogleAPIKey: "gkey"}
	result, err := geocodeGoogle(context.Background(), cfg, "서울특별시 중구 세종대로 110")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// Verify lng and lat format
	if result.Lng == "" {
		t.Error("lng should not be empty")
	}
	if result.Lat == "" {
		t.Error("lat should not be empty")
	}
	if result.Provider != "google" {
		t.Errorf("provider: want google, got %s", result.Provider)
	}
}

func TestGeocodeGoogle_RequestDenied(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{
			"status":        "REQUEST_DENIED",
			"error_message": "invalid key",
			"results":       []any{},
		})
	}))
	defer srv.Close()

	orig := googleGeocodeURL
	googleGeocodeURL = srv.URL
	defer func() { googleGeocodeURL = orig }()

	cfg := models.Routing{GoogleAPIKey: "badkey"}
	_, err := geocodeGoogle(context.Background(), cfg, "Seoul")
	if err == nil {
		t.Error("expected error for REQUEST_DENIED")
	}
}

func TestGeocodeToCoords_ReturnFormat(t *testing.T) {
	resp := map[string]any{
		"status": "OK",
		"addresses": []any{
			map[string]any{"x": "126.978", "y": "37.566", "roadAddress": "Seoul"},
		},
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer srv.Close()

	orig := naverGeocodeURL
	naverGeocodeURL = srv.URL
	defer func() { naverGeocodeURL = orig }()

	cfg := models.Routing{NaverClientID: "id", NaverClientSecret: "sec"}
	coords, err := geocodeToCoords(context.Background(), models.RoutingProviderNaver, cfg, "Seoul")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if coords != "126.978,37.566" {
		t.Errorf("coords format: want '126.978,37.566', got %q", coords)
	}
}
