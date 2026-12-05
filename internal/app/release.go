package app

import (
	"fmt"
	"path/filepath"

	"github.com/SergioLacerda/rpg-system-rgb/internal/components/publication"
	"github.com/SergioLacerda/rpg-system-rgb/internal/components/tooling"
)

// ReleaseArtifactPaths identifies the public PDF artifact metadata files.
type ReleaseArtifactPaths = tooling.ReleaseArtifactPaths

// SupplyChainPaths identifies the public PDF supply-chain metadata files.
type SupplyChainPaths = tooling.SupplyChainPaths

// PDFReleaseConfig unifies paths and defaults for end-to-end PDF release
// publication and verification.
type PDFReleaseConfig struct {
	PublicDir     string
	Basename      string
	Version       string
	SourceEN      string
	SourcePT      string
	KitPinFile    string
	PrintManifest string
}

// DefaultPDFReleaseConfig returns the standard repository PDF release paths.
func DefaultPDFReleaseConfig() PDFReleaseConfig {
	return PDFReleaseConfig{
		PublicDir:     "generated/downloads",
		Basename:      "rgb-system-core-v2",
		Version:       "v2.0",
		KitPinFile:    "tools/illusionist-kit.env",
		PrintManifest: "tools/pdfbuild/out/print.json",
	}
}

func (c PDFReleaseConfig) artifactPaths() ReleaseArtifactPaths {
	return ReleaseArtifactPaths{
		PublicDir: c.PublicDir,
		Basename:  c.Basename,
		Version:   c.Version,
		Manifest:  filepath.Join(c.PublicDir, fmt.Sprintf("%s-release-manifest.json", c.Basename)),
		Checksums: filepath.Join(c.PublicDir, "SHA256SUMS"),
	}
}

func (c PDFReleaseConfig) supplyChainPaths() SupplyChainPaths {
	ap := c.artifactPaths()
	return SupplyChainPaths{
		PublicDir:     ap.PublicDir,
		Basename:      ap.Basename,
		Version:       ap.Version,
		Manifest:      ap.Manifest,
		Checksums:     ap.Checksums,
		SBOM:          filepath.Join(ap.PublicDir, fmt.Sprintf("%s-%s-sbom.spdx.json", ap.Basename, ap.Version)),
		Provenance:    filepath.Join(ap.PublicDir, fmt.Sprintf("%s-%s-provenance.json", ap.Basename, ap.Version)),
		KitPinFile:    c.KitPinFile,
		PrintManifest: c.PrintManifest,
	}
}

// PublishPDFRelease publishes curated PDFs and writes the release manifest,
// checksums, SPDX-2.3 SBOM, and provenance JSON in one cohesive flow.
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
	if err := tooling.WriteReleaseArtifactManifest(cfg.artifactPaths()); err != nil {
		return err
	}
	return tooling.WriteReleaseSupplyChain(cfg.supplyChainPaths())
}

// VerifyPDFRelease runs both release artifact editorial checks and SBOM/provenance
// supply-chain verification in one cohesive flow.
func VerifyPDFRelease(cfg PDFReleaseConfig) error {
	if err := tooling.CheckReleaseArtifacts(cfg.artifactPaths()); err != nil {
		return err
	}
	return tooling.CheckReleaseSupplyChain(cfg.supplyChainPaths())
}

// WriteReleaseArtifactManifest writes the PDF release manifest and checksums.
func WriteReleaseArtifactManifest(paths ReleaseArtifactPaths) error {
	return tooling.WriteReleaseArtifactManifest(paths)
}

// CheckReleaseArtifacts validates published PDF release artifacts.
func CheckReleaseArtifacts(paths ReleaseArtifactPaths) error {
	return tooling.CheckReleaseArtifacts(paths)
}

// WriteReleaseSupplyChain writes the SPDX-2.3 SBOM and release provenance JSON.
func WriteReleaseSupplyChain(paths SupplyChainPaths) error {
	return tooling.WriteReleaseSupplyChain(paths)
}

// CheckReleaseSupplyChain validates SBOM digests and release provenance metadata.
func CheckReleaseSupplyChain(paths SupplyChainPaths) error {
	return tooling.CheckReleaseSupplyChain(paths)
}
