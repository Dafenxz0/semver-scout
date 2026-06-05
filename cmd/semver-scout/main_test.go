package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestRunReadsSubjectsFromStdin(t *testing.T) {
	stdin := strings.NewReader("feat: add JSON output\nfix: avoid panic\n")
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	code := run(nil, stdin, &stdout, &stderr)

	if code != 0 {
		t.Fatalf("expected exit 0, got %d: %s", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "Recommendation: minor") {
		t.Fatalf("unexpected output:\n%s", stdout.String())
	}
}

func TestRunPrintsJSON(t *testing.T) {
	stdin := strings.NewReader("fix: avoid panic\n")
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	code := run([]string{"--json"}, stdin, &stdout, &stderr)

	if code != 0 {
		t.Fatalf("expected exit 0, got %d: %s", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), `"recommendation": "patch"`) {
		t.Fatalf("unexpected JSON:\n%s", stdout.String())
	}
}
