package main

import (
	"bytes"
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
