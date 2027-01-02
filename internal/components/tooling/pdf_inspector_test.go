package tooling

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func withFakePDFTools(t *testing.T, runner func(name string, args ...string) ([]byte, error)) {
	t.Helper()
	originalLookPath := lookPath
	t.Cleanup(func() { lookPath = originalLookPath })
	lookPath = func(name string) (string, error) { return "/fake/bin/" + name, nil }

	originalRunner := runExternalCommand
	t.Cleanup(func() { runExternalCommand = originalRunner })
	runExternalCommand = runner
}

func TestExtractPDFTextCommandFailure(t *testing.T) {
	withFakePDFTools(t, func(name string, _ ...string) ([]byte, error) {
		return nil, fmt.Errorf("%s failed", name)
	})
	if _, err := extractPDFText("doc.pdf", filepath.Join(t.TempDir(), "out.txt")); err == nil {
		t.Fatal("expected pdftotext failure to propagate")
	}
}

func TestCountPDFLinksCommandFailure(t *testing.T) {
	withFakePDFTools(t, func(name string, _ ...string) ([]byte, error) {
		return nil, fmt.Errorf("%s failed", name)
	})
	if _, err := countPDFLinks("doc.pdf", filepath.Join(t.TempDir(), "links")); err == nil {
		t.Fatal("expected pdftohtml failure to propagate")
	}
}

func TestDecodePNGInvalidFile(t *testing.T) {
	dir := t.TempDir()
	bad := filepath.Join(dir, "not-a-png.png")
	if err := os.WriteFile(bad, []byte("not a png"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := decodePNG(bad); err == nil {
		t.Fatal("expected invalid PNG to fail decoding")
	}
	if _, err := decodePNG(filepath.Join(dir, "missing.png")); err == nil {
		t.Fatal("expected missing PNG file to fail")
	}
}

func TestCheckPDFLinkTargetsValidation(t *testing.T) {
	withFakePDFTools(t, func(name string, args ...string) ([]byte, error) {
		if name == "pdfinfo" && len(args) > 0 && args[0] == "-url" {
			return []byte("Page  Type          URL\n   1  Annotation    #page-core-index\n   2  Annotation    https://github.com/SergioLacerda/rpg-system-rgb\n   3  Annotation    mailto:test@example.com\n"), nil
		}
		return nil, fmt.Errorf("unexpected %s %v", name, args)
	})
	if err := CheckPDFLinkTargets("ok.pdf"); err != nil {
		t.Fatalf("expected internal, https, and mailto targets to pass, got %v", err)
	}

	withFakePDFTools(t, func(name string, args ...string) ([]byte, error) {
		if name == "pdfinfo" && len(args) > 0 && args[0] == "-url" {
			return []byte("Page  Type          URL\n   7  Annotation    file:///home/user/book.html\n   8  Annotation    combat/damage.html\n"), nil
		}
		return nil, fmt.Errorf("unexpected %s %v", name, args)
	})
	err := CheckPDFLinkTargets("bad.pdf")
	if err == nil || !strings.Contains(err.Error(), "disallowed PDF link target(s)") || !strings.Contains(err.Error(), "file:///home/user/book.html") {
		t.Fatalf("expected disallowed link target error, got %v", err)
	}

	withFakePDFTools(t, func(_ string, _ ...string) ([]byte, error) {
		return nil, fmt.Errorf("pdfinfo failed")
	})
	if err := CheckPDFLinkTargets("err.pdf"); err == nil {
		t.Fatal("expected pdfinfo failure to propagate")
	}
}
