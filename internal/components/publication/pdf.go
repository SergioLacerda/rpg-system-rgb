package publication

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/SergioLacerda/rpg-system-rgb/internal/components"
)

// PDFOptions configures PDF publication without the retired renderer runtime.
type PDFOptions struct {
	PublicDir string
	Basename  string
	Version   string
	SourceEN  string
	SourcePT  string
}

// PublishPDFs publishes curated PDFs to the stable latest and versioned names.
func PublishPDFs(options PDFOptions) error {
	if options.PublicDir == "" || options.Basename == "" || options.Version == "" {
		return fmt.Errorf("public-dir, basename, and version are required")
	}
	if err := os.MkdirAll(options.PublicDir, 0o750); err != nil {
		return err
	}
	sources := map[string]string{
		"en":    options.SourceEN,
		"pt-br": options.SourcePT,
	}
	for _, locale := range components.SupportedPDFLocales() {
		if err := publishLocalePDF(options, locale, sources[locale]); err != nil {
			return err
		}
	}
	return nil
}

func publishLocalePDF(options PDFOptions, locale, source string) error {
	latest := filepath.Join(options.PublicDir, fmt.Sprintf("%s-latest-%s.pdf", options.Basename, locale))
	versioned := filepath.Join(options.PublicDir, fmt.Sprintf("%s-%s-%s.pdf", options.Basename, options.Version, locale))
	source = resolveLocalePDFSource(source, versioned, latest)
	if !fileExists(source) {
		return fmt.Errorf("missing %s PDF source: %s", locale, source)
	}
	content, err := readValidatedPDF(source)
	if err != nil {
		return err
	}
	if err := writePDFIfChanged(source, latest, content); err != nil {
		return err
	}
	return writePDFIfChanged(source, versioned, content)
}

func resolveLocalePDFSource(source, versioned, latest string) string {
	if source != "" {
		return source
	}
	if fileExists(versioned) {
		return versioned
	}
	return latest
}

func readValidatedPDF(source string) ([]byte, error) {
	content, err := os.ReadFile(source) //nolint:gosec // G304: publication source path is provided by the Make target.
	if err != nil {
		return nil, err
	}
	if !components.HasPDFHeader(content) {
		return nil, fmt.Errorf("%s is not a PDF", source)
	}
	return content, nil
}

func writePDFIfChanged(source, dest string, content []byte) error {
	if filepath.Clean(source) == filepath.Clean(dest) {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(dest), 0o750); err != nil {
		return err
	}
	return os.WriteFile(dest, content, 0o644) //nolint:gosec // G306: public release artifact.
}

func fileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}
