package tooling

import (
	"errors"
	"fmt"
	"image"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/SergioLacerda/rpg-system-rgb/internal/components"
)

var chapterOpenerRE = regexp.MustCompile(`^(CHAPTER|CAPÍTULO)\s+[0-9]+$`)
var indexPageNumberRE = regexp.MustCompile(`\b\d+\b`)
var alphaRE = regexp.MustCompile(`[[:alpha:]]`)

func validateReleaseArtifactEditorialWithInspector(paths ReleaseArtifactPaths, inspector pdfInspector) (err error) {
	tmpDir, err := os.MkdirTemp("", "rgb-pdf-check-*")
	if err != nil {
		return err
	}
	defer func() {
		if rmErr := os.RemoveAll(tmpDir); rmErr != nil && err == nil {
			err = rmErr
		}
	}()

	for _, locale := range components.SupportedPDFLocales() {
		if err := validateLocaleEditorialPages(paths, tmpDir, locale, inspector); err != nil {
			return err
		}
	}
	return validateRasterizedPages(tmpDir)
}

func validateLocaleEditorialPages(paths ReleaseArtifactPaths, tmpDir, locale string, inspector pdfInspector) error {
	pdf := filepath.Join(paths.PublicDir, fmt.Sprintf("%s-%s-%s.pdf", paths.Basename, paths.Version, locale))
	pages, err := inspector.pageCount(pdf)
	if err != nil {
		return err
	}
	tocWindow := min(pages, 6)
	if err := validatePDFTOC(pdf, filepath.Join(tmpDir, locale+".txt"), tocWindow, inspector); err != nil {
		return err
	}
	if err := validatePDFPublicContent(pdf, filepath.Join(tmpDir, locale+"-public.txt"), pages, paths.Version, inspector); err != nil {
		return err
	}
	if err := validatePDFLinks(pdf, filepath.Join(tmpDir, locale+"-links"), tocWindow, inspector); err != nil {
		return err
	}
	if err := inspector.checkLinkTargets(pdf); err != nil {
		return err
	}
	prefix := filepath.Join(tmpDir, locale+"-page")
	return rasterizeEditorialSamples(pdf, prefix, pages, inspector)
}

func rasterizeEditorialSamples(pdf, prefix string, pages int, inspector pdfInspector) error {
	if err := inspector.rasterize(pdf, prefix, 1, min(pages, 8)); err != nil {
		return err
	}
	if pages > 12 {
		mid := pages / 2
		if err := inspector.rasterize(pdf, prefix+"-mid", mid, mid); err != nil {
			return err
		}
	}
	if pages > 8 {
		return inspector.rasterize(pdf, prefix+"-tail", max(9, pages-1), pages)
	}
	return nil
}

func validatePDFTOC(pdf, textPath string, lastPage int, inspector pdfInspector) error {
	if _, err := inspector.run("pdftotext", "-layout", "-f", "1", "-l", strconv.Itoa(lastPage), pdf, textPath); err != nil {
		return err
	}
	text, err := os.ReadFile(textPath) //nolint:gosec // G304: temporary path created by this process.
	if err != nil {
		return err
	}
	if regexp.MustCompile(`(^|\s)0\s*$`).Match(text) {
		return fmt.Errorf("::error::%s contains a page-zero table-of-contents entry", pdf)
	}
	return nil
}

func validatePDFPublicContent(pdf, textPath string, pageCount int, version string, inspector pdfInspector) error {
	text, err := inspector.extractText(pdf, textPath)
	if err != nil {
		return err
	}
	if containsPublicEngineeringReference(text) {
		return fmt.Errorf("::error::%s contains engineering-only ADR content", pdf)
	}
	if err := validateChapterOpenersRecto(pdf, text); err != nil {
		return err
	}
	return validateBookIndexReferences(pdf, text, pageCount, version)
}

func validatePDFLinks(pdf, outputPrefix string, lastPage int, inspector pdfInspector) error {
	links, err := inspector.countLinks(pdf, outputPrefix, lastPage)
	if err != nil {
		return err
	}
	if links == 0 {
		return fmt.Errorf("::error::%s has no extractable TOC links on the critical pages", pdf)
	}
	return nil
}

func containsPublicEngineeringReference(text string) bool {
	return components.ContainsPublicEngineeringReference(text)
}

func validateChapterOpenersRecto(pdf, text string) error {
	for pageNumber, page := range strings.Split(text, "\f") {
		if !pageHasChapterOpener(page) {
			continue
		}
		physicalPage := pageNumber + 1
		if physicalPage%2 == 0 {
			return fmt.Errorf("::error::%s has a chapter opener on verso page %d", pdf, physicalPage)
		}
	}
	return nil
}

func pageHasChapterOpener(page string) bool {
	for index, line := range strings.Split(page, "\n") {
		if index >= 12 {
			return false
		}
		if chapterOpenerRE.MatchString(strings.TrimSpace(line)) {
			return true
		}
	}
	return false
}

func validateBookIndexReferences(pdf, text string, pageCount int, version string) error {
	indexPage, ok := extractBookIndexPage(text)
	if !ok {
		return fmt.Errorf("::error::%s is missing a generated book index", pdf)
	}
	entries := 0
	for _, line := range strings.Split(indexPage, "\n") {
		if !isBookIndexEntryLine(line, version) {
			continue
		}
		entries++
		if err := validateBookIndexEntryPageNumbers(pdf, line, pageCount); err != nil {
			return err
		}
	}
	if entries == 0 {
		return fmt.Errorf("::error::%s has no extractable book-index entries", pdf)
	}
	return nil
}

func validateBookIndexEntryPageNumbers(pdf, line string, pageCount int) error {
	for _, match := range indexPageNumberRE.FindAllString(line, -1) {
		page, err := strconv.Atoi(match)
		if err != nil || page < 1 || page > pageCount {
			return fmt.Errorf("::error::%s contains an orphaned book-index reference to page %s", pdf, match)
		}
	}
	return nil
}

func extractBookIndexPage(text string) (string, bool) {
	pages := strings.Split(text, "\f")
	for i := len(pages) - 1; i >= 0; i-- {
		if pageHasBookIndexHeading(pages[i]) {
			return pages[i], true
		}
	}
	return "", false
}

func pageHasBookIndexHeading(page string) bool {
	for index, line := range strings.Split(page, "\n") {
		if index >= 12 {
			return false
		}
		trimmed := strings.TrimSpace(line)
		if trimmed == "Index" || trimmed == "Índice remissivo" {
			return true
		}
	}
	return false
}

func isBookIndexEntryLine(line, version string) bool {
	trimmed := strings.TrimSpace(line)
	if trimmed == "" || strings.Contains(trimmed, "RGB SYSTEM") {
		return false
	}
	if isVersionFooterLine(trimmed, version) {
		return false
	}
	if trimmed == "Index" || trimmed == "Índice remissivo" {
		return false
	}
	return alphaRE.MatchString(trimmed)
}

func isVersionFooterLine(trimmed, version string) bool {
	if version == "" {
		return false
	}
	return strings.HasPrefix(trimmed, version) || strings.HasSuffix(trimmed, version)
}

func validateRasterizedPages(root string) error {
	pngs, err := filepath.Glob(filepath.Join(root, "*-page-*.png"))
	if err != nil {
		return err
	}
	if len(pngs) == 0 {
		return errors.New("no rasterized PDF pages found")
	}
	for _, path := range pngs {
		if err := validateRasterPNG(path); err != nil {
			return err
		}
	}
	return nil
}

func validateRasterPNG(path string) error {
	imageData, err := decodePNG(path)
	if err != nil {
		return err
	}
	return validateRasterImage(filepath.Base(path), imageData)
}

func validateRasterImage(name string, imageData image.Image) error {
	bounds := imageData.Bounds()
	width := bounds.Dx()
	height := bounds.Dy()
	if width <= 0 || height <= 0 {
		return fmt.Errorf("%s appears blank or missing readable text", name)
	}

	avg, readableRatio, veryLightRatio := rasterLuminanceStats(imageData)
	if skipsRasterEdgeChecks(name, avg, readableRatio, veryLightRatio) {
		return nil
	}
	if err := validateRasterReadability(name, avg, readableRatio, veryLightRatio); err != nil {
		return err
	}

	margin := max(4, min(width, height)*2/100)
	if rasterEdgeDarkRatio(imageData, margin) > 0.015 {
		return fmt.Errorf("%s has excessive dark marks near page edges", name)
	}
	return nil
}

func skipsRasterEdgeChecks(name string, avg, readableRatio, veryLightRatio float64) bool {
	return isReadableDarkCover(name, avg, veryLightRatio) || isIntentionalBlankVerso(name, readableRatio, veryLightRatio)
}

func validateRasterReadability(name string, avg, readableRatio, veryLightRatio float64) error {
	if isTooDarkForContent(avg, veryLightRatio) {
		return fmt.Errorf("%s appears too dark for editorial PDF output", name)
	}
	if readableRatio < 0.003 {
		return fmt.Errorf("%s appears blank or missing readable text", name)
	}
	return nil
}

func isReadableDarkCover(name string, avg, veryLightRatio float64) bool {
	return isCoverRaster(name) && avg < 80 && veryLightRatio >= 0.001
}

func isTooDarkForContent(avg, veryLightRatio float64) bool {
	return avg < 180 || veryLightRatio < 0.55
}

func isIntentionalBlankVerso(name string, readableRatio, veryLightRatio float64) bool {
	page, ok := rasterPageNumber(name)
	return ok && page%2 == 0 && readableRatio < 0.003 && veryLightRatio > 0.98
}

func isCoverRaster(name string) bool {
	return strings.HasSuffix(name, "-page-001.png")
}

func rasterLuminanceStats(imageData image.Image) (float64, float64, float64) {
	bounds := imageData.Bounds()
	var total, readableMarks, veryLight int64
	var lumaTotal float64
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			luma := luminance(imageData.At(x, y).RGBA())
			lumaTotal += luma
			total++
			if luma < 180 {
				readableMarks++
			}
			if luma > 210 {
				veryLight++
			}
		}
	}
	return lumaTotal / float64(total), float64(readableMarks) / float64(total), float64(veryLight) / float64(total)
}

func rasterEdgeDarkRatio(imageData image.Image, margin int) float64 {
	horizontalTotal, horizontalDark := rasterHorizontalEdgeStats(imageData, margin)
	verticalTotal, verticalDark := rasterVerticalEdgeStats(imageData, margin)
	return float64(horizontalDark+verticalDark) / float64(horizontalTotal+verticalTotal)
}

func rasterHorizontalEdgeStats(imageData image.Image, margin int) (int64, int64) {
	bounds := imageData.Bounds()
	var total, dark int64
	for x := bounds.Min.X; x < bounds.Max.X; x++ {
		for y := 0; y < margin; y++ {
			if luminance(imageData.At(x, bounds.Min.Y+y).RGBA()) < 120 {
				dark++
			}
			if luminance(imageData.At(x, bounds.Max.Y-1-y).RGBA()) < 120 {
				dark++
			}
			total += 2
		}
	}
	return total, dark
}

func rasterVerticalEdgeStats(imageData image.Image, margin int) (int64, int64) {
	bounds := imageData.Bounds()
	var total, dark int64
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := 0; x < margin; x++ {
			if luminance(imageData.At(bounds.Min.X+x, y).RGBA()) < 120 {
				dark++
			}
			if luminance(imageData.At(bounds.Max.X-1-x, y).RGBA()) < 120 {
				dark++
			}
			total += 2
		}
	}
	return total, dark
}

func luminance(r, g, b, _ uint32) float64 {
	rr := float64(r >> 8)
	gg := float64(g >> 8)
	bb := float64(b >> 8)
	return (rr*299 + gg*587 + bb*114) / 1000
}
