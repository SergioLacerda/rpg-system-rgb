package skillpkg

import (
	"archive/zip"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/SergioLacerda/rpg-system-rgb/internal/components"
)

func writeTestZip(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	file, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	writer := zip.NewWriter(file)
	entry, err := writer.Create("rgb-specialist/SKILL.md")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := entry.Write([]byte(content)); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
}

func readTestFile(t *testing.T, path string) string {
	t.Helper()
	content, err := os.ReadFile(path) //nolint:gosec // G304: test-controlled fixture path.
	if err != nil {
		t.Fatalf("reading %s: %v", path, err)
	}
	return string(content)
}

func TestWriteManifestWritesChecksums(t *testing.T) {
	dir := t.TempDir()
	paths := ManifestPaths{
		PublicDir: dir,
		Name:      "rgb-specialist",
		Version:   "v0.1",
		Manifest:  filepath.Join(dir, "manifest.json"),
		Checksums: filepath.Join(dir, "SHA256SUMS"),
	}
	for _, name := range expectedSkillArtifactFiles(paths.Name, paths.Version) {
		writeTestZip(t, filepath.Join(dir, name), strings.Repeat(name, 40))
	}

	if err := WriteManifest(paths); err != nil {
		t.Fatalf("WriteManifest returned error: %v", err)
	}

	var manifest skillManifest
	if err := json.Unmarshal([]byte(readTestFile(t, paths.Manifest)), &manifest); err != nil {
		t.Fatalf("decoding manifest: %v", err)
	}
	if manifest.Schema != manifestSchema {
		t.Fatalf("unexpected schema: %s", manifest.Schema)
	}
	if manifest.Name != paths.Name || manifest.Version != paths.Version {
		t.Fatalf("unexpected manifest identity: %#v", manifest)
	}
	if len(manifest.Artifacts) != 2 {
		t.Fatalf("expected 2 artifacts, got %d", len(manifest.Artifacts))
	}
	checksums := readTestFile(t, paths.Checksums)
	for _, artifact := range manifest.Artifacts {
		if artifact.SHA256 == "" || artifact.Bytes == 0 {
			t.Fatalf("invalid artifact metadata: %#v", artifact)
		}
		if !strings.Contains(checksums, artifact.File) {
			t.Fatalf("checksums file missing %s", artifact.File)
		}
	}
}

func TestWriteManifestRequiresAllPaths(t *testing.T) {
	dir := t.TempDir()
	if err := WriteManifest(ManifestPaths{PublicDir: dir}); err == nil {
		t.Fatal("expected error for incomplete manifest paths")
	}
}

func TestWriteManifestFailsWhenArtifactMissing(t *testing.T) {
	dir := t.TempDir()
	paths := ManifestPaths{
		PublicDir: dir,
		Name:      "rgb-specialist",
		Version:   "v0.1",
		Manifest:  filepath.Join(dir, "manifest.json"),
		Checksums: filepath.Join(dir, "SHA256SUMS"),
	}
	if err := WriteManifest(paths); err == nil {
		t.Fatal("expected error when the skill zip artifacts are missing")
	}
}

func TestCheckManifestAcceptsMatchingArtifacts(t *testing.T) {
	dir := t.TempDir()
	paths := ManifestPaths{
		PublicDir: dir,
		Name:      "rgb-specialist",
		Version:   "v0.1",
		Manifest:  filepath.Join(dir, "manifest.json"),
		Checksums: filepath.Join(dir, "SHA256SUMS"),
	}
	for _, name := range expectedSkillArtifactFiles(paths.Name, paths.Version) {
		writeTestZip(t, filepath.Join(dir, name), strings.Repeat(name, 40))
	}
	if err := WriteManifest(paths); err != nil {
		t.Fatalf("WriteManifest returned error: %v", err)
	}

	if err := CheckManifest(paths); err != nil {
		t.Fatalf("CheckManifest returned error: %v", err)
	}
}

func TestCheckManifestRejectsChecksumMismatch(t *testing.T) {
	dir := t.TempDir()
	paths := ManifestPaths{
		PublicDir: dir,
		Name:      "rgb-specialist",
		Version:   "v0.1",
		Manifest:  filepath.Join(dir, "manifest.json"),
		Checksums: filepath.Join(dir, "SHA256SUMS"),
	}
	for _, name := range expectedSkillArtifactFiles(paths.Name, paths.Version) {
		writeTestZip(t, filepath.Join(dir, name), strings.Repeat(name, 40))
	}
	if err := WriteManifest(paths); err != nil {
		t.Fatalf("WriteManifest returned error: %v", err)
	}

	tamperedPath := filepath.Join(dir, "rgb-specialist-latest.zip")
	writeTestZip(t, tamperedPath, "tampered content")

	if err := CheckManifest(paths); err == nil {
		t.Fatal("expected CheckManifest to reject a tampered artifact")
	}
}

func TestCheckManifestRejectsEngineeringContentInZip(t *testing.T) {
	dir := t.TempDir()
	paths := ManifestPaths{
		PublicDir: dir,
		Name:      "rgb-specialist",
		Version:   "v0.1",
		Manifest:  filepath.Join(dir, "manifest.json"),
		Checksums: filepath.Join(dir, "SHA256SUMS"),
	}
	for _, name := range expectedSkillArtifactFiles(paths.Name, paths.Version) {
		writeTestZip(t, filepath.Join(dir, name), "See ADR-013 for packaging.")
	}
	if err := WriteManifest(paths); err != nil {
		t.Fatalf("WriteManifest returned error: %v", err)
	}

	if err := CheckManifest(paths); err == nil {
		t.Fatal("expected CheckManifest to reject engineering-only content")
	}
}

func TestValidateSkillArchivePublicContentEdges(t *testing.T) {
	dir := t.TempDir()
	clean := filepath.Join(dir, "clean.zip")
	writeZipEntries(t, clean, map[string]string{
		"rgb-specialist/SKILL.md":        "# Skill\nPublic rules only.\n",
		"rgb-specialist/references/a.md": "Reference text.\n",
		"rgb-specialist/image.bin":       "ADR-016 in binary should not be scanned",
	})
	if err := validateSkillArchivePublicContent(clean); err != nil {
		t.Fatalf("expected clean skill archive to pass: %v", err)
	}

	dirty := filepath.Join(dir, "dirty.zip")
	writeZipEntries(t, dirty, map[string]string{
		"rgb-specialist/SKILL.md": "Architecture Decisions\n",
	})
	if err := validateSkillArchivePublicContent(dirty); err == nil {
		t.Fatal("expected public content validation to reject engineering marker")
	}

	invalid := filepath.Join(dir, "invalid.zip")
	writeTestFile(t, invalid, "not a zip")
	if err := validateSkillArchivePublicContent(invalid); err == nil {
		t.Fatal("expected invalid zip to fail")
	}
	if !isPublicSkillTextFile("skill.yaml") || isPublicSkillTextFile("image.png") {
		t.Fatal("unexpected public skill text file classification")
	}
}

func TestCheckManifestRejectsMissingManifestFile(t *testing.T) {
	dir := t.TempDir()
	paths := ManifestPaths{
		PublicDir: dir,
		Name:      "rgb-specialist",
		Version:   "v0.1",
		Manifest:  filepath.Join(dir, "missing-manifest.json"),
		Checksums: filepath.Join(dir, "SHA256SUMS"),
	}
	if err := CheckManifest(paths); err == nil {
		t.Fatal("expected CheckManifest to fail when the manifest file is missing")
	}
}

func writeZipEntries(t *testing.T, path string, entries map[string]string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	file, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	writer := zip.NewWriter(file)
	for name, content := range entries {
		entry, err := writer.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := entry.Write([]byte(content)); err != nil {
			t.Fatal(err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestCheckManifestRejectsNameAndVersionMismatch(t *testing.T) {
	dir := t.TempDir()
	paths := ManifestPaths{
		PublicDir: dir,
		Name:      "rgb-specialist",
		Version:   "v0.1",
		Manifest:  filepath.Join(dir, "manifest.json"),
		Checksums: filepath.Join(dir, "SHA256SUMS"),
	}
	for _, name := range expectedSkillArtifactFiles(paths.Name, paths.Version) {
		writeTestZip(t, filepath.Join(dir, name), strings.Repeat(name, 40))
	}
	if err := WriteManifest(paths); err != nil {
		t.Fatalf("WriteManifest returned error: %v", err)
	}

	mismatchedName := paths
	mismatchedName.Name = "other-skill"
	if err := CheckManifest(mismatchedName); err == nil {
		t.Fatal("expected CheckManifest to reject a name mismatch")
	}

	mismatchedVersion := paths
	mismatchedVersion.Version = "v0.2"
	if err := CheckManifest(mismatchedVersion); err == nil {
		t.Fatal("expected CheckManifest to reject a version mismatch")
	}
}

func TestCheckManifestRejectsMissingArtifactEntry(t *testing.T) {
	dir := t.TempDir()
	paths := ManifestPaths{
		PublicDir: dir,
		Name:      "rgb-specialist",
		Version:   "v0.1",
		Manifest:  filepath.Join(dir, "manifest.json"),
		Checksums: filepath.Join(dir, "SHA256SUMS"),
	}
	writeTestFile(t, paths.Manifest, `{"schema":"rgb-system-skill-artifacts/0.1","name":"rgb-specialist","version":"v0.1","artifacts":[]}`)
	writeTestFile(t, paths.Checksums, "")

	if err := CheckManifest(paths); err == nil {
		t.Fatal("expected CheckManifest to reject a manifest missing the expected artifacts")
	}
}

func TestReadManifestJSONFailsForMissingAndInvalidContent(t *testing.T) {
	dir := t.TempDir()
	var manifest skillManifest
	if err := components.ReadJSON(filepath.Join(dir, "missing.json"), &manifest); err == nil {
		t.Fatal("expected ReadJSON to fail for a missing file")
	}

	invalid := filepath.Join(dir, "invalid.json")
	writeTestFile(t, invalid, "not json")
	if err := components.ReadJSON(invalid, &manifest); err == nil {
		t.Fatal("expected ReadJSON to fail for invalid JSON")
	}
}

func TestCheckManifestRejectsSchemaMismatch(t *testing.T) {
	dir := t.TempDir()
	paths := ManifestPaths{
		PublicDir: dir,
		Name:      "rgb-specialist",
		Version:   "v0.1",
		Manifest:  filepath.Join(dir, "manifest.json"),
		Checksums: filepath.Join(dir, "SHA256SUMS"),
	}
	for _, name := range expectedSkillArtifactFiles(paths.Name, paths.Version) {
		writeTestZip(t, filepath.Join(dir, name), strings.Repeat(name, 40))
	}
	if err := WriteManifest(paths); err != nil {
		t.Fatalf("WriteManifest returned error: %v", err)
	}
	writeTestFile(t, paths.Manifest, `{"schema":"other/0.1","name":"rgb-specialist","version":"v0.1","artifacts":[]}`)

	if err := CheckManifest(paths); err == nil {
		t.Fatal("expected CheckManifest to reject an unexpected schema")
	}
}

func TestCheckManifestRequiresAllPaths(t *testing.T) {
	if err := CheckManifest(ManifestPaths{}); err == nil {
		t.Fatal("expected CheckManifest to reject incomplete paths")
	}

	dir := t.TempDir()
	paths := ManifestPaths{
		PublicDir: dir,
		Name:      "rgb-specialist",
		Version:   "v0.1",
		Manifest:  filepath.Join(dir, "manifest.json"),
		Checksums: filepath.Join(dir, "SHA256SUMS"),
	}
	for _, name := range expectedSkillArtifactFiles(paths.Name, paths.Version) {
		writeTestZip(t, filepath.Join(dir, name), strings.Repeat(name, 40))
	}
	if err := os.MkdirAll(paths.Manifest, 0o750); err != nil {
		t.Fatal(err)
	}
	if err := WriteManifest(paths); err == nil {
		t.Fatal("expected WriteManifest to fail when manifest path is a directory")
	}

	paths.Manifest = filepath.Join(dir, "ok-manifest.json")
	if err := WriteManifest(paths); err != nil {
		t.Fatalf("WriteManifest returned error: %v", err)
	}
	if err := os.Remove(paths.Checksums); err != nil {
		t.Fatal(err)
	}
	if err := CheckManifest(paths); err == nil {
		t.Fatal("expected CheckManifest to fail when checksums file is missing")
	}
}

func TestSanitizePackagedSkillContentKeepsBinaryFiles(t *testing.T) {
	raw := []byte("ADR-001 binary bytes")
	got := sanitizePackagedSkillContent("assets/diagram.png", raw)
	if string(got) != string(raw) {
		t.Fatalf("expected binary file content untouched, got %q", string(got))
	}
}

func TestPackageRejectsInvalidOptionsAndBlockedOutDir(t *testing.T) {
	dir := t.TempDir()
	if err := Package(Options{}); err == nil {
		t.Fatal("expected Package to reject empty options")
	}
	if err := Package(Options{
		SourceDir: filepath.Join(dir, "missing"),
		OutDir:    dir,
		Name:      "rgb-specialist",
		Version:   "v0.1",
	}); err == nil {
		t.Fatal("expected Package to reject missing source dir")
	}

	srcDir := filepath.Join(dir, "src")
	writeTestFile(t, filepath.Join(srcDir, "SKILL.md"), "# Test\n")
	blocker := filepath.Join(dir, "blocker")
	writeTestFile(t, blocker, "file")
	if err := Package(Options{
		SourceDir: srcDir,
		OutDir:    blocker,
		Name:      "rgb-specialist",
		Version:   "v0.1",
	}); err == nil {
		t.Fatal("expected Package to fail when OutDir is a file")
	}

	outDir := filepath.Join(dir, "out")
	if err := os.MkdirAll(filepath.Join(outDir, "rgb-specialist-v0.1.zip"), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := Package(Options{
		SourceDir: srcDir,
		OutDir:    outDir,
		Name:      "rgb-specialist",
		Version:   "v0.1",
	}); err == nil {
		t.Fatal("expected Package to fail when destination zip path is a directory")
	}
}
