package skillpkg

import (
	"archive/zip"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/SergioLacerda/rpg-system-rgb/internal/components"
)

const manifestSchema = "rgb-system-skill-artifacts/0.1"

// ManifestPaths identifies the public skill .zip artifact and its metadata
// files.
type ManifestPaths struct {
	PublicDir string
	Name      string
	Version   string
	Manifest  string
	Checksums string
}

type skillManifest struct {
	Artifacts []components.ReleaseArtifact `json:"artifacts"`
	Name      string                       `json:"name"`
	Schema    string                       `json:"schema"`
	Version   string                       `json:"version"`
}

// WriteManifest writes the JSON manifest and SHA256SUMS for the expected
// public skill .zip artifacts (<name>-latest.zip and <name>-<version>.zip).
// It computes only SHA256 and byte count — unlike
// internal/components/tooling's PDF release manifest, it performs no
// editorial validation, since a skill archive has none to perform (see
// ADR-013 §2).
func WriteManifest(paths ManifestPaths) error {
	if err := validateManifestPaths(paths); err != nil {
		return err
	}
	if err := os.MkdirAll(paths.PublicDir, 0o750); err != nil {
		return err
	}

	files := expectedSkillArtifactFiles(paths.Name, paths.Version)
	manifest := skillManifest{
		Artifacts: make([]components.ReleaseArtifact, 0, len(files)),
		Name:      paths.Name,
		Schema:    manifestSchema,
		Version:   paths.Version,
	}
	var checksumLines strings.Builder
	for _, name := range files {
		artifact, line, err := components.DescribeReleaseArtifact(paths.PublicDir, name)
		if err != nil {
			return err
		}
		manifest.Artifacts = append(manifest.Artifacts, artifact)
		checksumLines.WriteString(line)
	}
	return components.WriteReleaseMetadata(paths.Manifest, paths.Checksums, manifest, checksumLines.String())
}

// CheckManifest validates the expected public skill .zip artifacts against
// their manifest and SHA256SUMS — checksum and byte-count only, with no
// PDF-style editorial validation (see ADR-013 §2).
func CheckManifest(paths ManifestPaths) error {
	if err := validateManifestPaths(paths); err != nil {
		return err
	}
	var manifest skillManifest
	if err := readManifestJSON(paths.Manifest, &manifest); err != nil {
		return err
	}
	if err := validateManifestHeader(manifest, paths); err != nil {
		return err
	}
	if err := components.VerifyReleaseArtifacts(paths.PublicDir, expectedSkillArtifactFiles(paths.Name, paths.Version), manifest.Artifacts, 1); err != nil {
		return err
	}
	if err := components.VerifyChecksumFile(paths.Checksums, paths.PublicDir); err != nil {
		return err
	}
	return validatePackagedSkillPublicContent(paths)
}

func validateManifestHeader(manifest skillManifest, paths ManifestPaths) error {
	if manifest.Schema != manifestSchema {
		return fmt.Errorf("manifest has unexpected schema %s", manifest.Schema)
	}
	if manifest.Name != paths.Name {
		return fmt.Errorf("manifest name mismatch: %s", manifest.Name)
	}
	if manifest.Version != paths.Version {
		return fmt.Errorf("manifest version mismatch: %s", manifest.Version)
	}
	return nil
}

func validatePackagedSkillPublicContent(paths ManifestPaths) error {
	for _, name := range expectedSkillArtifactFiles(paths.Name, paths.Version) {
		if err := validateSkillArchivePublicContent(filepath.Join(paths.PublicDir, name)); err != nil {
			return err
		}
	}
	return nil
}

func closeReaderWithErr(reader *zip.ReadCloser, err *error) {
	if closeErr := reader.Close(); closeErr != nil && *err == nil {
		*err = closeErr
	}
}

func validateSkillArchivePublicContent(path string) (err error) {
	reader, err := zip.OpenReader(path)
	if err != nil {
		return err
	}
	defer closeReaderWithErr(reader, &err)
	for _, file := range reader.File {
		if !isPublicSkillTextFile(file.Name) {
			continue
		}
		content, err := readZipText(file)
		if err != nil {
			return err
		}
		if containsSkillEngineeringContent(string(content)) {
			return fmt.Errorf("%s contains engineering-only ADR content in %s", path, file.Name)
		}
	}
	return nil
}

func containsSkillEngineeringContent(content string) bool {
	for _, raw := range strings.Split(content, "\n") {
		line := strings.TrimSpace(raw)
		if containsADRReference(line) || packagedSkillEngineeringHeading.MatchString(line) {
			return true
		}
	}
	return false
}

func isPublicSkillTextFile(name string) bool {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".md", ".yaml", ".yml", ".txt":
		return true
	default:
		return false
	}
}

func readZipText(file *zip.File) (data []byte, err error) {
	reader, err := file.Open()
	if err != nil {
		return nil, err
	}
	defer func() {
		if closeErr := reader.Close(); closeErr != nil && err == nil {
			err = closeErr
		}
	}()
	return io.ReadAll(reader)
}

func expectedSkillArtifactFiles(name, version string) []string {
	return []string{
		fmt.Sprintf("%s-latest.zip", name),
		fmt.Sprintf("%s-%s.zip", name, version),
	}
}

func validateManifestPaths(paths ManifestPaths) error {
	if paths.PublicDir == "" || paths.Name == "" || paths.Version == "" || paths.Manifest == "" || paths.Checksums == "" {
		return errors.New("public-dir, name, version, manifest, and checksums are required")
	}
	return nil
}

func readManifestJSON(path string, target any) error {
	content, err := os.ReadFile(path) //nolint:gosec // G304: manifest path is provided by the Make target.
	if err != nil {
		return err
	}
	return json.Unmarshal(content, target)
}
