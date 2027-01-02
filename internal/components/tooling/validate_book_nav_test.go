package tooling

import (
	"os"
	"path/filepath"
	"testing"
)

func TestValidateBookNavSuccessAndErrorPaths(t *testing.T) {
	dir := t.TempDir()
	for _, rel := range []string{
		"docs/core/en/README.md",
		"docs/core/PT-br/README.md",
		"docs/core/en/core/rules.md",
		"docs/core/PT-br/core/rules.md",
	} {
		full := filepath.Join(dir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte("# Page\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	nav := filepath.Join(dir, "docs", "core", "book.nav.yml")
	if err := ValidateBookNav(dir); err == nil {
		t.Fatal("expected missing book.nav.yml to fail")
	}

	if err := os.WriteFile(nav, []byte("- { label: { en: Empty }, id: x }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := ValidateBookNav(dir); err == nil {
		t.Fatal("expected empty book.nav.yml to fail")
	}

	if err := os.WriteFile(nav, []byte("- { page: README.md }\n- { page: README.md }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := ValidateBookNav(dir); err == nil {
		t.Fatal("expected duplicate page in book.nav.yml to fail")
	}

	if err := os.WriteFile(nav, []byte("- { page: README.md }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := ValidateBookNav(dir); err == nil {
		t.Fatal("expected unlisted locale doc to fail")
	}

	if err := os.WriteFile(nav, []byte("- { page: README.md }\n- { page: core/rules.md }\n- { page: missing.md }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := ValidateBookNav(dir); err == nil {
		t.Fatal("expected missing target file to fail")
	}

	if err := os.WriteFile(nav, []byte("- { page: README.md }\n- { page: core/rules.md }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := ValidateBookNav(dir); err != nil {
		t.Fatalf("expected valid book.nav.yml to pass, got %v", err)
	}
}
