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

