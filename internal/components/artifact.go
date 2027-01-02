package components

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// ReleaseArtifact is one published file in a release manifest. The PDF and
// skill manifests share it.
type ReleaseArtifact struct {
	Bytes  int64  `json:"bytes"`
	File   string `json:"file"`
	Path   string `json:"path"`
	SHA256 string `json:"sha256"`
}

// DescribeReleaseArtifact reads publicDir/name and returns its manifest entry
// and its SHA256SUMS line.
func DescribeReleaseArtifact(publicDir, name string) (ReleaseArtifact, string, error) {
	path := filepath.Join(publicDir, name)
	content, err := os.ReadFile(path) //nolint:gosec // G304: release artifact path is provided by the Make target.
	if err != nil {
		return ReleaseArtifact{}, "", fmt.Errorf("missing artifact: %s", path)
	}
	sha := sha256Hex(content)
	artifact := ReleaseArtifact{
		Bytes:  int64(len(content)),
		File:   name,
		Path:   "/downloads/" + name,
		SHA256: sha,
	}
	return artifact, fmt.Sprintf("%s  %s\n", sha, name), nil
}

// VerifyReleaseArtifacts checks that every expected file has a manifest entry
// of at least minBytes that matches the file on disk.
func VerifyReleaseArtifacts(publicDir string, expected []string, artifacts []ReleaseArtifact, minBytes int64) error {
	actual := make(map[string]ReleaseArtifact, len(artifacts))
	for _, artifact := range artifacts {
		actual[artifact.File] = artifact
	}
	for _, name := range expected {
		artifact, ok := actual[name]
		if !ok {
			return fmt.Errorf("manifest missing artifacts: %s", name)
		}
		if err := verifyReleaseArtifact(publicDir, name, artifact, minBytes); err != nil {
			return err
		}
	}
	return nil
}

func verifyReleaseArtifact(publicDir, name string, artifact ReleaseArtifact, minBytes int64) error {
	if artifact.SHA256 == "" || artifact.Bytes < minBytes {
		return fmt.Errorf("invalid artifact metadata: %s", name)
	}
	content, err := os.ReadFile(filepath.Join(publicDir, name)) //nolint:gosec // G304: release artifact path is provided by the Make target.
	if err != nil {
		return err
	}
	if sha256Hex(content) != artifact.SHA256 {
		return fmt.Errorf("manifest checksum mismatch: %s", name)
	}
	if int64(len(content)) != artifact.Bytes {
		return fmt.Errorf("manifest byte count mismatch: %s", name)
	}
	return nil
}

// WriteReleaseMetadata writes the JSON manifest and its SHA256SUMS file.
func WriteReleaseMetadata(manifestFile, checksumFile string, manifest any, checksumLines string) error {
	raw, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(manifestFile, append(raw, '\n'), 0o644); err != nil { //nolint:gosec // G306: manifest is public release metadata.
		return err
	}
	return os.WriteFile(checksumFile, []byte(checksumLines), 0o644) //nolint:gosec // G306: checksums are public release metadata.
}

// VerifyChecksumFile checks every entry of a SHA256SUMS file against baseDir.
func VerifyChecksumFile(checksumFile, baseDir string) error {
	content, err := os.ReadFile(checksumFile) //nolint:gosec // G304: checksum path is provided by the Make target.
	if err != nil {
		return fmt.Errorf("missing checksum file: %s", checksumFile)
	}
	trimmed := strings.TrimSpace(string(content))
	if trimmed == "" {
		return fmt.Errorf("empty checksum file: %s", checksumFile)
	}
	for _, line := range strings.Split(trimmed, "\n") {
		if err := verifyChecksumLine(checksumFile, baseDir, line); err != nil {
			return err
		}
	}
	return nil
}

func verifyChecksumLine(checksumFile, baseDir, line string) error {
	parts := strings.Fields(line)
	if len(parts) != 2 {
		return fmt.Errorf("invalid checksum line in %s: %q", checksumFile, line)
	}
	content, err := os.ReadFile(filepath.Join(baseDir, parts[1])) //nolint:gosec // G304: checksum target is release metadata controlled by Make.
	if err != nil {
		return err
	}
	if sha256Hex(content) != parts[0] {
		return fmt.Errorf("checksum mismatch: %s", parts[1])
	}
	return nil
}

func sha256Hex(content []byte) string {
	sum := sha256.Sum256(content)
	return hex.EncodeToString(sum[:])
}

// ReadJSON reads and decodes a JSON file into target.
func ReadJSON(path string, target any) error {
	content, err := os.ReadFile(path) //nolint:gosec // G304: path is supplied by validated repo/release callers.
	if err != nil {
		return err
	}
	return json.Unmarshal(content, target)
}

// SupportedPDFLocales returns the canonical publication locales for PDF artifacts.
func SupportedPDFLocales() []string {
	return []string{"en", "pt-br"}
}

// ExpectedPDFFiles returns the canonical latest and versioned PDF filenames
// for all supported locales.
func ExpectedPDFFiles(basename, version string) []string {
	locales := SupportedPDFLocales()
	files := make([]string, 0, len(locales)*2)
	for _, locale := range locales {
		files = append(files,
			fmt.Sprintf("%s-latest-%s.pdf", basename, locale),
			fmt.Sprintf("%s-%s-%s.pdf", basename, version, locale),
		)
	}
	return files
}

// HasPDFHeader reports whether content starts with the %PDF- magic header.
func HasPDFHeader(content []byte) bool {
	return len(content) >= 5 && string(content[:5]) == "%PDF-"
}
