package main

import "testing"

func TestValidateFormatFlags(t *testing.T) {
	tests := []struct {
		name    string
		kb      bool
		mb      bool
		gb      bool
		wantErr bool
	}{
		{name: "no flags"},
		{name: "kbps only", kb: true},
		{name: "mbps only", mb: true},
		{name: "gbps only", gb: true},
		{name: "kbps and mbps", kb: true, mb: true, wantErr: true},
		{name: "kbps and gbps", kb: true, gb: true, wantErr: true},
		{name: "mbps and gbps", mb: true, gb: true, wantErr: true},
		{name: "all flags", kb: true, mb: true, gb: true, wantErr: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := validateFormatFlags(tc.kb, tc.mb, tc.gb)
			if tc.wantErr && err == nil {
				t.Fatalf("expected an error, got nil")
			}
			if !tc.wantErr && err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}

func TestFormatAutoUnits(t *testing.T) {
	tests := []struct {
		kbps  float64
		value string
		unit  string
	}{
		{kbps: 0, value: "0", unit: "Kbps"},
		{kbps: 999.4, value: "999", unit: "Kbps"},
		{kbps: 1000, value: "1.00", unit: "Mbps"},
		{kbps: 1500, value: "1.50", unit: "Mbps"},
		{kbps: 1000000, value: "1.00", unit: "Gbps"},
		{kbps: 2500000, value: "2.50", unit: "Gbps"},
	}

	for _, tc := range tests {
		value, unit := format(tc.kbps, false, false, false)
		if value != tc.value || unit != tc.unit {
			t.Errorf("format(%v) = %q %q, want %q %q", tc.kbps, value, unit, tc.value, tc.unit)
		}
	}
}

func TestFormatForcedUnits(t *testing.T) {
	tests := []struct {
		name  string
		kbps  float64
		kb    bool
		mb    bool
		gb    bool
		value string
		unit  string
	}{
		{name: "forced kbps", kbps: 1500, kb: true, value: "1500", unit: "Kbps"},
		{name: "forced mbps", kbps: 1500, mb: true, value: "1.50", unit: "Mbps"},
		{name: "forced gbps", kbps: 1500, gb: true, value: "0.00", unit: "Gbps"},
		{name: "forced kbps rounds", kbps: 1500.6, kb: true, value: "1501", unit: "Kbps"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			value, unit := format(tc.kbps, tc.kb, tc.mb, tc.gb)
			if value != tc.value || unit != tc.unit {
				t.Fatalf("format() = %q %q, want %q %q", value, unit, tc.value, tc.unit)
			}
		})
	}
}
