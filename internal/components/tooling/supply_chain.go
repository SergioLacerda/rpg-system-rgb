package tooling

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

const (
	releaseProvenanceSchema = "rgb-system-release-provenance/0.1"
	spdxVersion23           = "SPDX-2.3"
)

var sha256HexRE = regexp.MustCompile(`^[0-9a-f]{64}$`)

// SupplyChainPaths identifies the public PDF artifacts and supply-chain
// metadata files written or verified for a release.
type SupplyChainPaths struct {
	PublicDir     string
	Basename      string
	Version       string
	Manifest      string
	Checksums     string
	SBOM          string
	Provenance    string
	KitPinFile    string
	PrintManifest string
}

// RendererProvenance records the PDF rendering stack versions.
type RendererProvenance struct {
	WeasyPrint string `json:"weasyprint"`
	Pango      string `json:"pango"`
	HarfBuzz   string `json:"harfbuzz"`
	Fontconfig string `json:"fontconfig"`
}

// ReleaseProvenance is the JSON schema for rgb-system-release-provenance/0.1.
type ReleaseProvenance struct {
	Schema               string             `json:"schema"`
	Basename             string             `json:"basename"`
	Version              string             `json:"version"`
	GitCommit            string             `json:"git_commit"`
	GitTag               string             `json:"git_tag"`
	GitTagPresent        bool               `json:"git_tag_present"`
	WorktreeDirty        bool               `json:"worktree_dirty"`
	GeneratedAt          string             `json:"generated_at"`
	IllusionistKitVer    string             `json:"illusionist_kit_version"`
	IllusionistKitDigest string             `json:"illusionist_kit_digest"`
	PrintManifestSHA256  string             `json:"print_manifest_sha256"`
	Renderer             RendererProvenance `json:"renderer"`
	SBOM                 string             `json:"sbom"`
	Manifest             string             `json:"manifest"`
	Checksums            string             `json:"checksums"`
}

type spdxCreationInfo struct {
	Created  string   `json:"created"`
	Creators []string `json:"creators"`
}

type spdxChecksum struct {
	Algorithm     string `json:"algorithm"`
	ChecksumValue string `json:"checksumValue"`
}

type spdxFile struct {
	SPDXID    string         `json:"SPDXID"`
	FileName  string         `json:"fileName"`
	Checksums []spdxChecksum `json:"checksums"`
}

// SPDXDocument is the minimal SPDX-2.3 SBOM emitted for release PDFs.
type SPDXDocument struct {
	SPDXVersion       string           `json:"spdxVersion"`
	DataLicense       string           `json:"dataLicense"`
	SPDXID            string           `json:"SPDXID"`
	Name              string           `json:"name"`
	DocumentNamespace string           `json:"documentNamespace"`
	CreationInfo      spdxCreationInfo `json:"creationInfo"`
	Files             []spdxFile       `json:"files"`
}

// WriteReleaseSupplyChain writes the SPDX-2.3 SBOM and provenance JSON for the
// release artifacts under paths.PublicDir.
func WriteReleaseSupplyChain(paths SupplyChainPaths) error {
	if err := validateSupplyChainPaths(paths); err != nil {
		return err
	}
	if err := os.MkdirAll(paths.PublicDir, 0o750); err != nil {
		return err
	}
	now := time.Now().UTC().Format(time.RFC3339)
	prov, err := buildReleaseProvenance(paths, now)
	if err != nil {
		return err
	}
	sbom, err := buildReleaseSBOM(paths, now)
	if err != nil {
		return err
	}
	if err := writeSupplyChainJSON(paths.Provenance, prov); err != nil {
		return err
	}
	return writeSupplyChainJSON(paths.SBOM, sbom)
}

// CheckReleaseSupplyChain validates required files, SPDX-2.3 SBOM digests
// against disk, and provenance fields (including kit pin and renderer metadata).
func CheckReleaseSupplyChain(paths SupplyChainPaths) error {
	if err := validateSupplyChainPaths(paths); err != nil {
		return err
	}
	if err := validateSupplyChainFilesExist(paths); err != nil {
		return err
	}
	if err := validateSBOMDocument(paths); err != nil {
		return err
	}
	return validateProvenanceDocument(paths)
}

func validateSupplyChainPaths(paths SupplyChainPaths) error {
	for _, value := range []string{
		paths.PublicDir, paths.Basename, paths.Version,
		paths.Manifest, paths.Checksums, paths.SBOM, paths.Provenance,
	} {
		if value == "" {
			return fmt.Errorf("public-dir, basename, version, manifest, checksums, sbom, and provenance are required")
		}
	}
	return nil
}

func buildReleaseProvenance(paths SupplyChainPaths, generatedAt string) (ReleaseProvenance, error) {
	kitVer, kitDigest, err := readKitPin(paths.KitPinFile)
	if err != nil {
		return ReleaseProvenance{}, err
	}
	printSHA, err := requiredPrintManifestSHA256(paths.PrintManifest)
	if err != nil {
		return ReleaseProvenance{}, err
	}
	renderer := probeRendererVersions()
	if err := validateProvenanceRenderer(renderer); err != nil {
		return ReleaseProvenance{}, err
	}
	commit, tagPresent, dirty := probeGitReleaseState(paths.Version)
	return ReleaseProvenance{
		Schema:               releaseProvenanceSchema,
		Basename:             paths.Basename,
		Version:              paths.Version,
		GitCommit:            commit,
		GitTag:               paths.Version,
		GitTagPresent:        tagPresent,
		WorktreeDirty:        dirty,
		GeneratedAt:          generatedAt,
		IllusionistKitVer:    kitVer,
		IllusionistKitDigest: kitDigest,
		PrintManifestSHA256:  printSHA,
		Renderer:             renderer,
		SBOM:                 filepath.Base(paths.SBOM),
		Manifest:             filepath.Base(paths.Manifest),
		Checksums:            filepath.Base(paths.Checksums),
	}, nil
}

func requiredPrintManifestSHA256(path string) (string, error) {
	if strings.TrimSpace(path) == "" {
		return "", fmt.Errorf("print_manifest path is required to write release provenance")
	}
	sum, err := fileSHA256(path)
	if err != nil {
		return "", fmt.Errorf("print_manifest unreadable (%s): %w", path, err)
	}
	return sum, nil
}

func buildReleaseSBOM(paths SupplyChainPaths, generatedAt string) (SPDXDocument, error) {
	files, err := collectSBOMFiles(paths)
	if err != nil {
		return SPDXDocument{}, err
	}
	return SPDXDocument{
		SPDXVersion:       spdxVersion23,
		DataLicense:       "CC0-1.0",
		SPDXID:            "SPDXRef-DOCUMENT",
		Name:              fmt.Sprintf("%s-%s-release-artifacts", paths.Basename, paths.Version),
		DocumentNamespace: fmt.Sprintf("https://github.com/SergioLacerda/rpg-system-rgb/releases/%s/sbom", paths.Version),
		CreationInfo: spdxCreationInfo{
			Created:  generatedAt,
			Creators: []string{"Tool: cmd/rgb release supply-chain"},
		},
		Files: files,
	}, nil
}

func collectSBOMFiles(paths SupplyChainPaths) ([]spdxFile, error) {
	names := expectedSBOMArtifactNames(paths)
	out := make([]spdxFile, 0, len(names))
	for _, name := range names {
		full := filepath.Join(paths.PublicDir, name)
		sum, err := optionalFileSHA256(full)
		if err != nil {
			return nil, err
		}
		if sum == "" {
			continue
		}
		out = append(out, spdxFile{
			SPDXID:    "SPDXRef-File-" + sanitizeSPDXID(name),
			FileName:  name,
			Checksums: []spdxChecksum{{Algorithm: "SHA256", ChecksumValue: sum}},
		})
	}
	return out, nil
}

func expectedSBOMArtifactNames(paths SupplyChainPaths) []string {
	return []string{
		fmt.Sprintf("%s-latest-en.pdf", paths.Basename),
		fmt.Sprintf("%s-%s-en.pdf", paths.Basename, paths.Version),
		fmt.Sprintf("%s-latest-pt-br.pdf", paths.Basename),
		fmt.Sprintf("%s-%s-pt-br.pdf", paths.Basename, paths.Version),
		filepath.Base(paths.Manifest),
		filepath.Base(paths.Checksums),
		fmt.Sprintf("%s-%s-en.pdf.sha256", paths.Basename, paths.Version),
		fmt.Sprintf("%s-%s-pt-br.pdf.sha256", paths.Basename, paths.Version),
	}
}

func validateSupplyChainFilesExist(paths SupplyChainPaths) error {
	required := []string{
		paths.Manifest,
		paths.Checksums,
		paths.SBOM,
		paths.Provenance,
		filepath.Join(paths.PublicDir, fmt.Sprintf("%s-latest-en.pdf", paths.Basename)),
		filepath.Join(paths.PublicDir, fmt.Sprintf("%s-%s-en.pdf", paths.Basename, paths.Version)),
		filepath.Join(paths.PublicDir, fmt.Sprintf("%s-latest-pt-br.pdf", paths.Basename)),
		filepath.Join(paths.PublicDir, fmt.Sprintf("%s-%s-pt-br.pdf", paths.Basename, paths.Version)),
	}
	for _, file := range required {
		info, err := os.Stat(file)
		if err != nil || info.IsDir() || info.Size() == 0 {
			return fmt.Errorf("missing or empty release supply-chain file: %s", file)
		}
	}
	return nil
}

func validateSBOMDocument(paths SupplyChainPaths) error {
	var doc SPDXDocument
	if err := unmarshalJSONFile(paths.SBOM, &doc); err != nil {
		return fmt.Errorf("invalid SBOM JSON %s: %w", paths.SBOM, err)
	}
	if doc.SPDXVersion != spdxVersion23 {
		return fmt.Errorf("SBOM does not declare %s: %s", spdxVersion23, paths.SBOM)
	}
	return verifySBOMFileDigests(paths, doc.Files)
}

func verifySBOMFileDigests(paths SupplyChainPaths, files []spdxFile) error {
	seen := make(map[string]bool, len(files))
	for _, entry := range files {
		if err := verifySingleSBOMEntry(paths.PublicDir, entry); err != nil {
			return err
		}
		seen[entry.FileName] = true
	}
	for _, required := range expectedReleaseArtifactFiles(paths.Basename, paths.Version) {
		if !seen[required] {
			return fmt.Errorf("SBOM missing release artifact: %s", required)
		}
	}
	return nil
}

func verifySingleSBOMEntry(publicDir string, entry spdxFile) error {
	if len(entry.Checksums) == 0 || entry.Checksums[0].Algorithm != "SHA256" {
		return fmt.Errorf("SBOM entry %s missing SHA256 checksum", entry.FileName)
	}
	actual, err := fileSHA256(filepath.Join(publicDir, entry.FileName))
	if err != nil {
		return fmt.Errorf("SBOM entry %s unreadable: %w", entry.FileName, err)
	}
	if actual != entry.Checksums[0].ChecksumValue {
		return fmt.Errorf("SBOM SHA256 mismatch for %s: expected %s got %s", entry.FileName, entry.Checksums[0].ChecksumValue, actual)
	}
	return nil
}

func validateProvenanceDocument(paths SupplyChainPaths) error {
	var prov ReleaseProvenance
	if err := unmarshalJSONFile(paths.Provenance, &prov); err != nil {
		return fmt.Errorf("invalid provenance JSON %s: %w", paths.Provenance, err)
	}
	if prov.Schema != releaseProvenanceSchema {
		return fmt.Errorf("provenance schema mismatch in %s: got %q", paths.Provenance, prov.Schema)
	}
	if prov.GitTag != paths.Version {
		return fmt.Errorf("provenance does not record release tag %s", paths.Version)
	}
	if err := validateProvenanceKitAndPrint(paths, prov); err != nil {
		return err
	}
	return validateProvenanceRenderer(prov.Renderer)
}

func validateProvenanceKitAndPrint(paths SupplyChainPaths, prov ReleaseProvenance) error {
	if prov.IllusionistKitVer == "" || !sha256HexRE.MatchString(prov.IllusionistKitDigest) {
		return fmt.Errorf("provenance missing valid illusionist_kit_version or illusionist_kit_digest")
	}
	if !sha256HexRE.MatchString(prov.PrintManifestSHA256) {
		return fmt.Errorf("provenance missing valid print_manifest_sha256 (got %q)", prov.PrintManifestSHA256)
	}
	return verifyProvenanceMatchesPinFile(paths.KitPinFile, prov)
}

func verifyProvenanceMatchesPinFile(pinFile string, prov ReleaseProvenance) error {
	kitVer, kitDigest, err := readKitPin(pinFile)
	if err != nil {
		return err
	}
	if prov.IllusionistKitVer != kitVer || prov.IllusionistKitDigest != kitDigest {
		return fmt.Errorf("provenance kit pin (%s @ %s) does not match %s (%s @ %s)",
			prov.IllusionistKitVer, prov.IllusionistKitDigest, pinFile, kitVer, kitDigest)
	}
	return nil
}

func validateProvenanceRenderer(r RendererProvenance) error {
	if strings.TrimSpace(r.WeasyPrint) == "" || r.WeasyPrint == "unavailable" {
		return fmt.Errorf("provenance missing valid renderer.weasyprint (got %q)", r.WeasyPrint)
	}
	return nil
}

func readKitPin(pinFile string) (version, digest string, err error) {
	if pinFile == "" {
		pinFile = "tools/illusionist-kit.env"
	}
	raw, err := os.ReadFile(pinFile) //nolint:gosec // G304: kit pin path is repository configuration.
	if err != nil {
		return "", "", err
	}
	vars := parseEnvMap(string(raw))
	version, digest = vars["ILLUSIONIST_KIT_VERSION"], vars["ILLUSIONIST_KIT_DIGEST"]
	if version == "" || !sha256HexRE.MatchString(digest) {
		return "", "", fmt.Errorf("kit pin file %s missing ILLUSIONIST_KIT_VERSION or valid ILLUSIONIST_KIT_DIGEST", pinFile)
	}
	return version, digest, nil
}

func parseEnvMap(content string) map[string]string {
	out := make(map[string]string)
	for _, line := range strings.Split(content, "\n") {
		if k, v, ok := parseEnvAssignment(line); ok {
			out[k] = v
		}
	}
	return out
}

func parseEnvAssignment(line string) (key, val string, ok bool) {
	trimmed := strings.TrimSpace(line)
	if trimmed == "" || strings.HasPrefix(trimmed, "#") {
		return "", "", false
	}
	k, v, found := strings.Cut(trimmed, "=")
	if !found {
		return "", "", false
	}
	return strings.TrimSpace(k), strings.Trim(strings.TrimSpace(v), `"'`), true
}

func probeGitReleaseState(version string) (commit string, tagPresent, dirty bool) {
	if out, err := runCommand("git", "rev-parse", "HEAD"); err == nil {
		commit = strings.TrimSpace(string(out))
	}
	if _, err := runCommand("git", "rev-parse", "-q", "--verify", "refs/tags/"+version); err == nil {
		tagPresent = true
	}
	if _, err := runCommand("git", "diff", "--quiet"); err != nil {
		dirty = true
	}
	if _, err := runCommand("git", "diff", "--cached", "--quiet"); err != nil {
		dirty = true
	}
	return commit, tagPresent, dirty
}

func probeRendererVersions() RendererProvenance {
	weasy := probeWeasyPrintVersion()
	return RendererProvenance{
		WeasyPrint: weasy,
		Pango:      firstLineOrUnavailable("pkg-config", "--modversion", "pango"),
		HarfBuzz:   firstLineOrUnavailable("pkg-config", "--modversion", "harfbuzz"),
		Fontconfig: firstLineOrUnavailable("pkg-config", "--modversion", "fontconfig"),
	}
}

func probeWeasyPrintVersion() string {
	if os.Getenv("PDFBUILD_USE_SYSTEM_WEASYPRINT") == "1" {
		return firstLineOrUnavailable("weasyprint", "--version")
	}
	if _, err := os.Stat("tools/pdfbuild/.venv/bin/weasyprint"); err == nil {
		return firstLineOrUnavailable("tools/pdfbuild/.venv/bin/weasyprint", "--version")
	}
	return firstLineOrUnavailable("weasyprint", "--version")
}

func firstLineOrUnavailable(name string, args ...string) string {
	out, err := runCommand(name, args...)
	if err != nil {
		return "unavailable"
	}
	line := strings.TrimSpace(strings.Split(string(out), "\n")[0])
	if line == "" {
		return "unavailable"
	}
	return line
}

func optionalFileSHA256(path string) (string, error) {
	if path == "" {
		return "", nil
	}
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return "", nil
	}
	return fileSHA256(path)
}

func fileSHA256(path string) (string, error) {
	data, err := os.ReadFile(path) //nolint:gosec // G304: caller-supplied release artifact path.
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:]), nil
}

var nonSPDXCharRE = regexp.MustCompile(`[^A-Za-z0-9]`)

func sanitizeSPDXID(name string) string {
	return nonSPDXCharRE.ReplaceAllString(name, "-")
}

func writeSupplyChainJSON(path string, value any) error {
	raw, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(raw, '\n'), 0o644) //nolint:gosec // G306: public release metadata artifact.
}

func unmarshalJSONFile(path string, target any) error {
	raw, err := os.ReadFile(path) //nolint:gosec // G304: caller-supplied metadata path.
	if err != nil {
		return err
	}
	return json.Unmarshal(raw, target)
}
