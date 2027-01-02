package tooling

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestWriteReleaseArtifactManifestErrorStages(t *testing.T) {
	if err := WriteReleaseArtifactManifest(ReleaseArtifactPaths{}); err == nil {
		t.Fatal("expected invalid release paths to fail")
	}

	dir := t.TempDir()
	publicFile := filepath.Join(dir, "public")
	if err := os.WriteFile(publicFile, []byte("not a dir"), 0o640); err != nil {
		t.Fatal(err)
	}
	if err := WriteReleaseArtifactManifest(ReleaseArtifactPaths{PublicDir: publicFile, Basename: "rgb", Version: "v1", Manifest: filepath.Join(dir, "manifest.json"), Checksums: filepath.Join(dir, "SHA256SUMS")}); err == nil {
		t.Fatal("expected public-dir mkdir failure")
	}

	publicDir := filepath.Join(dir, "downloads")
	paths := ReleaseArtifactPaths{PublicDir: publicDir, Basename: "rgb", Version: "v1", Manifest: filepath.Join(publicDir, "manifest.json"), Checksums: filepath.Join(publicDir, "SHA256SUMS")}
	if err := os.MkdirAll(publicDir, 0o750); err != nil {
		t.Fatal(err)
	}
	for _, name := range expectedReleaseArtifactFiles(paths.Basename, paths.Version) {
		writeTestPDF(t, filepath.Join(publicDir, name), strings.Repeat(name, 80))
	}
	if err := os.Mkdir(filepath.Join(publicDir, "rgb-v1-en.pdf.sha256"), 0o750); err != nil {
		t.Fatal(err)
	}
	if _, _, err := buildReleaseArtifactManifest(paths); err == nil {
		t.Fatal("expected version checksum write failure")
	}
}

func TestReleasePathAndMetadataValidationEdges(t *testing.T) {
	if err := validateReleasePaths(ReleaseArtifactPaths{}); err == nil {
		t.Fatal("expected empty release paths to fail")
	}
	dir := t.TempDir()
	paths := ReleaseArtifactPaths{PublicDir: dir, Basename: "rgb", Version: "v1", Manifest: filepath.Join(dir, "manifest.json"), Checksums: filepath.Join(dir, "SHA256SUMS")}
	if err := validateReleasePaths(paths); err != nil {
		t.Fatal(err)
	}
	if _, _, err := buildReleaseArtifactManifest(paths); err == nil {
		t.Fatal("expected missing release artifacts to fail manifest build")
	}
}

func TestReleasePDFHeaderMetadataAndPageParsing(t *testing.T) {
	dir := t.TempDir()
	missing := filepath.Join(dir, "missing.pdf")
	if err := validatePDFHeader(missing); err == nil {
		t.Fatal("expected missing PDF to fail")
	}
	small := filepath.Join(dir, "small.pdf")
	if err := os.WriteFile(small, []byte("%PDF-"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := validatePDFHeader(small); err == nil {
		t.Fatal("expected small PDF to fail")
	}
	notPDF := filepath.Join(dir, "not.pdf")
	if err := os.WriteFile(notPDF, []byte(strings.Repeat("x", 1200)), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := validatePDFHeader(notPDF); err == nil {
		t.Fatal("expected missing PDF header to fail")
	}
	good := filepath.Join(dir, "good.pdf")
	writeTestPDF(t, good, strings.Repeat("good", 300))
	if err := validatePDFHeader(good); err != nil {
		t.Fatal(err)
	}

	metadata := []byte("Title: RGB\nSubject: Core\nCreator: illusionist rgb-site-v1.2.0\nProducer: WeasyPrint 70.0\nMetadata Stream: yes\nTagged:          yes\nPages: 4\n")
	if err := validatePDFMetadata(good, metadata); err != nil {
		t.Fatal(err)
	}
	for _, output := range [][]byte{
		[]byte("Subject: Core\nCreator: illusionist\nProducer: WeasyPrint 70.0\n"),
		[]byte("Title: RGB\nCreator: illusionist\nProducer: WeasyPrint 70.0\n"),
		[]byte("Title: RGB\nSubject: Core\nCreator: illusionist\n"),
		[]byte("Title: RGB\nSubject: Core\nProducer: WeasyPrint 70.0\nMetadata Stream: yes\nTagged:          yes\n"),
		[]byte("Title: RGB\nSubject: Core\nCreator: illusionist\nProducer: WeasyPrint 70.0\nMetadata Stream: no\nTagged:          yes\n"),
		[]byte("Title: RGB\nSubject: Core\nCreator: illusionist\nProducer: WeasyPrint 70.0\nMetadata Stream: yes\nTagged:          no\n"),
	} {
		if err := validatePDFMetadata(good, output); err == nil {
			t.Fatalf("expected incomplete metadata to fail: %s", output)
		}
	}
	pages, err := parsePDFPages(metadata)
	if err != nil {
		t.Fatal(err)
	}
	if pages != 4 {
		t.Fatalf("pages got %d want 4", pages)
	}
	if _, err := parsePDFPages([]byte("Pages: nope\n")); err == nil {
		t.Fatal("expected invalid page count to fail")
	}
	if _, err := parsePDFPages([]byte("Title: RGB\n")); err == nil {
		t.Fatal("expected missing page count to fail")
	}
}

func TestReleaseManifestHeaderValidation(t *testing.T) {
	paths := ReleaseArtifactPaths{Basename: "rgb", Version: "v1"}
	for _, manifest := range []releaseArtifactManifest{
		{Schema: "wrong", Basename: "rgb", Version: "v1"},
		{Schema: releaseArtifactSchema, Basename: "wrong", Version: "v1"},
		{Schema: releaseArtifactSchema, Basename: "rgb", Version: "wrong"},
	} {
		if err := validateManifestHeader(manifest, paths); err == nil {
			t.Fatalf("expected manifest header %+v to fail", manifest)
		}
	}
}

func TestReleaseFileEqualityAndRasterValidationEdges(t *testing.T) {
	dir := t.TempDir()
	latest := filepath.Join(dir, "latest.pdf")
	versioned := filepath.Join(dir, "versioned.pdf")
	writeTestPDF(t, latest, strings.Repeat("same", 300))
	writeTestPDF(t, versioned, strings.Repeat("same", 300))
	if err := validateEqualFiles(latest, versioned, "en"); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(versioned, []byte("%PDF-different"+strings.Repeat("x", 1200)), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := validateEqualFiles(latest, versioned, "en"); err == nil {
		t.Fatal("expected unequal files to fail")
	}
	if err := validateEqualFiles(filepath.Join(dir, "missing.pdf"), versioned, "en"); err == nil {
		t.Fatal("expected missing latest file to fail")
	}

	if err := validateRasterizedPages(dir); err == nil {
		t.Fatal("expected no rasterized pages to fail")
	}
	pngPath := filepath.Join(dir, "en-page-1.png")
	page := image.NewRGBA(image.Rect(0, 0, 200, 200))
	fill(page, color.RGBA{R: 255, G: 255, B: 255, A: 255})
	for y := 70; y < 130; y++ {
		for x := 50; x < 150; x += 4 {
			page.Set(x, y, color.RGBA{R: 20, G: 20, B: 20, A: 255})
		}
	}
	file, err := os.Create(pngPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(file, page); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
	if err := validateRasterPNG(pngPath); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "bad-page-1.png"), []byte("not png"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := validateRasterPNG(filepath.Join(dir, "bad-page-1.png")); err == nil {
		t.Fatal("expected invalid PNG to fail")
	}
	if err := validateRasterPNG(filepath.Join(dir, "missing-page-1.png")); err == nil {
		t.Fatal("expected missing PNG to fail")
	}
}

func TestCheckReleaseArtifactsWithFakePDFTools(t *testing.T) {
	dir := t.TempDir()
	paths := ReleaseArtifactPaths{
		PublicDir: dir,
		Basename:  "rgb",
		Version:   "v1",
		Manifest:  filepath.Join(dir, "manifest.json"),
		Checksums: filepath.Join(dir, "SHA256SUMS"),
	}
	for _, locale := range []string{"en", "pt-br"} {
		body := strings.Repeat(locale, 600)
		writeTestPDF(t, filepath.Join(dir, fmt.Sprintf("%s-latest-%s.pdf", paths.Basename, locale)), body)
		writeTestPDF(t, filepath.Join(dir, fmt.Sprintf("%s-%s-%s.pdf", paths.Basename, paths.Version, locale)), body)
	}
	if err := WriteReleaseArtifactManifest(paths); err != nil {
		t.Fatal(err)
	}

	insp := newFakePDFInspector(func(name string, args ...string) ([]byte, error) {
		switch name {
		case "pdfinfo":
			if len(args) > 0 && args[0] == "-url" {
				return []byte("Page  Type  URL\n"), nil
			}
			return []byte("Title: RGB\nSubject: Core\nCreator: illusionist rgb-site-v1.2.0\nProducer: WeasyPrint 70.0\nMetadata Stream: yes\nTagged:          yes\nPages: 4\n"), nil
		case "pdffonts":
			return premiumPDFFontsOutput(), nil
		case "pdftotext":
			if len(args) == 0 {
				return nil, fmt.Errorf("missing pdftotext args")
			}
			return nil, os.WriteFile(args[len(args)-1], []byte("Table of contents\n1\n2\n3\n\fIndex\nCombat, 2\nDamage, 3\n"), 0o644)
		case "pdftohtml":
			if len(args) == 0 {
				return nil, fmt.Errorf("missing pdftohtml args")
			}
			return nil, os.WriteFile(args[len(args)-1]+".xml", []byte(`<page><a href="#section">Section</a></page>`), 0o644)
		case "pdftoppm":
			if len(args) < 2 {
				return nil, fmt.Errorf("missing pdftoppm args")
			}
			prefix := args[len(args)-1]
			for i := 1; i <= 4; i++ {
				writeReadablePNG(t, fmt.Sprintf("%s-%d.png", prefix, i))
			}
			return nil, nil
		default:
			return nil, fmt.Errorf("unexpected command %s", name)
		}
	})

	if err := checkReleaseArtifactsWithInspector(paths, insp); err != nil {
		t.Fatal(err)
	}
}

func TestCheckReleaseArtifactsFailureStages(t *testing.T) {
	if err := CheckReleaseArtifacts(ReleaseArtifactPaths{}); err == nil {
		t.Fatal("expected invalid paths to fail before tool lookup")
	}
	missingToolInsp := pdfInspector{
		lookPath: func(name string) (string, error) {
			return "", fmt.Errorf("missing %s", name)
		},
	}
	if err := checkReleaseArtifactsWithInspector(ReleaseArtifactPaths{PublicDir: t.TempDir(), Basename: "rgb", Version: "v1", Manifest: "manifest.json", Checksums: "SHA256SUMS"}, missingToolInsp); err == nil {
		t.Fatal("expected missing PDF tool to fail")
	}

	dir := t.TempDir()
	paths := ReleaseArtifactPaths{
		PublicDir: dir,
		Basename:  "rgb",
		Version:   "v1",
		Manifest:  filepath.Join(dir, "manifest.json"),
		Checksums: filepath.Join(dir, "SHA256SUMS"),
	}
	metaInsp := newFakePDFInspector(func(name string, args ...string) ([]byte, error) {
		switch name {
		case "pdfinfo":
			if len(args) > 0 && args[0] == "-url" {
				return []byte("Page  Type  URL\n"), nil
			}
			return []byte("Title: RGB\nSubject: Core\nCreator: illusionist rgb-site-v1.2.0\nProducer: WeasyPrint 70.0\nMetadata Stream: yes\nTagged:          yes\nPages: 4\n"), nil
		case "pdffonts":
			return premiumPDFFontsOutput(), nil
		default:
			return nil, fmt.Errorf("unexpected command %s", name)
		}
	})
	if err := validateReleaseArtifactMetadata(paths, metaInsp); err == nil {
		t.Fatal("expected missing release metadata to fail")
	}

	for _, locale := range []string{"en", "pt-br"} {
		body := strings.Repeat(locale, 600)
		writeTestPDF(t, filepath.Join(dir, fmt.Sprintf("%s-latest-%s.pdf", paths.Basename, locale)), body)
		writeTestPDF(t, filepath.Join(dir, fmt.Sprintf("%s-%s-%s.pdf", paths.Basename, paths.Version, locale)), body)
	}
	if err := WriteReleaseArtifactManifest(paths); err != nil {
		t.Fatal(err)
	}
	if err := validateReleaseArtifactMetadata(paths, metaInsp); err != nil {
		t.Fatal(err)
	}

	insp := newFakePDFInspector(func(name string, args ...string) ([]byte, error) {
		switch name {
		case "pdftotext":
			return nil, os.WriteFile(args[len(args)-1], []byte("1\n2\n3\n"), 0o644)
		case "pdftohtml":
			return nil, os.WriteFile(args[len(args)-1]+".xml", []byte(`<page><a href="#x">x</a></page>`), 0o644)
		case "pdfinfo":
			return []byte("Title: RGB\nSubject: Core\nCreator: illusionist rgb-site-v1.2.0\nProducer: WeasyPrint 70.0\nMetadata Stream: yes\nTagged:          yes\nPages: 1\n"), nil
		case "pdffonts":
			return premiumPDFFontsOutput(), nil
		case "pdftoppm":
			return nil, nil
		default:
			return nil, fmt.Errorf("unexpected command %s", name)
		}
	})
	if err := validateReleaseArtifactEditorialWithInspector(paths, insp); err == nil {
		t.Fatal("expected missing rasterized pages to fail")
	}
	if err := validatePDFArtifact(filepath.Join(dir, fmt.Sprintf("%s-%s-en.pdf", paths.Basename, paths.Version)), insp); err == nil {
		t.Fatal("expected too few PDF pages to fail")
	}
}

func TestEditorialHelpersRejectBadFakeToolOutput(t *testing.T) {
	insp := newFakePDFInspector(func(name string, args ...string) ([]byte, error) {
		switch name {
		case "pdftotext":
			for _, arg := range args {
				if arg == "-f" {
					return nil, os.WriteFile(args[len(args)-1], []byte("bad entry 0\n"), 0o644)
				}
			}
			return nil, os.WriteFile(args[len(args)-1], []byte("Public rule\nADR-016\n"), 0o644)
		case "pdftohtml":
			return nil, os.WriteFile(args[len(args)-1]+".xml", []byte(`<page></page>`), 0o644)
		case "pdfinfo":
			return []byte("Pages: 2\n"), nil
		case "pdftoppm":
			return []byte("boom"), fmt.Errorf("boom")
		default:
			return nil, fmt.Errorf("unexpected command %s", name)
		}
	})
	dir := t.TempDir()
	pdf := filepath.Join(dir, "doc.pdf")
	writeTestPDF(t, pdf, strings.Repeat("doc", 400))
	if err := validatePDFTOC(pdf, filepath.Join(dir, "toc.txt"), 6, insp); err == nil {
		t.Fatal("expected page-zero TOC to fail")
	}
	pageCount, err := insp.pageCount(pdf)
	if err != nil {
		t.Fatal(err)
	}
	if err := validatePDFPublicContent(pdf, filepath.Join(dir, "public.txt"), pageCount, "v2.0", insp); err == nil {
		t.Fatal("expected public PDF content with ADR marker to fail")
	}
	if err := validatePDFLinks(pdf, filepath.Join(dir, "links"), 6, insp); err == nil {
		t.Fatal("expected missing links to fail")
	}
	if err := insp.rasterize(pdf, filepath.Join(dir, "page"), 1, 2); err == nil {
		t.Fatal("expected rasterize command failure")
	}
	if _, err := insp.pageCount(pdf); err != nil {
		t.Fatal(err)
	}
	if _, err := defaultPDFInspector().run("pdftoppm"); err == nil {
		t.Fatal("expected runCommand to wrap command failure")
	}
}

func TestChapterOpenersMustStartOnRectoPages(t *testing.T) {
	oddChapter := "Cover\fFrontmatter\fContents\f\fCHAPTER 01\nFoundations\n"
	if err := validateChapterOpenersRecto("doc.pdf", oddChapter); err != nil {
		t.Fatal(err)
	}

	evenChapter := "Cover\fFrontmatter\fContents\fCHAPTER 01\nFoundations\n"
	if err := validateChapterOpenersRecto("doc.pdf", evenChapter); err == nil {
		t.Fatal("expected chapter opener on an even physical page to fail")
	}

	ptChapter := "Capa\fFicha tecnica\fContents\f\fCAPÍTULO 01\nFundamentos\n"
	if err := validateChapterOpenersRecto("doc.pdf", ptChapter); err != nil {
		t.Fatal(err)
	}
}

func TestPremiumPDFFontsAreRequired(t *testing.T) {
	if err := validatePDFFonts("doc.pdf", premiumPDFFontsOutput()); err != nil {
		t.Fatal(err)
	}
	if err := validatePDFFonts("doc.pdf", []byte("Noto-Serif\nSource-Sans-3\n")); err == nil {
		t.Fatal("expected missing premium PDF font to fail")
	}
	unembedded := strings.Replace(string(premiumPDFFontsOutput()), "yes yes yes     12  0", "no  no  no      12  0", 1)
	if err := validatePDFFonts("doc.pdf", []byte(unembedded)); err == nil {
		t.Fatal("expected unembedded premium PDF font to fail")
	}
}

func TestBookIndexRejectsMissingAndOrphanedEntries(t *testing.T) {
	if err := validateBookIndexReferences("doc.pdf", "Contents\nCombat, 2\n", 3, "v2.0"); err == nil {
		t.Fatal("expected missing generated book index to fail")
	}
	if err := validateBookIndexReferences("doc.pdf", "\fIndex\nCombat, 0\n", 3, "v2.0"); err == nil {
		t.Fatal("expected page-zero book-index reference to fail")
	}
	if err := validateBookIndexReferences("doc.pdf", "\fIndex\nCombat, 4\n", 3, "v2.0"); err == nil {
		t.Fatal("expected out-of-range book-index reference to fail")
	}
	if err := validateBookIndexReferences("doc.pdf", "Contents\nIndex\nv3.0 0\fIndex\nCombat, 2\nDamage, 3\nv3.0 3 / 3\n", 3, "v3.0"); err != nil {
		t.Fatal(err)
	}
	if err := validateBookIndexReferences("doc.pdf", "\fINDEX   RGB SYSTEM - CORE RULES\nIndex\nCombat, 2\nDamage, 3\n4   v2.0\n", 4, "v2.0"); err != nil {
		t.Fatal(err)
	}
}

func premiumPDFFontsOutput() []byte {
	return []byte(
		"name                                 type              encoding         emb sub uni object ID\n" +
			"------------------------------------ ----------------- ---------------- --- --- --- ---------\n" +
			"KNAFFE+JetBrains-Mono                TrueType          Identity-H       yes yes yes     10  0\n" +
			"FAFHLH+Source-Serif-4                TrueType          Identity-H       yes yes yes     11  0\n" +
			"GXWCZR+Space-Grotesk                 TrueType          Identity-H       yes yes yes     12  0\n",
	)
}

func writeReadablePNG(t *testing.T, path string) {
	t.Helper()
	page := image.NewRGBA(image.Rect(0, 0, 200, 200))
	fill(page, color.RGBA{R: 255, G: 255, B: 255, A: 255})
	for y := 70; y < 130; y++ {
		for x := 50; x < 150; x += 4 {
			page.Set(x, y, color.RGBA{R: 20, G: 20, B: 20, A: 255})
		}
	}
	file, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(file, page); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
}
