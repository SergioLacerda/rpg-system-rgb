package app

import (
	"github.com/SergioLacerda/rpg-system-rgb/internal/components/bundles"
	"github.com/SergioLacerda/rpg-system-rgb/internal/components/tooling"
)

// ValidateDocs runs every semantic-documentation validator against repoRoot.
func ValidateDocs(repoRoot string) error {
	return tooling.Validate(repoRoot)
}

// GenerateProjections regenerates the derived generated/**.json projection
// artifacts under repoRoot.
func GenerateProjections(repoRoot string) error {
	return tooling.GenerateDefault(repoRoot)
}

// BuildBundle writes the machine-consumable bundle
// (generated/bundle/rgb.bundle.json) for repoRoot.
func BuildBundle(repoRoot string) error {
	return bundles.Write(repoRoot)
}
