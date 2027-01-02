package publication

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/SergioLacerda/rpg-system-rgb/internal/components"
)

// CheckOptions configures publication artifact validation.
type CheckOptions struct {
	LibraryDir string
	PublicDir  string
	Basename   string
	Version    string
}

// Check validates the generated site and RGB downloads at a smoke-test level.
func Check(options CheckOptions) error {
	if options.LibraryDir == "" || options.PublicDir == "" || options.Basename == "" || options.Version == "" {
		return fmt.Errorf("library, public-dir, basename, and version are required")
	}
	for _, path := range expectedCheckTargets(options) {
		if err := requireFile(path); err != nil {
			return err
		}
	}
	return nil
}

func expectedCheckTargets(options CheckOptions) []string {
	targets := []string{
		filepath.Join(options.LibraryDir, "index.html"),
		filepath.Join(options.LibraryDir, "en", "library", "index.html"),
		filepath.Join(options.LibraryDir, "library", "index.html"),
	}
	for _, name := range components.ExpectedPDFFiles(options.Basename, options.Version) {
		targets = append(targets, filepath.Join(options.PublicDir, name))
	}
	return targets
}

func requireFile(path string) error {
	info, err := os.Stat(path)
	if err != nil {
		return fmt.Errorf("missing publication artifact: %s", path)
	}
	if info.IsDir() || info.Size() == 0 {
		return fmt.Errorf("invalid publication artifact: %s", path)
	}
	return nil
}
