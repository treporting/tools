//go:build unit || integration

// What the unit tests and the integration tests of the package share.

package check

import (
	"os"
	"path/filepath"
	"testing"
)

const requirements = `schema: schemas/software-requirements.schema.json
type: requirements
level: r5
requirements:
- object_key: SR_1
  status: approved
- object_key: SR_2
  status: draft
`

func write(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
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

func writeFile(dir, path, content string) error {
	if err := os.MkdirAll(filepath.Join(dir, filepath.Dir(path)), 0o750); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, path), []byte(content), 0o600)
}
