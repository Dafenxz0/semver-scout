package scout

import (
	"bytes"
	"strings"
	"testing"
)

func TestAnalyzeRecommendsMajorForBreakingChange(t *testing.T) {
	report := Analyze([]string{
		"feat: add JSON output",
		"fix: handle empty ranges",
		"refactor!: change report schema",
	})

	if report.Recommendation != BumpMajor {
		t.Fatalf("expected major, got %s", report.Recommendation)
	}
	if report.Commits[2].Category != CategoryBreaking {
		t.Fatalf("expected breaking category, got %s", report.Commits[2].Category)
	}
}

func TestAnalyzeRecommendsMinorForFeatures(t *testing.T) {
	report := Analyze([]string{
		"docs: update README",
		"feat(parser): support scoped commit types",
	})

	if report.Recommendation != BumpMinor {
		t.Fatalf("expected minor, got %s", report.Recommendation)
	}
	if report.Commits[1].Type != "feat" {
		t.Fatalf("expected feat type, got %q", report.Commits[1].Type)
	}
}

func TestAnalyzeRecommendsPatchForFixes(t *testing.T) {
	report := Analyze([]string{
		"chore: update metadata",
		"fix: avoid panic on empty input",
	})

	if report.Recommendation != BumpPatch {
		t.Fatalf("expected patch, got %s", report.Recommendation)
	}
}

func TestWriteTextGroupsCommits(t *testing.T) {
	report := Analyze([]string{
		"feat: add JSON output",
		"fix: handle empty ranges",
	})
	var buffer bytes.Buffer

	if err := report.WriteText(&buffer); err != nil {
		t.Fatal(err)
	}

	output := buffer.String()
	for _, want := range []string{"Recommendation: minor", "Features", "Fixes"} {
		if !strings.Contains(output, want) {
			t.Fatalf("expected output to contain %q, got:\n%s", want, output)
		}
	}
}
