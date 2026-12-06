package tooling

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func setupSupplyChainFixture(t *testing.T) SupplyChainPaths {
	t.Helper()
	dir := t.TempDir()
	pub := filepath.Join(dir, "downloads")
	if err := os.MkdirAll(pub, 0o750); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{
		"rgb-latest-en.pdf", "rgb-v2.0-en.pdf",
		"rgb-latest-pt-br.pdf", "rgb-v2.0-pt-br.pdf",
		"rgb-release-manifest.json", "SHA256SUMS",
		"rgb-v2.0-en.pdf.sha256", "rgb-v2.0-pt-br.pdf.sha256",
	} {
		if err := os.WriteFile(filepath.Join(pub, name), []byte("%PDF-1.7 "+name), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	pinFile := filepath.Join(dir, "illusionist-kit.env")
	pin := "ILLUSIONIST_KIT_VERSION=\"rgb-site-v1.1.0\"\nILLUSIONIST_KIT_DIGEST=\"" + strings.Repeat("a", 64) + "\"\n"
	if err := os.WriteFile(pinFile, []byte(pin), 0o644); err != nil {
		t.Fatal(err)
	}
	printManifest := filepath.Join(dir, "print.json")
	if err := os.WriteFile(printManifest, []byte(`{"schema":"illusionist.print-manifest/v1"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	return SupplyChainPaths{
		PublicDir:     pub,
		Basename:      "rgb",
		Version:       "v2.0",
		Manifest:      filepath.Join(pub, "rgb-release-manifest.json"),
		Checksums:     filepath.Join(pub, "SHA256SUMS"),
		SBOM:          filepath.Join(pub, "rgb-v2.0-sbom.spdx.json"),
		Provenance:    filepath.Join(pub, "rgb-v2.0-provenance.json"),
		KitPinFile:    pinFile,
		PrintManifest: printManifest,
	}
}

func fakeSupplyChainRunner(weasyVersion string) func(string, ...string) ([]byte, error) {
	return func(name string, args ...string) ([]byte, error) {
		switch {
		case name == "git" && len(args) > 0 && args[0] == "rev-parse":
			return []byte("deadbeef\n"), nil
		case name == "git" && len(args) > 0 && args[0] == "diff":
			return nil, nil
		case strings.HasSuffix(name, "weasyprint"):
			if weasyVersion == "" {
				return nil, fmt.Errorf("missing weasyprint")
			}
			return []byte(weasyVersion + "\n"), nil
		case name == "pkg-config":
			return []byte("1.2.3\n"), nil
		default:
			return nil, fmt.Errorf("unexpected %s %v", name, args)
		}
	}
}

func TestWriteAndCheckReleaseSupplyChainRoundTrip(t *testing.T) {
	paths := setupSupplyChainFixture(t)
	withFakePDFTools(t, fakeSupplyChainRunner("WeasyPrint version 62.3"))

	if err := WriteReleaseSupplyChain(paths); err != nil {
		t.Fatalf("WriteReleaseSupplyChain failed: %v", err)
	}
	if err := CheckReleaseSupplyChain(paths); err != nil {
		t.Fatalf("CheckReleaseSupplyChain failed: %v", err)
	}
}

func TestCheckReleaseSupplyChainRejectsTamperedPDFDigest(t *testing.T) {
	paths := setupSupplyChainFixture(t)
	withFakePDFTools(t, fakeSupplyChainRunner("WeasyPrint version 62.3"))
	if err := WriteReleaseSupplyChain(paths); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(paths.PublicDir, "rgb-v2.0-en.pdf"), []byte("%PDF-1.7 tampered"), 0o644); err != nil {
		t.Fatal(err)
	}
	err := CheckReleaseSupplyChain(paths)
	if err == nil || !strings.Contains(err.Error(), "SBOM SHA256 mismatch") {
		t.Fatalf("expected SBOM SHA256 mismatch, got %v", err)
	}
}

func TestWriteReleaseSupplyChainFailsFastWithoutWeasyPrintOrPrintManifest(t *testing.T) {
	paths := setupSupplyChainFixture(t)
	withFakePDFTools(t, fakeSupplyChainRunner(""))
	if err := WriteReleaseSupplyChain(paths); err == nil || !strings.Contains(err.Error(), "renderer.weasyprint") {
		t.Fatalf("expected WriteReleaseSupplyChain to fail fast without weasyprint, got %v", err)
	}

	paths = setupSupplyChainFixture(t)
	paths.PrintManifest = ""
	withFakePDFTools(t, fakeSupplyChainRunner("WeasyPrint version 62.3"))
	if err := WriteReleaseSupplyChain(paths); err == nil || !strings.Contains(err.Error(), "print_manifest") {
		t.Fatalf("expected WriteReleaseSupplyChain to fail fast without print_manifest, got %v", err)
	}
}

func TestCheckReleaseSupplyChainRejectsKitPinDriftAndClobberedProvenance(t *testing.T) {
	paths := setupSupplyChainFixture(t)
	withFakePDFTools(t, fakeSupplyChainRunner("WeasyPrint version 62.3"))
	if err := WriteReleaseSupplyChain(paths); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(paths.Provenance)
	if err != nil {
		t.Fatal(err)
	}
	clobbered := strings.Replace(string(raw), "WeasyPrint version 62.3", "unavailable", 1)
	if err := os.WriteFile(paths.Provenance, []byte(clobbered), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := CheckReleaseSupplyChain(paths); err == nil || !strings.Contains(err.Error(), "renderer.weasyprint") {
		t.Fatalf("expected clobbered renderer.weasyprint failure, got %v", err)
	}

	paths = setupSupplyChainFixture(t)
	if err := WriteReleaseSupplyChain(paths); err != nil {
		t.Fatal(err)
	}
	drifted := "ILLUSIONIST_KIT_VERSION=\"rgb-site-v9.9.9\"\nILLUSIONIST_KIT_DIGEST=\"" + strings.Repeat("b", 64) + "\"\n"
	if err := os.WriteFile(paths.KitPinFile, []byte(drifted), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := CheckReleaseSupplyChain(paths); err == nil || !strings.Contains(err.Error(), "does not match") {
		t.Fatalf("expected kit pin drift failure, got %v", err)
	}
}

func TestSupplyChainValidationErrors(t *testing.T) {
	if err := WriteReleaseSupplyChain(SupplyChainPaths{}); err == nil {
		t.Fatal("expected empty paths to fail WriteReleaseSupplyChain")
	}
	if err := CheckReleaseSupplyChain(SupplyChainPaths{}); err == nil {
		t.Fatal("expected empty paths to fail CheckReleaseSupplyChain")
	}

	paths := setupSupplyChainFixture(t)
	if err := CheckReleaseSupplyChain(paths); err == nil {
		t.Fatal("expected missing SBOM/provenance files to fail")
	}

	withFakePDFTools(t, fakeSupplyChainRunner("WeasyPrint version 62.3"))
	if err := WriteReleaseSupplyChain(paths); err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		name  string
		setup func(SupplyChainPaths)
	}{
		{"invalid SBOM JSON", func(p SupplyChainPaths) { _ = os.WriteFile(p.SBOM, []byte("{"), 0o644) }},
		{"wrong SPDX version", func(p SupplyChainPaths) { _ = os.WriteFile(p.SBOM, []byte(`{"spdxVersion":"SPDX-1.0"}`), 0o644) }},
		{"SBOM missing files", func(p SupplyChainPaths) {
			_ = os.WriteFile(p.SBOM, []byte(`{"spdxVersion":"SPDX-2.3","files":[]}`), 0o644)
		}},
		{"SBOM entry missing sha", func(p SupplyChainPaths) {
			_ = os.WriteFile(p.SBOM, []byte(`{"spdxVersion":"SPDX-2.3","files":[{"fileName":"rgb-v2.0-en.pdf"}]}`), 0o644)
		}},
		{"invalid provenance JSON", func(p SupplyChainPaths) { _ = os.WriteFile(p.Provenance, []byte("{"), 0o644) }},
		{"wrong provenance schema", func(p SupplyChainPaths) { _ = os.WriteFile(p.Provenance, []byte(`{"schema":"wrong"}`), 0o644) }},
		{"wrong provenance tag", func(p SupplyChainPaths) {
			_ = os.WriteFile(p.Provenance, []byte(`{"schema":"rgb-system-release-provenance/0.1","git_tag":"v9.9"}`), 0o644)
		}},
		{"missing kit digest in provenance", func(p SupplyChainPaths) {
			_ = os.WriteFile(p.Provenance, []byte(`{"schema":"rgb-system-release-provenance/0.1","git_tag":"v2.0"}`), 0o644)
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			p := setupSupplyChainFixture(t)
			withFakePDFTools(t, fakeSupplyChainRunner("WeasyPrint version 62.3"))
			if err := WriteReleaseSupplyChain(p); err != nil {
				t.Fatal(err)
			}
			tc.setup(p)
			if err := CheckReleaseSupplyChain(p); err == nil {
				t.Fatalf("expected %s to fail", tc.name)
			}
		})
	}

	if _, _, err := readKitPin(filepath.Join(t.TempDir(), "missing.env")); err == nil {
		t.Fatal("expected missing kit pin file to fail")
	}
	badPin := filepath.Join(t.TempDir(), "bad.env")
	_ = os.WriteFile(badPin, []byte("# comment\nINVALID_LINE\nILLUSIONIST_KIT_VERSION=v1\n"), 0o644)
	if _, _, err := readKitPin(badPin); err == nil {
		t.Fatal("expected incomplete kit pin file to fail")
	}
}
