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

func TestConvertUnsupportedSizes(t *testing.T) {
	tests := []struct {
		name   string
		gender string
		from   string
		to     string
		size   string
		want   string
	}{
		{"men us size not in table", "men", "us", "eu", "13.5", "unsupported US men size 13.5"},
		{"men us small size", "men", "us", "eu", "5", "unsupported US men size 5"},
		{"men eu half size missing", "men", "eu", "us", "43.5", "unsupported EU men size 43.5"},
		{"men uk size missing", "men", "uk", "us", "2", "unsupported UK men size 2"},
		{"women us size missing", "women", "us", "eu", "13.5", "unsupported US women size 13.5"},
		{"women eu size missing", "women", "eu", "us", "45", "unsupported EU women size 45"},
		{"women cm size missing", "women", "cm", "us", "30", "unsupported CM women size 30"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Convert(tt.gender, tt.from, tt.to, tt.size)
			if err == nil {
				t.Fatalf("Convert(%q, %q, %q, %q) succeeded, want error", tt.gender, tt.from, tt.to, tt.size)
			}
			if !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("error = %q, want it to contain %q", err.Error(), tt.want)
			}
			if !strings.Contains(err.Error(), "supported sizes:") {
				t.Fatalf("error = %q, want it to list supported sizes", err.Error())
			}
		})
	}
}

func TestConvertAll(t *testing.T) {
	row, err := ConvertAll("men", "us", "10.0")
	if err != nil {
		t.Fatalf("ConvertAll returned error: %v", err)
	}
	want := SizeRow{US: "10", EU: "44", UK: "9", CM: "28"}
	if row != want {
		t.Fatalf("ConvertAll(men, us, 10.0) = %+v, want %+v", row, want)
	}

	row, err = ConvertAll("women", "uk", "5.5")
	if err != nil {
		t.Fatalf("women ConvertAll returned error: %v", err)
	}
	if row.US != "8" || row.EU != "39" || row.CM != "25" {
		t.Fatalf("women UK 5.5 row = %+v", row)
	}
}

func TestConvertAllErrors(t *testing.T) {
	if _, err := ConvertAll("men", "us", "13.5"); err == nil || !strings.Contains(err.Error(), "supported sizes:") {
		t.Fatalf("unsupported size error = %v", err)
	}
	if _, err := ConvertAll("kids", "us", "10"); err == nil || !strings.Contains(err.Error(), "unsupported gender") {
		t.Fatalf("bad gender error = %v", err)
	}
	if _, err := ConvertAll("men", "inches", "10"); err == nil || !strings.Contains(err.Error(), "unsupported unit") {
		t.Fatalf("bad unit error = %v", err)
	}
}

func TestNearestConvert(t *testing.T) {
	matched, converted, err := NearestConvert("men", "us", "eu", "10.3")
	if err != nil {
		t.Fatalf("NearestConvert error: %v", err)
	}
	if matched != "10.5" || converted != "44.5" {
		t.Fatalf("nearest = %q -> %q, want 10.5 -> 44.5", matched, converted)
	}
	matched, converted, err = NearestConvert("men", "us", "eu", "10")
	if err != nil || matched != "10" || converted != "44" {
		t.Fatalf("exact nearest = %q -> %q, %v", matched, converted, err)
	}
	matched, converted, err = NearestConvert("women", "uk", "us", "4.2")
	if err != nil || matched != "4" || converted != "6.5" {
		t.Fatalf("women nearest = %q -> %q, %v", matched, converted, err)
	}
}

func TestNearestConvertTiePrefersSmallerSize(t *testing.T) {
	matched, converted, err := NearestConvert("men", "us", "eu", "6.25")
	if err != nil {
		t.Fatalf("NearestConvert error: %v", err)
	}
	if matched != "6" || converted != "38.5" {
		t.Fatalf("tie = %q -> %q, want 6 -> 38.5", matched, converted)
	}
}

func TestNearestConvertErrors(t *testing.T) {
	cases := []struct {
		gender, from, to, size, want string
	}{
		{"kids", "us", "eu", "10", "unsupported gender"},
		{"men", "inches", "eu", "10", "unsupported unit"},
		{"men", "us", "france", "10", "unsupported unit"},
		{"men", "us", "eu", "ten", "size must be a positive number"},
	}
	for _, tc := range cases {
		if _, _, err := NearestConvert(tc.gender, tc.from, tc.to, tc.size); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Fatalf("NearestConvert(%q, %q, %q, %q) error = %v, want %q",
				tc.gender, tc.from, tc.to, tc.size, err, tc.want)
		}
	}
}

func TestConvertInvalidInputs(t *testing.T) {
	tests := []struct {
		name   string
		gender string
		from   string
		to     string
		size   string
		want   string
	}{
		{"bad gender", "kids", "us", "eu", "10", "unsupported gender"},
		{"bad source unit", "men", "inches", "eu", "10", "unsupported unit"},
		{"bad target unit", "men", "us", "france", "10", "unsupported unit"},
		{"non numeric size", "men", "us", "eu", "ten", "size must be a positive number"},
		{"negative size", "men", "us", "eu", "-10", "size must be a positive number"},
		{"zero size", "men", "us", "eu", "0", "size must be a positive number"},
		{"too many dots", "men", "us", "eu", "10.5.5", "size must be a positive number"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Convert(tt.gender, tt.from, tt.to, tt.size)
			if err == nil {
				t.Fatalf("Convert(%q, %q, %q, %q) succeeded, want error", tt.gender, tt.from, tt.to, tt.size)
			}
			if !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("error = %q, want it to contain %q", err.Error(), tt.want)
			}
		})
	}
}
