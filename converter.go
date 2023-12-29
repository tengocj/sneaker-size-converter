package main

import (
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"
	"text/tabwriter"
)

// SizeRow is one row of a sneaker size conversion table.
type SizeRow struct {
	US string
	EU string
	UK string
	CM string
}

// SizeTable is a named example conversion table.
type SizeTable struct {
	Gender string
	Rows   []SizeRow
}

// Example tables loosely based on commonly published Nike-style charts.
// They are illustrative: always check the specific brand's chart before buying.
var menTable = SizeTable{
	Gender: "men",
	Rows: []SizeRow{
		{US: "6", EU: "38.5", UK: "5", CM: "24"},
		{US: "6.5", EU: "39", UK: "5.5", CM: "24.5"},
		{US: "7", EU: "40", UK: "6", CM: "25"},
		{US: "7.5", EU: "40.5", UK: "6.5", CM: "25.5"},
		{US: "8", EU: "41", UK: "7", CM: "26"},
		{US: "8.5", EU: "42", UK: "7.5", CM: "26.5"},
		{US: "9", EU: "42.5", UK: "8", CM: "27"},
		{US: "9.5", EU: "43", UK: "8.5", CM: "27.5"},
		{US: "10", EU: "44", UK: "9", CM: "28"},
		{US: "10.5", EU: "44.5", UK: "9.5", CM: "28.5"},
		{US: "11", EU: "45", UK: "10", CM: "29"},
		{US: "11.5", EU: "45.5", UK: "10.5", CM: "29.5"},
		{US: "12", EU: "46", UK: "11", CM: "30"},
		{US: "12.5", EU: "47", UK: "11.5", CM: "30.5"},
		{US: "13", EU: "47.5", UK: "12", CM: "31"},
		{US: "14", EU: "48.5", UK: "13", CM: "32"},
		{US: "15", EU: "49.5", UK: "14", CM: "33"},
	},
}

var womenTable = SizeTable{
	Gender: "women",
	Rows: []SizeRow{
		{US: "5", EU: "35.5", UK: "2.5", CM: "22"},
		{US: "5.5", EU: "36", UK: "3", CM: "22.5"},
		{US: "6", EU: "36.5", UK: "3.5", CM: "23"},
		{US: "6.5", EU: "37.5", UK: "4", CM: "23.5"},
		{US: "7", EU: "38", UK: "4.5", CM: "24"},
		{US: "7.5", EU: "38.5", UK: "5", CM: "24.5"},
		{US: "8", EU: "39", UK: "5.5", CM: "25"},
		{US: "8.5", EU: "40", UK: "6", CM: "25.5"},
		{US: "9", EU: "40.5", UK: "6.5", CM: "26"},
		{US: "9.5", EU: "41", UK: "7", CM: "26.5"},
		{US: "10", EU: "42", UK: "7.5", CM: "27"},
		{US: "10.5", EU: "42.5", UK: "8", CM: "27.5"},
		{US: "11", EU: "43", UK: "8.5", CM: "28"},
		{US: "11.5", EU: "44", UK: "9", CM: "28.5"},
		{US: "12", EU: "44.5", UK: "9.5", CM: "29"},
	},
}

func tableFor(gender string) (SizeTable, error) {
	switch strings.ToLower(strings.TrimSpace(gender)) {
	case "men", "mens", "man":
		return menTable, nil
	case "women", "womens", "woman":
		return womenTable, nil
	default:
		return SizeTable{}, fmt.Errorf("unsupported gender %q; use men or women", gender)
	}
}

func normalizeUnit(unit string) (string, error) {
	clean := strings.ToLower(strings.TrimSpace(unit))
	switch clean {
	case "us", "eu", "uk", "cm":
		return clean, nil
	default:
		return "", fmt.Errorf("unsupported unit %q; use us, eu, uk or cm", unit)
	}
}

func normalizeSize(size string) (string, error) {
	clean := strings.TrimSpace(size)
	if clean == "" {
		return "", fmt.Errorf("size must be a positive number like 10 or 42.5")
	}
	dots := 0
	digits := 0
	for _, char := range clean {
		switch {
		case char >= '0' && char <= '9':
			digits++
		case char == '.':
			dots++
		default:
			return "", fmt.Errorf("size must be a positive number like 10 or 42.5")
		}
	}
	if digits == 0 || dots > 1 {
		return "", fmt.Errorf("size must be a positive number like 10 or 42.5")
	}
	value, err := strconv.ParseFloat(clean, 64)
	if err != nil || math.IsNaN(value) || math.IsInf(value, 0) || value <= 0 {
		return "", fmt.Errorf("size must be a positive number like 10 or 42.5")
	}
	return strconv.FormatFloat(value, 'f', -1, 64), nil
}

func sizeValue(row SizeRow, unit string) string {
	switch unit {
	case "us":
		return row.US
	case "eu":
		return row.EU
	case "uk":
		return row.UK
	default:
		return row.CM
	}
}

func supportedSizes(table SizeTable, unit string) string {
	values := make([]string, 0, len(table.Rows))
	for _, row := range table.Rows {
		values = append(values, sizeValue(row, unit))
	}
	return strings.Join(values, ", ")
}

// Convert looks up size in the chosen table and returns the converted size.
// Sizes that are not listed in the table return an error listing supported sizes.
func Convert(gender, from, to, size string) (string, error) {
	table, err := tableFor(gender)
	if err != nil {
		return "", err
	}
	fromUnit, err := normalizeUnit(from)
	if err != nil {
		return "", err
	}
	toUnit, err := normalizeUnit(to)
	if err != nil {
		return "", err
	}
	normalized, err := normalizeSize(size)
	if err != nil {
		return "", err
	}

	for _, row := range table.Rows {
		current, _ := normalizeSize(sizeValue(row, fromUnit))
		if current == normalized {
			converted, _ := normalizeSize(sizeValue(row, toUnit))
			return converted, nil
		}
	}

	return "", fmt.Errorf(
		"unsupported %s %s size %s; supported sizes: %s",
		strings.ToUpper(fromUnit), table.Gender, normalized,
		supportedSizes(table, fromUnit),
	)
}

// ConvertAll finds the full table row for a size in the chosen table.
func ConvertAll(gender, from, size string) (SizeRow, error) {
	table, err := tableFor(gender)
	if err != nil {
		return SizeRow{}, err
	}
	fromUnit, err := normalizeUnit(from)
	if err != nil {
		return SizeRow{}, err
	}
	normalized, err := normalizeSize(size)
	if err != nil {
		return SizeRow{}, err
	}

	for _, row := range table.Rows {
		current, _ := normalizeSize(sizeValue(row, fromUnit))
		if current == normalized {
			return row, nil
		}
	}

	return SizeRow{}, fmt.Errorf(
		"unsupported %s %s size %s; supported sizes: %s",
		strings.ToUpper(fromUnit), table.Gender, normalized,
		supportedSizes(table, fromUnit),
	)
}

// NearestConvert finds the closest listed size in the source unit and converts
// it to the target unit. Ties prefer the smaller listed size.
func NearestConvert(gender, from, to, size string) (string, string, error) {
	table, err := tableFor(gender)
	if err != nil {
		return "", "", err
	}
	fromUnit, err := normalizeUnit(from)
	if err != nil {
		return "", "", err
	}
	toUnit, err := normalizeUnit(to)
	if err != nil {
		return "", "", err
	}
	normalized, err := normalizeSize(size)
	if err != nil {
		return "", "", err
	}
	input, err := strconv.ParseFloat(normalized, 64)
	if err != nil {
		return "", "", err
	}

	bestIndex := -1
	bestDiff := math.Inf(1)
	bestValue := ""
	for index, row := range table.Rows {
		current, _ := normalizeSize(sizeValue(row, fromUnit))
		value, _ := strconv.ParseFloat(current, 64)
		diff := math.Abs(value - input)
		if diff < bestDiff {
			bestDiff = diff
			bestIndex = index
			bestValue = current
		}
	}
	converted, _ := normalizeSize(sizeValue(table.Rows[bestIndex], toUnit))
	return bestValue, converted, nil
}

func printTable(w io.Writer, table SizeTable) {
	title := "Men's"
	if table.Gender == "women" {
		title = "Women's"
	}
	fmt.Fprintf(w, "%s size chart\n", title)
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "US\tEU\tUK\tCM")
	for _, row := range table.Rows {
		fmt.Fprintf(tw, "%s\t%s\t%s\t%s\n", row.US, row.EU, row.UK, row.CM)
	}
	tw.Flush()
}
