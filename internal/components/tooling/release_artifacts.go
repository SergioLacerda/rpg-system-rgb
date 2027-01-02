package tooling

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/SergioLacerda/rpg-system-rgb/internal/components"
)

const releaseArtifactSchema = "rgb-system-release-artifacts/0.1"

// minPDFBytes is the size under which a release PDF is treated as broken.
const minPDFBytes = 1000

var premiumPDFFontFamilies = []string{
	"JetBrains-Mono",
	"Source-Serif-4",
	"Space-Grotesk",
}

// ReleaseArtifactPaths identifies the PDF artifacts and metadata files used by
// the public release surface.
type ReleaseArtifactPaths struct {
	PublicDir string
	Basename  string
	Version   string
	Manifest  string
	Checksums string
}

type releaseArtifactManifest struct {
	Artifacts []components.ReleaseArtifact `json:"artifacts"`
	Basename  string                       `json:"basename"`
	Schema    string                       `json:"schema"`
	Version   string                       `json:"version"`
}

// WriteReleaseArtifactManifest writes the JSON release manifest, SHA256SUMS,
// and per-version .sha256 files for the expected public PDF artifacts.
func WriteReleaseArtifactManifest(paths ReleaseArtifactPaths) error {
	if err := validateReleasePaths(paths); err != nil {
		return err
	}
	if err := os.MkdirAll(paths.PublicDir, 0o750); err != nil {
		return err
	}
	manifest, checksumLines, err := buildReleaseArtifactManifest(paths)
	if err != nil {
		return err
	}
	return components.WriteReleaseMetadata(paths.Manifest, paths.Checksums, manifest, checksumLines)
}

func buildReleaseArtifactManifest(paths ReleaseArtifactPaths) (releaseArtifactManifest, string, error) {
	manifest := releaseArtifactManifest{
		Artifacts: make([]components.ReleaseArtifact, 0, len(expectedReleaseArtifactFiles(paths.Basename, paths.Version))),
		Basename:  paths.Basename,
		Schema:    releaseArtifactSchema,
		Version:   paths.Version,
	}
	var checksumLines strings.Builder
	for _, name := range expectedReleaseArtifactFiles(paths.Basename, paths.Version) {
		artifact, line, err := components.DescribeReleaseArtifact(paths.PublicDir, name)
		if err != nil {
			return releaseArtifactManifest{}, "", err
		}
		manifest.Artifacts = append(manifest.Artifacts, artifact)
		checksumLines.WriteString(line)
		if err := writeVersionChecksum(paths.PublicDir, name, paths.Version, line); err != nil {
			return releaseArtifactManifest{}, "", err
		}
	}
	return manifest, checksumLines.String(), nil
}

func writeVersionChecksum(publicDir, name, version, line string) error {
	if !strings.Contains(name, "-"+version+"-") {
		return nil
	}
	return os.WriteFile(filepath.Join(publicDir, name+".sha256"), []byte(line), 0o644) //nolint:gosec // G306: checksum files are public release metadata.
}

// CheckReleaseArtifacts validates the expected public PDF files, manifest,
// checksums, TOC links, and rasterized pages through Go-owned checks.
func CheckReleaseArtifacts(paths ReleaseArtifactPaths) error {
	return checkReleaseArtifactsWithInspector(paths, defaultPDFInspector())
}

func checkReleaseArtifactsWithInspector(paths ReleaseArtifactPaths, inspector pdfInspector) error {
	if err := validateReleasePaths(paths); err != nil {
		return err
	}
	if err := inspector.validateRequiredTools(); err != nil {
		return err
	}
	if err := validateReleaseArtifactMetadata(paths, inspector); err != nil {
		return err
	}
	return validateReleaseArtifactEditorialWithInspector(paths, inspector)
}

func validateReleaseArtifactMetadata(paths ReleaseArtifactPaths, inspector pdfInspector) error {
	for _, locale := range []string{"en", "pt-br"} {
		if err := validateLocaleReleaseArtifacts(paths, locale, inspector); err != nil {
			return err
		}
	}
	if err := validateManifest(paths); err != nil {
		return err
	}
	return components.VerifyChecksumFile(paths.Checksums, paths.PublicDir)
}

func validateLocaleReleaseArtifacts(paths ReleaseArtifactPaths, locale string, inspector pdfInspector) error {
	for _, channel := range []string{"latest", paths.Version} {
		pdf := filepath.Join(paths.PublicDir, fmt.Sprintf("%s-%s-%s.pdf", paths.Basename, channel, locale))
		if err := validatePDFArtifact(pdf, inspector); err != nil {
			return err
		}
	}
	latest := filepath.Join(paths.PublicDir, fmt.Sprintf("%s-latest-%s.pdf", paths.Basename, locale))
	versioned := filepath.Join(paths.PublicDir, fmt.Sprintf("%s-%s-%s.pdf", paths.Basename, paths.Version, locale))
	if err := validateEqualFiles(latest, versioned, locale); err != nil {
		return err
	}
	checksum := filepath.Join(paths.PublicDir, fmt.Sprintf("%s-%s-%s.pdf.sha256", paths.Basename, paths.Version, locale))
	return components.VerifyChecksumFile(checksum, paths.PublicDir)
}

func validateReleasePaths(paths ReleaseArtifactPaths) error {
	if paths.PublicDir == "" || paths.Basename == "" || paths.Version == "" || paths.Manifest == "" || paths.Checksums == "" {
		return errors.New("public-dir, basename, version, manifest, and checksums are required")
	}
	return nil
}

func expectedReleaseArtifactFiles(basename, version string) []string {
	return components.ExpectedPDFFiles(basename, version)
}

func validatePDFArtifact(pdf string, inspector pdfInspector) error {
	if err := validatePDFHeader(pdf); err != nil {
		return err
	}
	output, err := inspector.run("pdfinfo", pdf)
	if err != nil {
		return err
	}
	if err := validatePDFMetadata(pdf, output); err != nil {
		return err
	}
	fonts, err := inspector.run("pdffonts", pdf)
	if err != nil {
		return err
	}
	if err := validatePDFFonts(pdf, fonts); err != nil {
		return err
	}
	return validatePDFPageCount(pdf, output)
}

func validatePDFHeader(pdf string) error {
	info, err := os.Stat(pdf)
	if err != nil {
		return fmt.Errorf("::error::missing %s", pdf)
	}
	if info.Size() < minPDFBytes {
		return fmt.Errorf("::error::%s is suspiciously small (%d bytes)", pdf, info.Size())
	}
	content, err := os.ReadFile(pdf) //nolint:gosec // G304: release artifact path is provided by the Make target.
	if err != nil {
		return err
	}
	if !components.HasPDFHeader(content) {
		return fmt.Errorf("::error::%s does not start with a PDF header", pdf)
	}
	return nil
}

func validatePDFMetadata(pdf string, output []byte) error {
	for _, field := range []string{"Title:", "Subject:", "Producer:", "Metadata Stream: yes", "Tagged:          yes"} {
		if !regexp.MustCompile(`(?m)^` + regexp.QuoteMeta(field)).Match(output) {
			name := strings.TrimSuffix(strings.ToLower(field), ":")
			return fmt.Errorf("::error::%s is missing PDF %s metadata", pdf, name)
		}
	}
	return nil
}

func validatePDFPageCount(pdf string, output []byte) error {
	pages, err := parsePDFPages(output)
	if err != nil {
		return err
	}
	if pages < 3 {
		return fmt.Errorf("::error::%s has too few pages (%d)", pdf, pages)
	}
	return nil
}

func validatePDFFonts(pdf string, output []byte) error {
	fontReport := string(output)
	for _, family := range premiumPDFFontFamilies {
		if !strings.Contains(fontReport, family) {
			return fmt.Errorf("::error::%s is missing premium PDF font family %s", pdf, family)
		}
	}
	return nil
}

func validateEqualFiles(latest, versioned, locale string) error {
	left, err := os.ReadFile(latest) //nolint:gosec // G304: release artifact path is provided by the Make target.
	if err != nil {
		return err
	}
	right, err := os.ReadFile(versioned) //nolint:gosec // G304: release artifact path is provided by the Make target.
	if err != nil {
		return err
	}
	if !bytes.Equal(left, right) {
		return fmt.Errorf("::error::latest and versioned PDFs differ for %s", locale)
	}
	return nil
}

func validateManifest(paths ReleaseArtifactPaths) error {
	var manifest releaseArtifactManifest
	if err := components.ReadJSON(paths.Manifest, &manifest); err != nil {
		return err
	}
	if err := validateManifestHeader(manifest, paths); err != nil {
		return err
	}
	return components.VerifyReleaseArtifacts(paths.PublicDir, expectedReleaseArtifactFiles(paths.Basename, paths.Version), manifest.Artifacts, minPDFBytes)
}

func validateManifestHeader(manifest releaseArtifactManifest, paths ReleaseArtifactPaths) error {
	if manifest.Schema != releaseArtifactSchema {
		return fmt.Errorf("manifest has unexpected schema %s", manifest.Schema)
	}
	if manifest.Basename != paths.Basename {
		return fmt.Errorf("manifest basename mismatch: %s", manifest.Basename)
	}
	if manifest.Version != paths.Version {
		return fmt.Errorf("manifest version mismatch: %s", manifest.Version)
	}
	return nil
}
