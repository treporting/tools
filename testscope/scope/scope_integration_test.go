//go:build integration

package scope

import (
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"testing"
)

// repo makes the repo of TC_215 and TC_218 in a folder of the test, commits it, and gives its root
// and that commit: a Go module m with the packages a, b that imports a, and c, a folder a/testdata
// without Go, and a JavaScript package web beside the module.
func repo(t *testing.T) (root, base string) {
	t.Helper()
	root = t.TempDir()
	files := map[string]string{
		"go.mod":                "module m\n\ngo 1.25\n",
		"a/a.go":                "package a\n\nfunc A() int { return 1 }\n",
		"a/testdata/input.yaml": "a: 1\n",
		"b/b.go":                "package b\n\nimport \"m/a\"\n\nfunc B() int { return a.A() }\n",
		"c/c.go":                "package c\n\nfunc C() int { return 3 }\n",
		"web/package-lock.json": "{}\n",
		"web/package.json":      "{}\n",
		"web/src/index.js":      "export const x = 1\n",
	}
	for name, content := range files {
		write(t, root, name, content)
	}
	git(t, root, "init", "-q")
	git(t, root, "add", ".")
	git(t, root, "-c", "user.name=t", "-c", "user.email=t@t", "commit", "-q", "-m", "base")
	out, err := exec.Command("git", "-C", root, "rev-parse", "HEAD").Output() // #nosec G204 -- git with the folder of the test
	if err != nil {
		t.Fatal(err)
	}
	return root, string(out[:len(out)-1])
}

// change changes a file of the repo and commits it.
func change(t *testing.T, root, name, content string) {
	t.Helper()
	write(t, root, name, content)
	git(t, root, "add", ".")
	git(t, root, "-c", "user.name=t", "-c", "user.email=t@t", "commit", "-q", "-m", "change")
}

func write(t *testing.T, root, name, content string) {
	t.Helper()
	p := filepath.Join(root, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(p), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func git(t *testing.T, root string, args ...string) {
	t.Helper()
	if out, err := exec.Command("git", append([]string{"-C", root}, args...)...).CombinedOutput(); err != nil { // #nosec G204 -- git with the arguments of the test
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func find(t *testing.T, root, base string) Scope {
	t.Helper()
	s, err := Find(root, base)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// goPackages gives the packages of the module at the root, none where it is not to be tested.
func goPackages(s Scope) []string {
	for _, m := range s.Modules {
		if m.Dir == "." {
			return m.Packages
		}
	}
	return nil
}

// @implements TC_215@1.1.1
func TestAChangedPackageIsTestedWithItsImporters(t *testing.T) {
	root, base := repo(t)
	change(t, root, "a/a.go", "package a\n\nfunc A() int { return 2 }\n")

	if got, want := goPackages(find(t, root, base)), []string{"./a", "./b"}; !reflect.DeepEqual(got, want) {
		t.Errorf("tested %v, want %v", got, want)
	}
}

// @implements TC_216@1.1.1
func TestAFileInAFolderWithoutGoCountsForTheFolderAbove(t *testing.T) {
	root, base := repo(t)
	change(t, root, "a/testdata/input.yaml", "a: 2\n")

	if got, want := goPackages(find(t, root, base)), []string{"./a", "./b"}; !reflect.DeepEqual(got, want) {
		t.Errorf("tested %v, want %v", got, want)
	}
}

// @implements TC_217@1.1.1
func TestAChangedGoModTestsTheWholeModule(t *testing.T) {
	root, base := repo(t)
	change(t, root, "go.mod", "module m\n\ngo 1.25.0\n")

	if got, want := goPackages(find(t, root, base)), []string{"./a", "./b", "./c"}; !reflect.DeepEqual(got, want) {
		t.Errorf("tested %v, want %v", got, want)
	}
}

// @implements TC_218@1.1.1
func TestAJavaScriptPackageNotChangedIsNotTested(t *testing.T) {
	root, base := repo(t)
	change(t, root, "a/a.go", "package a\n\nfunc A() int { return 2 }\n")

	if got := find(t, root, base).JavaScript; len(got) != 0 {
		t.Errorf("tested %v, want no JavaScript package", got)
	}
}

// @implements TC_219@1.1.1
func TestAChangedJavaScriptPackageIsTestedAlone(t *testing.T) {
	root, base := repo(t)
	change(t, root, "web/src/index.js", "export const x = 2\n")

	s := find(t, root, base)
	if got, want := s.JavaScript, []string{"./web"}; !reflect.DeepEqual(got, want) {
		t.Errorf("tested %v, want %v", got, want)
	}
	if len(s.Modules) != 0 {
		t.Errorf("tested %v, want no Go package", s.Modules)
	}
}
