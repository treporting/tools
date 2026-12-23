//go:build unit

package check

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// repo writes the files into a new folder, each path from its root, and answers its root.
func repo(t *testing.T, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	for p, text := range files {
		f := filepath.Join(root, filepath.FromSlash(p))
		if err := os.MkdirAll(filepath.Dir(f), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(f, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

// sbom is a sbom.md whose original data names the files.
func sbom(files ...string) string {
	s := "# Software Bill of Materials (SBOM)\n\n## Original data\n\n| File | Made by | Stored At |\n|---|---|---|\n"
	for _, f := range files {
		s += "| " + f + " | `x` | - |\n"
	}
	return s + "\n## Packages\n"
}

// complete is a repo with the subsystem inner nested in the root, each with all its reports.
func complete() map[string]string {
	return map[string]string{
		"go.mod": "module example.com/r\n",
		"requirements/software-requirements.yaml":       "requirements: []\n",
		"testcases/software.yaml":                       "level: r5tc\n",
		"testreports/software.md":                       "# Test report\n",
		"testreports/coverage.md":                       "# Coverage report\n\n## Go\n",
		"testreports/object-code.md":                    "# Object code report\n\n## r\n",
		"main.go":                                       "package main\n",
		"inner/requirements/software-requirements.yaml": "requirements: []\n",
		"inner/testreports/software.md":                 "# Test report\n",
		"inner/testreports/coverage.md":                 "# Coverage report\n\n## Go\n",
		"inner/testreports/object-code.md":              "# Object code report\n\n## i\n",
		"inner/cmd/i/main.go":                           "package main\n",
		"inner/cmd/i/main_test.go":                      "package main\n",
		"sbom/sbom.md":                                  sbom("golist-root.txt"),
	}
}

var outputs = []Output{
	{Kind: "binary", File: "files/1/r", Dir: ".", Main: "."},
	{Kind: "binary", File: "files/2/i", Dir: ".", Main: "./inner/cmd/i"},
}

func gaps(t *testing.T, files map[string]string, outputs []Output) []string {
	t.Helper()
	g, err := Check(repo(t, files), outputs)
	if err != nil {
		t.Fatal(err)
	}
	return g
}

// @implements TC_228@1.1.1
func TestARepoWithEveryReportHasNoGap(t *testing.T) {
	if g := gaps(t, complete(), outputs); len(g) != 0 {
		t.Errorf("gaps = %q, want none", g)
	}
}

// @implements TC_229@1.1.1
func TestASubsystemWithoutATestReportIsAGap(t *testing.T) {
	files := complete()
	delete(files, "testreports/software.md")
	delete(files, "inner/testreports/software.md")
	want := []string{
		".: no test report testreports/software.md",
		"inner: no test report inner/testreports/software.md",
	}
	if g := gaps(t, files, outputs); !reflect.DeepEqual(g, want) {
		t.Errorf("gaps = %q, want %q", g, want)
	}
}

// @implements TC_230@1.1.1
func TestASubsystemWithoutTheCoverageOfALanguageIsAGap(t *testing.T) {
	files := complete()
	files["web/package.json"] = "{}\n"
	files["web/package-lock.json"] = "{}\n"
	files["web/src/a.js"] = "export const a = 1\n"
	files["sbom/sbom.md"] = sbom("golist-root.txt", "web-package-lock.json")
	delete(files, "inner/testreports/coverage.md")
	want := []string{
		".: no section JavaScript in testreports/coverage.md",
		"inner: no coverage report inner/testreports/coverage.md, of Go",
	}
	if g := gaps(t, files, outputs); !reflect.DeepEqual(g, want) {
		t.Errorf("gaps = %q, want %q", g, want)
	}
}

// @implements TC_231@1.1.1
func TestAnOutputOfANestedSubsystemNeedsItsOwnSection(t *testing.T) {
	files := complete()
	files["testreports/object-code.md"] = "# Object code report\n\n## r\n\n## i\n"
	files["inner/testreports/object-code.md"] = "# Object code report\n"
	want := []string{"inner: no section of the binary i in inner/testreports/object-code.md"}
	if g := gaps(t, files, outputs); !reflect.DeepEqual(g, want) {
		t.Errorf("gaps = %q, want %q", g, want)
	}
}

// @implements TC_232@1.1.1
func TestAnOutputInNoSubsystemIsAGap(t *testing.T) {
	files := map[string]string{
		"go.mod": "module example.com/r\n",
		"a/requirements/software-requirements.yaml": "requirements: []\n",
		"a/testreports/software.md":                 "# Test report\n",
		"cmd/x/main.go":                             "package main\n",
		"sbom/sbom.md":                              sbom("golist-root.txt"),
	}
	want := []string{"cmd/x: the binary x lies in no subsystem"}
	g := gaps(t, files, []Output{{Kind: "binary", File: "files/1/x", Dir: ".", Main: "./cmd/x"}})
	if !reflect.DeepEqual(g, want) {
		t.Errorf("gaps = %q, want %q", g, want)
	}
}

// @implements TC_233@1.1.1
func TestAPackageNotInTheOriginalDataIsAGap(t *testing.T) {
	files := complete()
	files["web/package.json"] = "{}\n"
	files["web/package-lock.json"] = "{}\n"
	files["testreports/coverage.md"] = "# Coverage report\n\n## Go\n\n## JavaScript\n"
	want := []string{".: the package.json of web is not in the original data of sbom/sbom.md"}
	if g := gaps(t, files, outputs); !reflect.DeepEqual(g, want) {
		t.Errorf("gaps = %q, want %q", g, want)
	}
}

// @implements TC_234@1.1.1
func TestEveryGapIsNamed(t *testing.T) {
	files := complete()
	delete(files, "testreports/software.md")
	delete(files, "inner/testreports/coverage.md")
	delete(files, "inner/testreports/object-code.md")
	files["sbom/sbom.md"] = sbom()
	more := append([]Output{{Kind: "bundle", File: "files/3/b.js", Dir: "./elsewhere"}}, outputs...)
	g := gaps(t, files, more)
	for _, want := range []string{
		".: no test report",
		"inner: no coverage report",
		"inner: no section of the binary i",
		".: the go.mod of . is not in the original data",
		".: no section of the bundle b.js in testreports/object-code.md",
	} {
		found := false
		for _, line := range g {
			found = found || strings.HasPrefix(line, want)
		}
		if !found {
			t.Errorf("gaps = %q, want one that starts with %q", g, want)
		}
	}
}

func TestReadOutputs(t *testing.T) {
	got, err := ReadOutputs([]byte("binary files/1/r . ./cmd/r\nbundle files/2/app.js ./web\n\n"))
	if err != nil {
		t.Fatal(err)
	}
	want := []Output{{Kind: "binary", File: "files/1/r", Dir: ".", Main: "./cmd/r"}, {Kind: "bundle", File: "files/2/app.js", Dir: "./web"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("outputs = %+v, want %+v", got, want)
	}
	if got[0].Path() != "cmd/r" || got[1].Path() != "web" || got[1].Name() != "app.js" {
		t.Errorf("paths = %s %s, name %s", got[0].Path(), got[1].Path(), got[1].Name())
	}
	if _, err := ReadOutputs([]byte("binary only-two\n")); err == nil {
		t.Error("a line of two fields read without an error")
	}
}
