package main

import (
	"strings"
	"testing"
)

func TestConvertSupportedSizes(t *testing.T) {
	tests := []struct {
		name   string
		gender string
		from   string
		to     string
		size   string
		want   string
	}{
		{"men us to eu", "men", "us", "eu", "10", "44"},
		{"men us to uk half size", "men", "us", "uk", "10.5", "9.5"},
		{"men eu to cm", "men", "eu", "cm", "44", "28"},
		{"men cm to us", "men", "cm", "us", "28", "10"},
		{"men uk to us", "men", "uk", "us", "12", "13"},
		{"men us to us identity", "men", "us", "us", "10", "10"},
		{"men whole number with decimal", "men", "us", "eu", "10.0", "44"},
		{"women us to eu", "women", "us", "eu", "8", "39"},
		{"women uk to us", "women", "uk", "us", "5.5", "8"},
		{"women cm to uk", "women", "cm", "uk", "25", "5.5"},
		{"uppercase gender and units", "WOMEN", "US", "EU", "8.5", "40"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Convert(tt.gender, tt.from, tt.to, tt.size)
			if err != nil {
				t.Fatalf("Convert(%q, %q, %q, %q) returned error: %v", tt.gender, tt.from, tt.to, tt.size, err)
			}
			if got != tt.want {
				t.Fatalf("Convert(%q, %q, %q, %q) = %q, want %q", tt.gender, tt.from, tt.to, tt.size, got, tt.want)
			}
		})
	}
}

