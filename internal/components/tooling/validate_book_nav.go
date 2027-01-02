package tooling

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var bookNavPageRE = regexp.MustCompile(`page:\s*([^\s,}]+)`)

// ValidateBookNav verifies that docs/core/book.nav.yml lists every canonical
// Markdown file under docs/core/en and docs/core/PT-br without duplicates or
// missing targets.
func ValidateBookNav(repoRoot string) error {
	navPath := filepath.Join(repoRoot, "docs", "core", "book.nav.yml")
	raw, err := os.ReadFile(navPath) //nolint:gosec // G304: repository-relative nav file under validated repoRoot.
	if err != nil {
		return err
	}
	pages, err := parseBookNavPages(string(raw))
	if err != nil {
		return err
	}
	listed, err := validateBookNavPagesExist(repoRoot, pages)
	if err != nil {
		return err
	}
	for _, localeDir := range []string{"en", "PT-br"} {
		if err := ensureAllLocaleDocsListed(repoRoot, localeDir, listed); err != nil {
			return err
		}
	}
	fmt.Printf("book.nav.yml validation passed: %s (%d pages)\n", navPath, len(pages))
	return nil
}

func validateBookNavPagesExist(repoRoot string, pages []string) (map[string]bool, error) {
	listed := make(map[string]bool, len(pages))
	for _, page := range pages {
		listed[page] = true
		for _, localeDir := range []string{"en", "PT-br"} {
			rel := filepath.ToSlash(filepath.Join("docs", "core", localeDir, filepath.FromSlash(page)))
			if err := requireRepoPath(repoRoot, rel, "book.nav.yml", localeDir); err != nil {
				return nil, err
			}
		}
	}
	return listed, nil
}

func parseBookNavPages(content string) ([]string, error) {
	matches := bookNavPageRE.FindAllStringSubmatch(content, -1)
	if len(matches) == 0 {
		return nil, fmt.Errorf("book.nav.yml contains no page entries")
	}
	seen := make(map[string]bool, len(matches))
	pages := make([]string, 0, len(matches))
	for _, match := range matches {
		page := strings.Trim(match[1], `"'`)
		if seen[page] {
			return nil, fmt.Errorf("book.nav.yml contains duplicate page entry: %s", page)
		}
		seen[page] = true
		pages = append(pages, page)
	}
	return pages, nil
}

func ensureAllLocaleDocsListed(repoRoot, localeDir string, listed map[string]bool) error {
	localeRoot := filepath.Join(repoRoot, "docs", "core", localeDir)
	return filepath.WalkDir(localeRoot, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() || filepath.Ext(path) != ".md" {
			return nil
		}
		rel, err := filepath.Rel(localeRoot, path)
		if err != nil {
			return err
		}
		slashRel := filepath.ToSlash(rel)
		if !listed[slashRel] {
			return fmt.Errorf("book.nav.yml missing %s page: %s", localeDir, slashRel)
		}
		return nil
	})
}
