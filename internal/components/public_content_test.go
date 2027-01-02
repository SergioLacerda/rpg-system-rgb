package components

import (
	"strings"
	"testing"
)

func TestSanitizePublicMarkdownStripsEngineeringSectionsAndADRLines(t *testing.T) {
	input := strings.Join([]string{
		"# Rules",
		"Public rule text.",
		"### Architecture Decisions",
		"Internal rationale.",
		"## Gameplay",
		"See docs/adr/adr-001.md for history.",
		"Also check ADRs before editing.",
		"Keep this line.",
	}, "\n")

	got := SanitizePublicMarkdown(input)
	for _, forbidden := range []string{"Architecture Decisions", "Internal rationale", "docs/adr/", "ADRs"} {
		if strings.Contains(got, forbidden) {
			t.Fatalf("expected %q to be stripped, got:\n%s", forbidden, got)
		}
	}
	for _, kept := range []string{"# Rules", "Public rule text.", "## Gameplay", "Keep this line."} {
		if !strings.Contains(got, kept) {
			t.Fatalf("expected %q to be preserved, got:\n%s", kept, got)
		}
	}
}

func TestContainsPublicEngineeringReferenceAndHeading(t *testing.T) {
	if !ContainsPublicEngineeringReference("See Relationship to Prior ADRs") {
		t.Fatal("expected engineering marker to be detected")
	}
	if ContainsPublicEngineeringReference("Standard tactical combat rule") {
		t.Fatal("unexpected engineering marker match")
	}
	if !IsPublicEngineeringHeading("## Decisões de Arquitetura") {
		t.Fatal("expected Portuguese engineering heading to match")
	}
	if IsPublicEngineeringHeading("## Combat Actions") {
		t.Fatal("unexpected engineering heading match")
	}
}
