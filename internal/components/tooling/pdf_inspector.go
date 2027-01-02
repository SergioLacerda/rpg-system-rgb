package tooling

import (
	"context"
	"errors"
	"fmt"
	"image"
	"image/png"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
)

var rasterPageRE = regexp.MustCompile(`-(\d+)\.png$`)

type pdfInspector struct {
	lookPath func(file string) (string, error)
	run      func(name string, args ...string) ([]byte, error)
}

func defaultPDFInspector() pdfInspector {
	return pdfInspector{
		lookPath: exec.LookPath,
		run:      execExternalCommand,
	}
}

func execExternalCommand(name string, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(context.Background(), name, args...) //nolint:gosec // G204: command names are fixed by caller; args are file paths from Make targets.
	output, err := cmd.CombinedOutput()
	if err != nil {
		return output, fmt.Errorf("%s failed: %w\n%s", name, err, string(output))
	}
	return output, nil
}

func (p pdfInspector) validateRequiredTools() error {
	for _, tool := range []string{"pdfinfo", "pdffonts", "pdftotext", "pdftohtml", "pdftoppm"} {
		if _, err := p.lookPath(tool); err != nil {
			return fmt.Errorf("::error::%s is required for PDF editorial checks", tool)
		}
	}
	return nil
}

func (p pdfInspector) pageCount(pdf string) (int, error) {
	output, err := p.run("pdfinfo", pdf)
	if err != nil {
		return 0, err
	}
	return parsePDFPages(output)
}

func parsePDFPages(output []byte) (int, error) {
	for _, line := range strings.Split(string(output), "\n") {
		if strings.HasPrefix(line, "Pages:") {
			value := strings.TrimSpace(strings.TrimPrefix(line, "Pages:"))
			pages, err := strconv.Atoi(value)
			if err != nil {
				return 0, fmt.Errorf("invalid PDF page count %q: %w", value, err)
			}
			return pages, nil
		}
	}
	return 0, errors.New("missing PDF page count")
}

func (p pdfInspector) extractText(pdf, outPath string) (string, error) {
	if _, err := p.run("pdftotext", "-layout", pdf, outPath); err != nil {
		return "", err
	}
	content, err := os.ReadFile(outPath) //nolint:gosec // G304: temporary path created by this process.
	if err != nil {
		return "", err
	}
	return string(content), nil
}

func (p pdfInspector) countLinks(pdf, outputPrefix string, lastPage int) (int, error) {
	if _, err := p.run("pdftohtml", "-xml", "-i", "-f", "1", "-l", strconv.Itoa(lastPage), pdf, outputPrefix); err != nil {
		return 0, err
	}
	content, err := os.ReadFile(outputPrefix + ".xml") //nolint:gosec // G304: temporary path created by this process.
	if err != nil {
		return 0, err
	}
	return strings.Count(string(content), "<a href="), nil
}

func (p pdfInspector) rasterize(pdf, outputPrefix string, firstPage, lastPage int) error {
	_, err := p.run("pdftoppm", "-r", "72", "-f", strconv.Itoa(firstPage), "-l", strconv.Itoa(lastPage), "-png", pdf, outputPrefix)
	return err
}

func decodePNG(path string) (img image.Image, err error) {
	file, err := os.Open(path) //nolint:gosec // G304: temporary raster path created by this process.
	if err != nil {
		return nil, err
	}
	defer func() {
		if closeErr := file.Close(); closeErr != nil && err == nil {
			err = closeErr
		}
	}()
	return png.Decode(file)
}

func rasterPageNumber(name string) (int, bool) {
	match := rasterPageRE.FindStringSubmatch(name)
	if match == nil {
		return 0, false
	}
	page, err := strconv.Atoi(match[1])
	return page, err == nil
}
