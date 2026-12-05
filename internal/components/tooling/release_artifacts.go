package tooling

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

const releaseArtifactSchema = "rgb-system-release-artifacts/0.1"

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
	Artifacts []releaseArtifact `json:"artifacts"`
	Basename  string            `json:"basename"`
	Schema    string            `json:"schema"`
	Version   string            `json:"version"`
}

type releaseArtifact struct {
	Bytes  int64  `json:"bytes"`
	File   string `json:"file"`
	Path   string `json:"path"`
	SHA256 string `json:"sha256"`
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
	return writeReleaseArtifactMetadata(paths, manifest, checksumLines)
}

func buildReleaseArtifactManifest(paths ReleaseArtifactPaths) (releaseArtifactManifest, string, error) {
	manifest := releaseArtifactManifest{
		Artifacts: make([]releaseArtifact, 0, len(expectedReleaseArtifactFiles(paths.Basename, paths.Version))),
		Basename:  paths.Basename,
		Schema:    releaseArtifactSchema,
		Version:   paths.Version,
	}
	var checksumLines strings.Builder
	for _, name := range expectedReleaseArtifactFiles(paths.Basename, paths.Version) {
		artifact, line, err := releaseArtifactMetadata(paths.PublicDir, name)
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

func writeReleaseArtifactMetadata(paths ReleaseArtifactPaths, manifest releaseArtifactManifest, checksumLines string) error {
	raw, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		return err
	}
	raw = append(raw, '\n')
	if err := os.WriteFile(paths.Manifest, raw, 0o644); err != nil { //nolint:gosec // G306: manifest is public release metadata.
		return err
	}
	return os.WriteFile(paths.Checksums, []byte(checksumLines), 0o644) //nolint:gosec // G306: checksums are public release metadata.
}

func releaseArtifactMetadata(publicDir, name string) (releaseArtifact, string, error) {
	path := filepath.Join(publicDir, name)
	content, err := os.ReadFile(path) //nolint:gosec // G304: release artifact path is provided by the Make target.
	if err != nil {
		return releaseArtifact{}, "", fmt.Errorf("missing artifact: %s", path)
	}
	digest := sha256.Sum256(content)
	sha := hex.EncodeToString(digest[:])
	artifact := releaseArtifact{
		Bytes:  int64(len(content)),
		File:   name,
		Path:   "/downloads/" + name,
		SHA256: sha,
	}
	return artifact, fmt.Sprintf("%s  %s\n", sha, name), nil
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
	if err := validateReleasePaths(paths); err != nil {
		return err
	}
	if err := validateRequiredPDFTools(); err != nil {
		return err
	}
	if err := validateReleaseArtifactMetadata(paths); err != nil {
		return err
	}
	return validateReleaseArtifactEditorial(paths)
}

func validateReleaseArtifactMetadata(paths ReleaseArtifactPaths) error {
	for _, locale := range []string{"en", "pt-br"} {
		if err := validateLocaleReleaseArtifacts(paths, locale); err != nil {
			return err
		}
	}
	if err := validateManifest(paths); err != nil {
		return err
	}
	return validateChecksumFile(paths.Checksums, paths.PublicDir)
}

func validateLocaleReleaseArtifacts(paths ReleaseArtifactPaths, locale string) error {
	for _, channel := range []string{"latest", paths.Version} {
		pdf := filepath.Join(paths.PublicDir, fmt.Sprintf("%s-%s-%s.pdf", paths.Basename, channel, locale))
		if err := validatePDFArtifact(pdf); err != nil {
			return err
		}
	}
	latest := filepath.Join(paths.PublicDir, fmt.Sprintf("%s-latest-%s.pdf", paths.Basename, locale))
	versioned := filepath.Join(paths.PublicDir, fmt.Sprintf("%s-%s-%s.pdf", paths.Basename, paths.Version, locale))
	if err := validateEqualFiles(latest, versioned, locale); err != nil {
		return err
	}
	checksum := filepath.Join(paths.PublicDir, fmt.Sprintf("%s-%s-%s.pdf.sha256", paths.Basename, paths.Version, locale))
	return validateChecksumFile(checksum, paths.PublicDir)
}

func validateReleasePaths(paths ReleaseArtifactPaths) error {
	if paths.PublicDir == "" || paths.Basename == "" || paths.Version == "" || paths.Manifest == "" || paths.Checksums == "" {
		return errors.New("public-dir, basename, version, manifest, and checksums are required")
	}
	return nil
}

func expectedReleaseArtifactFiles(basename, version string) []string {
	return []string{
		fmt.Sprintf("%s-latest-en.pdf", basename),
		fmt.Sprintf("%s-%s-en.pdf", basename, version),
		fmt.Sprintf("%s-latest-pt-br.pdf", basename),
		fmt.Sprintf("%s-%s-pt-br.pdf", basename, version),
	}
}

func validatePDFArtifact(pdf string) error {
	if err := validatePDFHeader(pdf); err != nil {
		return err
	}
	output, err := runCommand("pdfinfo", pdf)
	if err != nil {
		return err
	}
	if err := validatePDFMetadata(pdf, output); err != nil {
		return err
	}
	fonts, err := runCommand("pdffonts", pdf)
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
	if info.Size() < 1000 {
		return fmt.Errorf("::error::%s is suspiciously small (%d bytes)", pdf, info.Size())
	}
	content, err := os.ReadFile(pdf) //nolint:gosec // G304: release artifact path is provided by the Make target.
	if err != nil {
		return err
	}
	if len(content) < 5 || string(content[:5]) != "%PDF-" {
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
	if err := readGeneratedJSON(paths.Manifest, &manifest); err != nil {
		return err
	}
	if err := validateManifestHeader(manifest, paths); err != nil {
		return err
	}

	expected := stringSet(expectedReleaseArtifactFiles(paths.Basename, paths.Version))
	actual := map[string]releaseArtifact{}
	for _, artifact := range manifest.Artifacts {
		actual[artifact.File] = artifact
	}
	for name := range expected {
		artifact, ok := actual[name]
		if !ok {
			return fmt.Errorf("manifest missing artifacts: %s", name)
		}
		if err := validateManifestArtifact(paths.PublicDir, name, artifact); err != nil {
			return err
		}
	}
	return nil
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

func validateManifestArtifact(publicDir, name string, artifact releaseArtifact) error {
	if artifact.SHA256 == "" || artifact.Bytes < 1000 {
		return fmt.Errorf("invalid artifact metadata: %s", name)
	}
	content, err := os.ReadFile(filepath.Join(publicDir, name)) //nolint:gosec // G304: release artifact path is provided by the Make target.
	if err != nil {
		return err
	}
	digest := sha256.Sum256(content)
	if hex.EncodeToString(digest[:]) != artifact.SHA256 {
		return fmt.Errorf("manifest checksum mismatch: %s", name)
	}
	if int64(len(content)) != artifact.Bytes {
		return fmt.Errorf("manifest byte count mismatch: %s", name)
	}
	return nil
}

func validateChecksumFile(checksumFile, baseDir string) error {
	content, err := os.ReadFile(checksumFile) //nolint:gosec // G304: checksum path is provided by the Make target.
	if err != nil {
		return fmt.Errorf("::error::missing checksum file: %s", checksumFile)
	}
	lines := strings.Split(strings.TrimSpace(string(content)), "\n")
	if len(lines) == 0 || lines[0] == "" {
		return fmt.Errorf("::error::empty checksum file: %s", checksumFile)
	}
	for _, line := range lines {
		if err := validateChecksumLine(checksumFile, baseDir, line); err != nil {
			return err
		}
	}
	return nil
}

func validateChecksumLine(checksumFile, baseDir, line string) error {
	parts := strings.Fields(line)
	if len(parts) != 2 {
		return fmt.Errorf("invalid checksum line in %s: %q", checksumFile, line)
	}
	path := filepath.Join(baseDir, parts[1])
	raw, err := os.ReadFile(path) //nolint:gosec // G304: checksum target is release metadata controlled by Make.
	if err != nil {
		return err
	}
	digest := sha256.Sum256(raw)
	if hex.EncodeToString(digest[:]) != parts[0] {
		return fmt.Errorf("checksum mismatch: %s", parts[1])
	}
	return nil
}
