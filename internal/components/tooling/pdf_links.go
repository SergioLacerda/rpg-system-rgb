package tooling

import (
	"fmt"
	"strings"
)

// CheckPDFLinkTargets inspects every hyperlink URI reported by `pdfinfo -url`
// and fails if any target is not an internal anchor (#...), https://, or
// mailto: URI (rejecting file:// and relative link targets).
func CheckPDFLinkTargets(pdf string) error {
	return defaultPDFInspector().checkLinkTargets(pdf)
}

func (p pdfInspector) checkLinkTargets(pdf string) error {
	output, err := p.run("pdfinfo", "-url", pdf)
	if err != nil {
		return err
	}
	bad := collectDisallowedPDFLinkTargets(string(output))
	if len(bad) == 0 {
		return nil
	}
	return fmt.Errorf("::error::disallowed PDF link target(s) in %s (%d found, first: %s)", pdf, len(bad), bad[0])
}

func collectDisallowedPDFLinkTargets(output string) []string {
	var bad []string
	for _, raw := range strings.Split(output, "\n") {
		target, ok := parsePDFInfoURLLine(raw)
		if !ok || isAllowedPDFLinkTarget(target) {
			continue
		}
		bad = append(bad, target)
	}
	return bad
}

func parsePDFInfoURLLine(line string) (string, bool) {
	fields := strings.Fields(line)
	if len(fields) < 3 || strings.EqualFold(fields[0], "page") {
		return "", false
	}
	return fields[2], true
}

func isAllowedPDFLinkTarget(target string) bool {
	return strings.HasPrefix(target, "#") ||
		strings.HasPrefix(target, "https://") ||
		strings.HasPrefix(target, "mailto:")
}
