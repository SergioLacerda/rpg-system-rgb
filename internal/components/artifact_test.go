package components

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeArtifactFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestReleaseArtifactRoundTripAndTampering(t *testing.T) {
	dir := t.TempDir()
	writeArtifactFile(t, filepath.Join(dir, "a.pdf"), "content")
	artifact, line, err := DescribeReleaseArtifact(dir, "a.pdf")
	if err != nil {
		t.Fatal(err)
	}
	manifest, sums := filepath.Join(dir, "manifest.json"), filepath.Join(dir, "SHA256SUMS")
	if err := WriteReleaseMetadata(manifest, sums, []ReleaseArtifact{artifact}, line); err != nil {
		t.Fatal(err)
	}
	expected := []string{"a.pdf"}
	if err := VerifyReleaseArtifacts(dir, expected, []ReleaseArtifact{artifact}, 1); err != nil {
		t.Fatal(err)
	}
	if err := VerifyChecksumFile(sums, dir); err != nil {
		t.Fatal(err)
	}

	wrongSize, noSum := artifact, artifact
	wrongSize.Bytes++
	noSum.SHA256 = ""
	for want, artifacts := range map[string][]ReleaseArtifact{
		"manifest missing artifacts":   nil,
		"invalid artifact metadata":    {noSum},
		"manifest byte count mismatch": {wrongSize},
	} {
		if err := VerifyReleaseArtifacts(dir, expected, artifacts, 1); err == nil || !strings.Contains(err.Error(), want) {
			t.Fatalf("expected %q, got %v", want, err)
		}
	}
	if err := VerifyReleaseArtifacts(dir, expected, []ReleaseArtifact{artifact}, 1000); err == nil {
		t.Fatal("expected an artifact under minBytes to fail")
	}

	writeArtifactFile(t, filepath.Join(dir, "a.pdf"), "altered")
	if err := VerifyReleaseArtifacts(dir, expected, []ReleaseArtifact{artifact}, 1); err == nil || !strings.Contains(err.Error(), "manifest checksum mismatch") {
		t.Fatalf("expected manifest checksum mismatch, got %v", err)
	}
	if err := VerifyChecksumFile(sums, dir); err == nil || !strings.Contains(err.Error(), "checksum mismatch: a.pdf") {
		t.Fatalf("expected checksum mismatch, got %v", err)
	}
	if err := os.Remove(filepath.Join(dir, "a.pdf")); err != nil {
		t.Fatal(err)
	}
	if err := VerifyReleaseArtifacts(dir, expected, []ReleaseArtifact{artifact}, 1); err == nil {
		t.Fatal("expected a deleted artifact to fail")
	}
}

func TestReleaseMetadataErrors(t *testing.T) {
	dir := t.TempDir()
	missing := filepath.Join(dir, "missing", "file")
	good := filepath.Join(dir, "good")
	if _, _, err := DescribeReleaseArtifact(dir, "missing.pdf"); err == nil {
		t.Fatal("expected a missing artifact to fail")
	}
	if err := WriteReleaseMetadata(missing, good, nil, ""); err == nil {
		t.Fatal("expected an unwritable manifest to fail")
	}
	if err := WriteReleaseMetadata(good, missing, nil, ""); err == nil {
		t.Fatal("expected an unwritable checksum file to fail")
	}
	if err := WriteReleaseMetadata(good, good, func() {}, ""); err == nil {
		t.Fatal("expected an unencodable manifest to fail")
	}
}

func TestVerifyChecksumFileRejectsInvalidFiles(t *testing.T) {
	dir := t.TempDir()
	sums := filepath.Join(dir, "SHA256SUMS")
	if err := VerifyChecksumFile(sums, dir); err == nil {
		t.Fatal("expected a missing checksum file to fail")
	}
	for _, content := range []string{"", "only-one-field", "deadbeef  missing.zip"} {
		writeArtifactFile(t, sums, content)
		if err := VerifyChecksumFile(sums, dir); err == nil {
			t.Fatalf("expected checksum file %q to fail", content)
		}
	}
}

func TestExpectedPDFFilesAndHeader(t *testing.T) {
	locales := SupportedPDFLocales()
	if len(locales) != 2 || locales[0] != "en" || locales[1] != "pt-br" {
		t.Fatalf("unexpected locales: %v", locales)
	}
	files := ExpectedPDFFiles("rgb", "v2.0")
	if len(files) != 4 || files[0] != "rgb-latest-en.pdf" || files[3] != "rgb-v2.0-pt-br.pdf" {
		t.Fatalf("unexpected PDF files: %v", files)
	}
	if !HasPDFHeader([]byte("%PDF-1.7")) || HasPDFHeader([]byte("HTML")) {
		t.Fatal("unexpected HasPDFHeader result")
	}
}
