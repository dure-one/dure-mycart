package models

import (
	"testing"
)

func TestValidateISO8601Duration(t *testing.T) {
	cases := []struct {
		input   string
		wantErr bool
	}{
		{"PT30M", false},
		{"P1DT2H30M", false},
		{"P3Y6M4DT12H30M5S", false},
		{"PT0.5S", false},    // fractional seconds are valid
		{"P1W", false},
		{"", false},         // empty is allowed
		{"P", true},         // bare P is invalid
		{"PT", true},        // bare PT is invalid
		{"1h30m", true},     // Go duration format, not ISO 8601
		{"30 minutes", true},
		{"PT-30M", true},    // negative not valid per regex
	}
	for _, tc := range cases {
		err := validateISO8601Duration(tc.input)
		if tc.wantErr && err == nil {
			t.Errorf("validateISO8601Duration(%q) expected error, got nil", tc.input)
		}
		if !tc.wantErr && err != nil {
			t.Errorf("validateISO8601Duration(%q) expected nil, got %v", tc.input, err)
		}
	}
}

func TestScheduleConfigValidate_DurationField(t *testing.T) {
	cfg := ScheduleConfig{
		KRPType: KRPCourier,
		Mode:    "product",
		Fields: []ScheduleFieldDef{
			{Key: "prep_time", Label: "prep", Type: "duration", DefaultValue: "invalid"},
		},
	}
	if err := cfg.Validate(); err == nil {
		t.Error("expected error for invalid duration default_value, got nil")
	}

	cfg.Fields[0].DefaultValue = "PT30M"
	if err := cfg.Validate(); err != nil {
		t.Errorf("expected nil for valid duration default_value, got %v", err)
	}
}

func TestRoutingValidate(t *testing.T) {
	r := Routing{DefaultProvider: RoutingProviderNaver}
	if err := r.Validate(); err != nil {
		t.Errorf("expected nil, got %v", err)
	}

	r.DefaultProvider = "invalid_provider"
	if err := r.Validate(); err == nil {
		t.Error("expected error for invalid provider, got nil")
	}
}
