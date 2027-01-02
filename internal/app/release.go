package app

import (
	"fmt"
	"path/filepath"

	"github.com/SergioLacerda/rpg-system-rgb/internal/components/publication"
	"github.com/SergioLacerda/rpg-system-rgb/internal/components/tooling"
)

// PDFReleaseConfig unifies paths and defaults for end-to-end PDF release
// publication and verification.
type PDFReleaseConfig struct {
	PublicDir string
	Basename  string
	Version   string
	SourceEN  string
	SourcePT  string
}

// DefaultPDFReleaseConfig returns the standard repository PDF release paths.
func DefaultPDFReleaseConfig() PDFReleaseConfig {
	return PDFReleaseConfig{
		PublicDir: "generated/downloads",
		Basename:  "rgb-system-core-v2",
		Version:   "v2.0",
	}
}

func (c PDFReleaseConfig) artifactPaths() tooling.ReleaseArtifactPaths {
	return tooling.ReleaseArtifactPaths{
		PublicDir: c.PublicDir,
		Basename:  c.Basename,
		Version:   c.Version,
		Manifest:  filepath.Join(c.PublicDir, fmt.Sprintf("%s-release-manifest.json", c.Basename)),
		Checksums: filepath.Join(c.PublicDir, "SHA256SUMS"),
	}
}

// PublishPDFRelease publishes curated PDFs and writes the release manifest
// and checksums.
func PublishPDFRelease(cfg PDFReleaseConfig) error {
	if err := publication.PublishPDFs(publication.PDFOptions{
		PublicDir: cfg.PublicDir,
		Basename:  cfg.Basename,
		Version:   cfg.Version,
		SourceEN:  cfg.SourceEN,
		SourcePT:  cfg.SourcePT,
	}); err != nil {
		return err
	}
	return tooling.WriteReleaseArtifactManifest(cfg.artifactPaths())
}

// VerifyPDFRelease runs the release artifact editorial checks.
func VerifyPDFRelease(cfg PDFReleaseConfig) error {
	return tooling.CheckReleaseArtifacts(cfg.artifactPaths())
}
