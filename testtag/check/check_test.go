//go:build unit

package check

import (
	"os"
	"path/filepath"
	"reflect"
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

// checked runs the check over the repo and wants the files it names and the count it read.
func checked(t *testing.T, files map[string]string, want []string, count int) {
	t.Helper()
	untagged, n, err := Check(repo(t, files))
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(untagged, want) {
		t.Errorf("named %v, want %v", untagged, want)
	}
	if n != count {
		t.Errorf("%d test files read, want %d", n, count)
	}
}

// @implements TC_235@1.1.1
func Test_EveryFormOfTheTagsPasses(t *testing.T) {

	checked(t, map[string]string{
		"go.mod":           "module m\n",
		"a/a_test.go":      "//go:build unit\n\npackage a\n",
		"a/b_test.go":      "//go:build integration\n\npackage a\n",
		"a/helper_test.go": "// shared by both levels\n//go:build unit || integration\n\npackage a\n",
		"a/gel_test.go":    "//go:build integration && roundtrip\n\npackage a\n",
	}, nil, 4)
}

// @implements TC_236@1.1.1
func Test_NoConstraintAndAnotherTagAloneAreNamed(t *testing.T) {

	checked(t, map[string]string{
		"go.mod":         "module m\n",
		"a/a_test.go":    "package a\n",
		"a/perf_test.go": "//go:build perf\n\npackage a\n",
		"a/ok_test.go":   "//go:build unit\n\npackage a\n",
	}, []string{"a/a_test.go", "a/perf_test.go"}, 3)
}

// @implements TC_237@1.1.1
func Test_AGoBuildLineAfterThePackageClauseIsNoConstraint(t *testing.T) {

	checked(t, map[string]string{
		"go.mod":      "module m\n",
		"a/a_test.go": "package a\n\n//go:build unit\n",
	}, []string{"a/a_test.go"}, 1)
}

// @implements TC_238@1.1.1
func Test_EveryModuleIsReadAndOnlyItsTestFiles(t *testing.T) {

	checked(t, map[string]string{
		"go.mod":                       "module m\n",
		"a/a_test.go":                  "//go:build unit\n\npackage a\n",
		"a/a.go":                       "package a\n",
		"second/go.mod":                "module second\n",
		"second/b/b_test.go":           "package b\n",
		"second/b/b.go":                "package b\n",
		"second/b/testdata/x_test.go":  "package x\n",
		"web/node_modules/p/p_test.go": "package p\n",
	}, []string{"second/b/b_test.go"}, 2)
}
