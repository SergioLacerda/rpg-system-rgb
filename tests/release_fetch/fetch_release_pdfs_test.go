// Package releasefetch tests scripts/ci/fetch-release-pdfs.sh through its
// local-directory source, so no network is needed.
package releasefetch

import (
	"crypto/sha256"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

var locales = []string{"en", "pt-br"}

type fixture struct{ public, release string }

// newFixture writes a SHA256SUMS that pins latest and versioned names, and a
// release directory holding only the versioned assets.
func newFixture(t *testing.T) fixture {
	t.Helper()
	f := fixture{public: t.TempDir(), release: t.TempDir()}
	var sums strings.Builder
	for _, locale := range locales {
		content := "pdf " + locale
		digest := fmt.Sprintf("%x", sha256.Sum256([]byte(content)))
		fmt.Fprintf(&sums, "%s  rgb-latest-%s.pdf\n%s  rgb-v1-%s.pdf\n", digest, locale, digest, locale)
		write(t, filepath.Join(f.release, "rgb-v1-"+locale+".pdf"), content)
	}
	write(t, filepath.Join(f.public, "SHA256SUMS"), sums.String())
	return f
}

func write(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func run(t *testing.T, f fixture) (string, error) {
	t.Helper()
	script, err := filepath.Abs(filepath.Join("..", "..", "scripts", "ci", "fetch-release-pdfs.sh"))
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.CommandContext(t.Context(), "bash", script, f.public, "rgb", "v1", "pdf-v1") //nolint:gosec // G204: fixed script, temp dirs.
	cmd.Env = append(os.Environ(), "PDF_RELEASE_DIR="+f.release)
	out, err := cmd.CombinedOutput()
	return string(out), err
}

func requireContent(t *testing.T, path, want string) {
	t.Helper()
	got, err := os.ReadFile(path) //nolint:gosec // G304: temp dir path.
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != want {
		t.Fatalf("%s = %q, want %q", path, got, want)
	}
}

func TestFetchWritesVersionedAndLatest(t *testing.T) {
	f := newFixture(t)
	if out, err := run(t, f); err != nil {
		t.Fatalf("fetch failed: %v\n%s", err, out)
	}
	for _, locale := range locales {
		requireContent(t, filepath.Join(f.public, "rgb-v1-"+locale+".pdf"), "pdf "+locale)
		requireContent(t, filepath.Join(f.public, "rgb-latest-"+locale+".pdf"), "pdf "+locale)
	}
}

func TestFetchRejectsTamperedAsset(t *testing.T) {
	f := newFixture(t)
	write(t, filepath.Join(f.release, "rgb-v1-en.pdf"), "tampered")
	out, err := run(t, f)
	if err == nil || !strings.Contains(out, "rgb-v1-en.pdf") {
		t.Fatalf("want failure naming the asset, got err=%v\n%s", err, out)
	}
	if _, statErr := os.Stat(filepath.Join(f.public, "rgb-v1-en.pdf")); !os.IsNotExist(statErr) {
		t.Fatalf("unverified asset must not be left behind: %v", statErr)
	}
}

func TestFetchKeepsMismatchedLocalFile(t *testing.T) {
	f := newFixture(t)
	local := filepath.Join(f.public, "rgb-v1-en.pdf")
	write(t, local, "local draft")
	if out, err := run(t, f); err == nil {
		t.Fatalf("want failure for mismatched local file\n%s", out)
	}
	requireContent(t, local, "local draft")
}

func TestFetchSkipsSourceWhenFilesAreCurrent(t *testing.T) {
	f := newFixture(t)
	if out, err := run(t, f); err != nil {
		t.Fatalf("first fetch failed: %v\n%s", err, out)
	}
	f.release = filepath.Join(f.release, "absent")
	if out, err := run(t, f); err != nil {
		t.Fatalf("current files must not need the source: %v\n%s", err, out)
	}
}
