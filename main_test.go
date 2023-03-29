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
