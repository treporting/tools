//go:build unit || integration

// What the unit tests and the integration tests of the package share.

package check

import (
	"os"
	"path/filepath"
	"testing"
)

// root writes the schema and the files into a temporary root.
func root(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	files["schemas/t.schema.json"] = schema
	for path, content := range files {
		if err := os.MkdirAll(filepath.Join(dir, filepath.Dir(path)), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, path), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func messages(findings []Finding) []string {
	var out []string
	for _, f := range findings {
		out = append(out, f.String())
	}
	return out
}

const schema = `{
  "$comment": "@refines ARC_22",
  "type": "object",
  "required": ["schema", "level"],
  "additionalProperties": false,
  "properties": {
    "schema": {"const": "schemas/t.schema.json"},
    "level": {"enum": ["r1", "r2"]},
    "items": {"type": "array", "items": {"type": "object", "properties": {"status": {"enum": ["draft", "approved"]}}}}
  }
}`
