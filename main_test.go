package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func runCommand(args ...string) (string, error) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	err := run(args, &stdout, &stderr)
	return stdout.String(), err
}

func TestRunPrintsConversion(t *testing.T) {
	out, err := runCommand("--from", "us", "--to", "eu", "--size", "10")
	if err != nil {
		t.Fatalf("run returned error: %v", err)
	}
	if out != "US men 10 -> EU 44\n" {
		t.Fatalf("output = %q, want %q", out, "US men 10 -> EU 44\n")
	}
}

func TestRunWomenHalfSize(t *testing.T) {
	out, err := runCommand("--from", "uk", "--to", "us", "--size", "5.5", "--gender", "women")
	if err != nil {
		t.Fatalf("run returned error: %v", err)
	}
	if out != "UK women 5.5 -> US 8\n" {
		t.Fatalf("output = %q, want %q", out, "UK women 5.5 -> US 8\n")
	}
}

func TestRunUnsupportedSize(t *testing.T) {
	out, err := runCommand("--from", "us", "--to", "eu", "--size", "13.5")
	if err == nil {
		t.Fatal("run succeeded for unsupported size, want error")
	}
	if out != "" {
		t.Fatalf("output = %q, want empty", out)
	}
	if !strings.Contains(err.Error(), "unsupported US men size 13.5") {
		t.Fatalf("error = %q, want unsupported size message", err.Error())
	}
}

func TestRunAllUnits(t *testing.T) {
	out, err := runCommand("--from", "us", "--size", "10", "--all")
	if err != nil {
		t.Fatalf("run returned error: %v", err)
	}
	want := "US men 10 -> EU 44, UK 9, CM 28\n"
	if out != want {
		t.Fatalf("output = %q, want %q", out, want)
	}

	out, err = runCommand("--from", "uk", "--size", "5.5", "--gender", "women", "--all")
	if err != nil {
		t.Fatalf("women --all error: %v", err)
	}
	want = "UK women 5.5 -> US 8, EU 39, CM 25\n"
	if out != want {
		t.Fatalf("output = %q, want %q", out, want)
	}
}

func TestRunAllNeedsFromAndSize(t *testing.T) {
	_, err := runCommand("--from", "us", "--all")
	if err == nil || !strings.Contains(err.Error(), "--all needs --from and --size") {
		t.Fatalf("error = %v", err)
	}
	_, err = runCommand("--from", "us", "--size", "13.5", "--all")
	if err == nil || !strings.Contains(err.Error(), "unsupported US men size 13.5") {
		t.Fatalf("error = %v", err)
	}
}

func TestRunTable(t *testing.T) {
	out, err := runCommand("--table", "--gender", "women")
	if err != nil {
		t.Fatalf("table error: %v", err)
	}
	for _, part := range []string{"Women's size chart", "US", "EU", "UK", "CM", "35.5", "44.5"} {
		if !strings.Contains(out, part) {
			t.Fatalf("table output missing %q:\n%s", part, out)
		}
	}
	if lines := strings.Count(out, "\n"); lines != 17 {
		t.Fatalf("table has %d lines, want 17", lines)
	}
}

func TestRunTableRejectsExtraFlags(t *testing.T) {
	_, err := runCommand("--table", "--from", "us")
	if err == nil || !strings.Contains(err.Error(), "--table does not use") {
		t.Fatalf("error = %v", err)
	}
	_, err = runCommand("--table", "--gender", "kids")
	if err == nil || !strings.Contains(err.Error(), "unsupported gender") {
		t.Fatalf("error = %v", err)
	}
}

func TestRunMissingFlags(t *testing.T) {
	_, err := runCommand("--from", "us", "--size", "10")
	if err == nil || !strings.Contains(err.Error(), "required") {
		t.Fatalf("error = %v, want required flag error", err)
	}
}

func TestRunUnexpectedArgument(t *testing.T) {
	_, err := runCommand("--from", "us", "--to", "eu", "--size", "10", "extra")
	if err == nil || !strings.Contains(err.Error(), "unexpected argument") {
		t.Fatalf("error = %v, want unexpected argument error", err)
	}
}

func TestRunNearestSize(t *testing.T) {
	out, err := runCommand("--from", "us", "--to", "eu", "--size", "10.3", "--nearest")
	if err != nil {
		t.Fatalf("run error: %v", err)
	}
	want := "US men 10.3 -> nearest US 10.5 -> EU 44.5\n"
	if out != want {
		t.Fatalf("output = %q, want %q", out, want)
	}
}

func TestRunNearestSizeJSON(t *testing.T) {
	out, err := runCommand(
		"--from", "us", "--to", "eu", "--size", "10.3", "--nearest", "--json",
	)
	if err != nil {
		t.Fatalf("run error: %v", err)
	}
	var result conversionJSON
	if err := json.Unmarshal([]byte(out), &result); err != nil {
		t.Fatalf("invalid JSON: %v\n%s", err, out)
	}
	if result.Matched != "10.5" || result.Converted != "44.5" || result.Size != "10.3" {
		t.Fatalf("result = %+v", result)
	}
}

func TestRunNearestRejectsAllAndTable(t *testing.T) {
	for _, args := range [][]string{
		{"--from", "us", "--size", "10", "--all", "--nearest"},
		{"--table", "--nearest"},
	} {
		_, err := runCommand(args...)
		if err == nil || !strings.Contains(err.Error(), "--nearest cannot be used") {
			t.Fatalf("args %v error = %v", args, err)
		}
	}
}

func TestRunJSONConversion(t *testing.T) {
	out, err := runCommand("--from", "US", "--to", "EU", "--size", "10.0", "--json")
	if err != nil {
		t.Fatalf("run error: %v", err)
	}
	var result conversionJSON
	if err := json.Unmarshal([]byte(out), &result); err != nil {
		t.Fatalf("invalid JSON: %v\n%s", err, out)
	}
	want := conversionJSON{From: "us", To: "eu", Gender: "men", Size: "10", Converted: "44"}
	if result != want {
		t.Fatalf("result = %+v, want %+v", result, want)
	}
	if !strings.HasSuffix(out, "\n") {
		t.Fatalf("JSON output should end with newline: %q", out)
	}
}

func TestRunJSONAllUnits(t *testing.T) {
	out, err := runCommand(
		"--from", "us", "--size", "10", "--all", "--gender", "women", "--json",
	)
	if err != nil {
		t.Fatalf("run error: %v", err)
	}
	var result allConversionJSON
	if err := json.Unmarshal([]byte(out), &result); err != nil {
		t.Fatalf("invalid JSON: %v\n%s", err, out)
	}
	if result.From != "us" || result.Gender != "women" || result.Size != "10" {
		t.Fatalf("unexpected metadata: %+v", result)
	}
	if len(result.Conversions) != 3 ||
		result.Conversions["eu"] != "42" ||
		result.Conversions["uk"] != "7.5" ||
		result.Conversions["cm"] != "27" {
		t.Fatalf("conversions = %+v", result.Conversions)
	}
	if _, ok := result.Conversions["us"]; ok {
		t.Fatalf("source unit should not be in conversions: %+v", result.Conversions)
	}
}

func TestRunJSONTable(t *testing.T) {
	out, err := runCommand("--table", "--gender", "men", "--json")
	if err != nil {
		t.Fatalf("run error: %v", err)
	}
	var result tableJSON
	if err := json.Unmarshal([]byte(out), &result); err != nil {
		t.Fatalf("invalid JSON: %v\n%s", err, out)
	}
	if result.Gender != "men" || len(result.Rows) != 17 {
		t.Fatalf("table = %+v", result)
	}
	first := result.Rows[0]
	if first.US != "6" || first.EU != "38.5" || first.UK != "5" || first.CM != "24" {
		t.Fatalf("first row = %+v", first)
	}
}
