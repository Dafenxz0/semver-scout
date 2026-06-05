package scout

import (
	"encoding/json"
	"fmt"
	"io"
	"sort"
	"strings"
)

type Bump string

const (
	BumpNone  Bump = "none"
	BumpPatch Bump = "patch"
	BumpMinor Bump = "minor"
	BumpMajor Bump = "major"
)

type Category string

const (
	CategoryBreaking    Category = "breaking"
	CategoryFeatures    Category = "features"
	CategoryFixes       Category = "fixes"
	CategoryMaintenance Category = "maintenance"
	CategoryOther       Category = "other"
)

type Commit struct {
	Subject  string   `json:"subject"`
	Type     string   `json:"type"`
	Category Category `json:"category"`
	Bump     Bump     `json:"bump"`
}

type Report struct {
	Recommendation Bump     `json:"recommendation"`
	Commits        []Commit `json:"commits"`
}

func Analyze(subjects []string) Report {
	commits := make([]Commit, 0, len(subjects))
	recommendation := BumpNone

	for _, subject := range subjects {
		subject = strings.TrimSpace(subject)
		if subject == "" {
			continue
		}

		commit := classify(subject)
		commits = append(commits, commit)
		recommendation = maxBump(recommendation, commit.Bump)
	}

	return Report{Recommendation: recommendation, Commits: commits}
}

func (r Report) WriteText(w io.Writer) error {
	if _, err := fmt.Fprintf(w, "Recommendation: %s\n", r.Recommendation); err != nil {
		return err
	}
	if len(r.Commits) == 0 {
		_, err := fmt.Fprintln(w, "\nNo commits found.")
		return err
	}

	for _, category := range orderedCategories(r.Commits) {
		if _, err := fmt.Fprintf(w, "\n%s\n", title(string(category))); err != nil {
			return err
		}
		for _, commit := range r.Commits {
			if commit.Category == category {
				if _, err := fmt.Fprintf(w, "- %s\n", commit.Subject); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

func (r Report) WriteJSON(w io.Writer) error {
	encoder := json.NewEncoder(w)
	encoder.SetIndent("", "  ")
	return encoder.Encode(r)
}

func classify(subject string) Commit {
	kind := commitType(subject)
	if isBreaking(subject, kind) {
		return Commit{Subject: subject, Type: kind, Category: CategoryBreaking, Bump: BumpMajor}
	}

	switch kind {
	case "feat":
		return Commit{Subject: subject, Type: kind, Category: CategoryFeatures, Bump: BumpMinor}
	case "fix":
		return Commit{Subject: subject, Type: kind, Category: CategoryFixes, Bump: BumpPatch}
	case "build", "chore", "ci", "docs", "refactor", "style", "test":
		return Commit{Subject: subject, Type: kind, Category: CategoryMaintenance, Bump: BumpNone}
	default:
		return Commit{Subject: subject, Type: kind, Category: CategoryOther, Bump: BumpNone}
	}
}

func commitType(subject string) string {
	beforeColon, _, found := strings.Cut(subject, ":")
	if !found {
		return ""
	}
	beforeColon = strings.TrimSuffix(beforeColon, "!")
	if scopeIndex := strings.Index(beforeColon, "("); scopeIndex >= 0 {
		return beforeColon[:scopeIndex]
	}
	return beforeColon
}

func isBreaking(subject string, kind string) bool {
	upper := strings.ToUpper(subject)
	if strings.Contains(upper, "BREAKING CHANGE") {
		return true
	}
	if strings.Contains(subject, "!:") {
		return true
	}
	return strings.HasSuffix(kind, "!")
}

func maxBump(left Bump, right Bump) Bump {
	rank := map[Bump]int{
		BumpNone:  0,
		BumpPatch: 1,
		BumpMinor: 2,
		BumpMajor: 3,
	}
	if rank[right] > rank[left] {
		return right
	}
	return left
}

func orderedCategories(commits []Commit) []Category {
	seen := map[Category]bool{}
	for _, commit := range commits {
		seen[commit.Category] = true
	}

	order := []Category{
		CategoryBreaking,
		CategoryFeatures,
		CategoryFixes,
		CategoryMaintenance,
		CategoryOther,
	}
	categories := make([]Category, 0, len(seen))
	for _, category := range order {
		if seen[category] {
			categories = append(categories, category)
			delete(seen, category)
		}
	}
	for category := range seen {
		categories = append(categories, category)
	}
	sort.Slice(categories, func(i, j int) bool {
		return categories[i] < categories[j]
	})
	return categories
}

func title(value string) string {
	if value == "" {
		return value
	}
	return strings.ToUpper(value[:1]) + value[1:]
}
