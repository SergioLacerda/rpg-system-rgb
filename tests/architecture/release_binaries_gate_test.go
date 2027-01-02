package architecture

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Release binaries stay out of git (ADR-023): skill packages are rebuilt into
// the disposable build root and PDFs are fetched from a GitHub Release.

func readRepoFile(t *testing.T, name string) string {
	t.Helper()
	body, err := os.ReadFile(filepath.Join(repoRoot(t), filepath.FromSlash(name)))
	if err != nil {
		t.Fatal(err)
	}
	return string(body)
}

func requireSnippets(t *testing.T, name string, snippets ...string) {
	t.Helper()
	body := readRepoFile(t, name)
	for _, snippet := range snippets {
		if !strings.Contains(body, snippet) {
			t.Errorf("%s missing %q", name, snippet)
		}
	}
}

func TestSkillArtifactsAreBuildOutput(t *testing.T) {
	requireSnippets(t, "Makefile",
		"SKILL_PUBLIC_DIR ?= $(BUILD_DIR)/downloads",
		"SKILL_MANIFEST ?= $(SKILL_PUBLIC_DIR)/",
		"SKILL_CHECKSUMS ?= $(SKILL_PUBLIC_DIR)/",
		"MAKER_SKILL_MANIFEST ?= $(SKILL_PUBLIC_DIR)/",
		"MAKER_SKILL_CHECKSUMS ?= $(SKILL_PUBLIC_DIR)/",
	)
	requireSnippets(t, "make/docs.mk", `--out "$(SKILL_PUBLIC_DIR)"`)
	requireSnippets(t, "make/release.mk",
		`--public-dir "$(SKILL_PUBLIC_DIR)"`,
		"release-skill-check: skill-package FORCE",
	)
}

func TestPDFGatesFetchTheReleaseFirst(t *testing.T) {
	requireSnippets(t, "Makefile", "PDF_RELEASE_TAG ?= pdf-core-$(PDF_VERSION)")
	requireSnippets(t, "make/docs.mk", "docs-check: pdf-fetch FORCE")
	requireSnippets(t, "make/release.mk", "pdf-editorial-check: pdf-fetch FORCE")
	requireSnippets(t, ".gitignore", "generated/downloads/*.pdf\n")
}

func TestDownloadsBaselineHoldsNoSkillArtifacts(t *testing.T) {
	for _, pattern := range []string{"*.zip", "*-skill-manifest.json", "rgb-specialist-SHA256SUMS", "rgb-maker-SHA256SUMS"} {
		matches, err := filepath.Glob(filepath.Join(repoRoot(t), "generated", "downloads", pattern))
		if err != nil {
			t.Fatal(err)
		}
		if len(matches) != 0 {
			t.Errorf("generated/downloads must not hold %s, found %v", pattern, matches)
		}
	}
}
