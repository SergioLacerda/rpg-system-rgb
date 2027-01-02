package releasefetch_test

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestBuildPDFScriptContract(t *testing.T) {
	repoRoot := findRepoRoot(t)
	script := filepath.Join(repoRoot, "tools", "pdfbuild", "build-pdf.sh")

	kitDir := t.TempDir()
	writeFakeIllusionistKit(t, kitDir)

	shimDir := t.TempDir()
	writeFakePDFShims(t, shimDir)

	// 1. Invalid args fail with usage.
	cmd := exec.CommandContext(context.Background(), "bash", script, "fr", "v2.0")
	if out, err := cmd.CombinedOutput(); err == nil || !strings.Contains(string(out), "unsupported language") {
		t.Fatalf("expected unsupported language error, got err=%v out=%s", err, out)
	}

	// 2. System adapter fails fast when weasyprint is missing from PATH.
	outDir := t.TempDir()
	cmd = exec.CommandContext(context.Background(), "bash", script, "en", "v2.0")
	cmd.Env = []string{
		"PATH=/usr/bin:/bin",
		"PDFBUILD_KIT_DIR=" + kitDir,
		"PDFBUILD_OUT_DIR=" + outDir,
		"PDFBUILD_USE_SYSTEM_WEASYPRINT=1",
	}
	if out, err := cmd.CombinedOutput(); err == nil || !strings.Contains(string(out), "requires a working weasyprint on PATH") {
		t.Fatalf("expected fail-fast when system weasyprint is missing, got err=%v out=%s", err, out)
	}

	// 3. Assemble-only mode builds both locales without weasyprint.
	outAssemble := t.TempDir()
	cmd = exec.CommandContext(context.Background(), "bash", script, "all", "v2.0")
	cmd.Env = append(os.Environ(),
		"PDFBUILD_KIT_DIR="+kitDir,
		"PDFBUILD_OUT_DIR="+outAssemble,
		"PDFBUILD_ASSEMBLE_ONLY=1",
	)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("expected assemble-only all to succeed: %v\n%s", err, out)
	}
	if _, err := os.Stat(filepath.Join(outAssemble, "print.json")); err != nil {
		t.Fatalf("expected print.json in assemble-only output: %v", err)
	}

	// 4. Full shimmed multi-locale render writes both PDFs and stages styles+fonts.
	workDir := filepath.Join(t.TempDir(), "work")
	outRender := t.TempDir()
	cmd = exec.CommandContext(context.Background(), "bash", script, "all", "v2.0")
	cmd.Env = append(os.Environ(),
		"PATH="+shimDir+":"+os.Getenv("PATH"),
		"PDFBUILD_KIT_DIR="+kitDir,
		"PDFBUILD_OUT_DIR="+outRender,
		"PDFBUILD_WORK_DIR="+workDir,
		"PDFBUILD_USE_SYSTEM_WEASYPRINT=1",
	)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("expected shimmed multi-locale build to succeed: %v\n%s", err, out)
	}
	for _, name := range []string{"print.json", "rgb-system-core-v2.0-en.pdf", "rgb-system-core-v2.0-pt-br.pdf"} {
		if _, err := os.Stat(filepath.Join(outRender, name)); err != nil {
			t.Fatalf("missing expected output %s: %v", name, err)
		}
	}
	if _, err := os.Stat(filepath.Join(workDir, "styles", "rgb-pdf.css")); err != nil {
		t.Fatalf("expected staged stylesheet: %v", err)
	}
	if _, err := os.Stat(filepath.Join(workDir, "fonts", "README.md")); err != nil {
		t.Fatalf("expected staged fonts sibling directory: %v", err)
	}
}

func findRepoRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("could not locate repository root")
		}
		dir = parent
	}
}

func writeFakeIllusionistKit(t *testing.T, kitDir string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(kitDir, "illusionist.yaml"), []byte("schema: illusionist.publication/v1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	script := `#!/usr/bin/env bash
set -euo pipefail
cmd="${1:-}"
shift || true
if [ "$cmd" = "validate" ]; then
  exit 0
fi
if [ "$cmd" = "build" ]; then
  out=""
  while [ $# -gt 0 ]; do
    case "$1" in
      --out) out="$2"; shift 2 ;;
      *) shift ;;
    esac
  done
  mkdir -p "$out/print/en" "$out/print/pt-br"
  echo '{"ok":true}' > "$out/print/print.json"
  echo '<html><body>EN</body></html>' > "$out/print/en/book.html"
  echo '<html><body>PT</body></html>' > "$out/print/pt-br/book.html"
  exit 0
fi
exit 1
`
	if err := os.WriteFile(filepath.Join(kitDir, "illusionist"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
}

func writeFakePDFShims(t *testing.T, shimDir string) {
	t.Helper()
	weasy := `#!/usr/bin/env bash
set -euo pipefail
if [ "${1:-}" = "--version" ]; then
  echo "WeasyPrint version 70.0"
  exit 0
fi
out="${@: -1}"
printf '%%PDF-1.7\n' > "$out"
`
	pdfinfo := "#!/usr/bin/env bash\necho 'Pages: 1'\n"
	pdftotext := "#!/usr/bin/env bash\necho 'RGB'\n"
	for name, body := range map[string]string{
		"weasyprint": weasy,
		"pdfinfo":    pdfinfo,
		"pdftotext":  pdftotext,
	} {
		if err := os.WriteFile(filepath.Join(shimDir, name), []byte(body), 0o755); err != nil {
			t.Fatal(err)
		}
	}
}
