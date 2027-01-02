package components

import (
	"regexp"
	"strings"
)

var publicEngineeringHeadingRE = regexp.MustCompile(`(?i)^(#{1,6}\s*)?(architecture decisions|decis(?:õ|o)es de arquitetura|relationship to prior adrs)\s*$`)

var publicEngineeringMarkers = []string{
	"docs/adr/",
	"../adr/",
	"../../adr/",
	"/adr/",
	"adr-",
	"adrs",
	"architecture decisions",
	"decisões de arquitetura",
	"decisoes de arquitetura",
	"relationship to prior adrs",
}

// ContainsPublicEngineeringReference reports whether text references internal
// ADR or engineering-only markers that must not leak into public surfaces.
func ContainsPublicEngineeringReference(text string) bool {
	lower := strings.ToLower(text)
	for _, marker := range publicEngineeringMarkers {
		if strings.Contains(lower, marker) {
			return true
		}
	}
	return false
}

// ContainsADRReference reports whether text contains an ADR path or marker.
func ContainsADRReference(text string) bool {
	lower := strings.ToLower(text)
	return strings.Contains(lower, "docs/adr/") ||
		strings.Contains(lower, "../adr/") ||
		strings.Contains(lower, "../../adr/") ||
		strings.Contains(lower, "/adr/") ||
		strings.Contains(lower, "adr-") ||
		strings.Contains(lower, "adrs")
}

// IsPublicEngineeringHeading reports whether a trimmed line introduces an
// engineering-only section.
func IsPublicEngineeringHeading(line string) bool {
	return publicEngineeringHeadingRE.MatchString(strings.TrimSpace(line))
}

// SanitizePublicMarkdown removes engineering-only heading sections and lines
// referencing ADRs from public Markdown/text content.
func SanitizePublicMarkdown(content string) string {
	var out []string
	skipSection := false
	for _, raw := range strings.Split(content, "\n") {
		line := strings.TrimSpace(raw)
		if strings.HasPrefix(line, "#") {
			skipSection = publicEngineeringHeadingRE.MatchString(line)
		}
		if skipSection || ContainsADRReference(line) {
			continue
		}
		out = append(out, raw)
	}
	return strings.TrimRight(strings.Join(out, "\n"), "\n") + "\n"
}
