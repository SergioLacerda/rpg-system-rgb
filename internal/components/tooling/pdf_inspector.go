package tooling

import (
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

// CommandRunner is the seam for executing external PDF/CLI tools.
// Production uses osCommandRunner; tests can supply an in-memory adapter.
type CommandRunner interface {
	LookPath(name string) (string, error)
	Run(name string, args ...string) ([]byte, error)
}

type funcCommandRunner struct {
	lookPath func(string) (string, error)
	run      func(string, ...string) ([]byte, error)
}

func (r funcCommandRunner) LookPath(name string) (string, error) {
	return r.lookPath(name)
}

func (r funcCommandRunner) Run(name string, args ...string) ([]byte, error) {
	return r.run(name, args...)
}

func defaultCommandRunner() CommandRunner {
	return funcCommandRunner{lookPath: lookPath, run: runExternalCommand}
}

var rasterPageRE = regexp.MustCompile(`-(\d+)\.png$`)

func validateRequiredPDFTools() error {
	runner := defaultCommandRunner()
	for _, tool := range []string{"pdfinfo", "pdffonts", "pdftotext", "pdftohtml", "pdftoppm"} {
		if _, err := runner.LookPath(tool); err != nil {
			return fmt.Errorf("::error::%s is required for PDF editorial checks", tool)
		}
	}
	return nil
}

func pdfPageCount(pdf string) (int, error) {
	output, err := runCommand("pdfinfo", pdf)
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

func extractPDFText(pdf, outPath string) (string, error) {
	if _, err := runCommand("pdftotext", "-layout", pdf, outPath); err != nil {
		return "", err
	}
	content, err := os.ReadFile(outPath) //nolint:gosec // G304: temporary path created by this process.
	if err != nil {
		return "", err
	}
	return string(content), nil
}

func countPDFLinks(pdf, outputPrefix string) (int, error) {
	if _, err := runCommand("pdftohtml", "-xml", "-i", "-f", "1", "-l", "3", pdf, outputPrefix); err != nil {
		return 0, err
	}
	content, err := os.ReadFile(outputPrefix + ".xml") //nolint:gosec // G304: temporary path created by this process.
	if err != nil {
		return 0, err
	}
	return strings.Count(string(content), "<a href="), nil
}

func rasterizePDF(pdf, outputPrefix string, firstContentPage int) error {
	_, err := runCommand("pdftoppm", "-r", "72", "-f", "1", "-l", strconv.Itoa(firstContentPage), "-png", pdf, outputPrefix)
	return err
}

func decodePNG(path string) (image.Image, error) {
	file, err := os.Open(path) //nolint:gosec // G304: temporary raster path created by this process.
	if err != nil {
		return nil, err
	}
	defer func() {
		_ = file.Close()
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

func runCommand(name string, args ...string) ([]byte, error) {
	return defaultCommandRunner().Run(name, args...)
}

var runExternalCommand = func(name string, args ...string) ([]byte, error) {
	cmd := exec.Command(name, args...) //nolint:gosec // G204: command names are fixed by caller; args are file paths from Make targets.
	output, err := cmd.CombinedOutput()
	if err != nil {
		return output, fmt.Errorf("%s failed: %w\n%s", name, err, string(output))
	}
	return output, nil
}

var lookPath = exec.LookPath
