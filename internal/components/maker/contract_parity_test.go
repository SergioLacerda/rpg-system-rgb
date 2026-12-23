package maker

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

var schemaFieldEnumRE = regexp.MustCompile(`(?m)^  ([a-z_]+):\n(?:    [^\n]+\n)*?    enum: \[([^\]]+)\]`)

func TestMakerSchemasAndTemplatesParity(t *testing.T) {
	skillsDir := filepath.Join("..", "..", "..", "skills", "maker")

	assertSchemaEnumMatches(t, filepath.Join(skillsDir, "schemas", "entity-package.schema.yaml"), "entity_type", validEntityType)
	assertSchemaEnumMatches(t, filepath.Join(skillsDir, "schemas", "entity-package.schema.yaml"), "status", validStatus)
	assertSchemaEnumMatches(t, filepath.Join(skillsDir, "schemas", "conflict-report.schema.yaml"), "resolution", validResolution)
	assertSchemaEnumMatches(t, filepath.Join(skillsDir, "schemas", "visual-observation.schema.yaml"), "status", validStatus)
	assertSchemaEnumMatches(t, filepath.Join(skillsDir, "schemas", "maker-report.schema.yaml"), "status", validStatus)

	for _, name := range []string{"entity-package.md", "maker-report.md", "visual-observation.md", "conflict-report.md"} {
		path := filepath.Join(skillsDir, "templates", name)
		if info, err := os.Stat(path); err != nil || info.Size() == 0 {
			t.Fatalf("expected non-empty Maker template %q: err=%v", path, err)
		}
	}
}

func assertSchemaEnumMatches(t *testing.T, schemaPath, field string, goEnum map[string]bool) {
	t.Helper()
	raw, err := os.ReadFile(schemaPath)
	if err != nil {
		t.Fatalf("read schema %q: %v", schemaPath, err)
	}
	enums := parseSchemaEnums(string(raw))
	items, ok := enums[field]
	if !ok || len(items) == 0 {
		t.Fatalf("schema %q missing enum for field %q", schemaPath, field)
	}
	if len(items) != len(goEnum) {
		t.Fatalf("%s.%s enum length mismatch: schema=%v go=%v", filepath.Base(schemaPath), field, items, goEnum)
	}
	for _, item := range items {
		if !goEnum[item] {
			t.Fatalf("%s.%s enum value %q missing from Go validator map", filepath.Base(schemaPath), field, item)
		}
	}
}

func parseSchemaEnums(content string) map[string][]string {
	out := make(map[string][]string)
	for _, m := range schemaFieldEnumRE.FindAllStringSubmatch(content, -1) {
		rawItems := strings.Split(m[2], ",")
		items := make([]string, 0, len(rawItems))
		for _, item := range rawItems {
			items = append(items, strings.TrimSpace(item))
		}
		out[m[1]] = items
	}
	return out
}
