// Package scope finds what the job test of build.yml tests for a pull request: the Go packages and
// the JavaScript packages that the files changed since a commit touch.
package scope

import (
	"bufio"
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"sort"
	"strings"
)

// Module is a Go module of the repo, its folder relative to the root as "." or "./a/b", with the
// folders of the packages to test, relative to the module, as "./x".
type Module struct {
	Dir      string
	Packages []string
}

// Scope is what to test: the Go modules with their packages, and the folders of the JavaScript
// packages, each relative to the root as "./web".
type Scope struct {
	Modules    []Module
	JavaScript []string
}

// Find reads the files changed in the repo at root since the commit base, and gives the packages to
// test for them: the Go packages whose folder holds a changed file - for a file in a folder without
// Go, those of the nearest folder above with Go - with the packages that import them; every package
// of a module whose go.mod or go.sum changed; and a JavaScript package where a file of it changed.
//
// @implements SR_134@1.1.1
func Find(root, base string) (Scope, error) {
	// go list names the folders absolute, so the root is too
	root, err := filepath.Abs(root)
	if err != nil {
		return Scope{}, err
	}
	changed, err := changedFiles(root, base)
	if err != nil {
		return Scope{}, err
	}
	modules, javascript, err := layout(root)
	if err != nil {
		return Scope{}, err
	}

	var scope Scope
	for _, p := range javascript {
		for _, f := range changed {
			if within(f, p) {
				scope.JavaScript = append(scope.JavaScript, "./"+p)
				break
			}
		}
	}

	for _, m := range modules {
		dirs, all := touched(root, m, changed)
		if !all && len(dirs) == 0 {
			continue
		}
		packages, err := importers(filepath.Join(root, m), dirs, all)
		if err != nil {
			return Scope{}, err
		}
		if len(packages) > 0 {
			scope.Modules = append(scope.Modules, Module{Dir: dotted(m), Packages: packages})
		}
	}
	return scope, nil
}

// changedFiles lists the files changed between base and HEAD, relative to the root, with /.
func changedFiles(root, base string) ([]string, error) {
	out, err := exec.Command("git", "-C", root, "diff", "--name-only", base, "HEAD").Output() // #nosec G204 -- git with the commit the caller of build.yml names
	if err != nil {
		return nil, fmt.Errorf("git diff %s: %w", base, err)
	}
	return lines(out), nil
}

// layout finds the Go modules (a folder with go.mod) and the JavaScript packages (a folder with
// package-lock.json) as steps.sh does: neither below node_modules nor below a folder whose name
// starts with a dot. Each is relative to the root, "" for the root itself.
func layout(root string) (modules, javascript []string, err error) {
	err = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && p != root && (d.Name() == "node_modules" || strings.HasPrefix(d.Name(), ".")) {
			return filepath.SkipDir
		}
		if d.IsDir() {
			return nil
		}
		rel, _ := filepath.Rel(root, filepath.Dir(p))
		rel = filepath.ToSlash(rel)
		if rel == "." {
			rel = ""
		}
		switch d.Name() {
		case "go.mod":
			modules = append(modules, rel)
		case "package-lock.json":
			javascript = append(javascript, rel)
		}
		return nil
	})
	sort.Strings(modules)
	sort.Strings(javascript)
	return modules, javascript, err
}

// touched gives the folders of the packages of module m that the changed files touch, relative to
// the module, and all where its go.mod or go.sum changed. A file belongs to the innermost module
// that holds it.
func touched(root, m string, changed []string) (dirs []string, all bool) {
	seen := map[string]bool{}
	for _, f := range changed {
		if innermost(f, root) != m {
			continue
		}
		rel := strings.TrimPrefix(strings.TrimPrefix(f, m), "/")
		if rel == "go.mod" || rel == "go.sum" {
			return nil, true
		}
		for dir := path.Dir(rel); ; dir = path.Dir(dir) {
			if hasGo(filepath.Join(root, m, filepath.FromSlash(dir))) {
				if !seen[dir] {
					seen[dir] = true
					dirs = append(dirs, dir)
				}
				break
			}
			if dir == "." {
				break
			}
		}
	}
	return dirs, false
}

// innermost gives the module that holds the file f: the deepest folder above it with a go.mod,
// relative to the root, "" for the root, or "-" where none does.
func innermost(f, root string) string {
	for dir := path.Dir(f); ; dir = path.Dir(dir) {
		d := dir
		if d == "." {
			d = ""
		}
		if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(d), "go.mod")); err == nil {
			return d
		}
		if dir == "." {
			return "-"
		}
	}
}

// hasGo tells whether a folder holds a .go file.
func hasGo(dir string) bool {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return false
	}
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".go") {
			return true
		}
	}
	return false
}

// importers gives the packages of the module in moduleDir to test: those in dirs and those that
// import them, directly or not, in their code or in their tests, with or without the build tag
// integration - or all of them. Each is a folder relative to the module, as "./x".
func importers(moduleDir string, dirs []string, all bool) ([]string, error) {
	// go list names the folders with the links resolved, /private/var for /var on macOS
	moduleDir, err := filepath.EvalSymlinks(moduleDir)
	if err != nil {
		return nil, err
	}
	wanted := map[string]bool{}
	for _, d := range dirs {
		wanted[filepath.Join(moduleDir, filepath.FromSlash(d))] = true
	}

	var test []string
	seen := map[string]bool{}
	for _, tags := range []string{"unit", "integration"} {
		packages, err := list(moduleDir, tags)
		if err != nil {
			return nil, err
		}
		paths := map[string]bool{}
		for _, p := range packages {
			if wanted[p.dir] {
				paths[p.path] = true
			}
		}
		for _, p := range packages {
			if !all && !paths[p.path] && !dependsOn(p.deps, paths) {
				continue
			}
			rel, err := filepath.Rel(moduleDir, p.dir)
			if err != nil {
				return nil, err
			}
			dir := "./" + filepath.ToSlash(rel)
			if rel == "." {
				dir = "."
			}
			if !seen[dir] {
				seen[dir] = true
				test = append(test, dir)
			}
		}
	}
	sort.Strings(test)
	return test, nil
}

// pkg is a package as go list -test gives it: the test variant of a package under the path of the
// package it tests.
type pkg struct {
	path, dir string
	deps      []string
}

// list runs go list -test on every package of the module, with the build tags given.
func list(moduleDir, tags string) ([]pkg, error) {
	args := []string{"list", "-e", "-test", "-f", "{{if .ForTest}}{{.ForTest}}{{else}}{{.ImportPath}}{{end}}\t{{.Dir}}\t{{join .Deps \" \"}}"}
	if tags != "" {
		args = append(args, "-tags", tags)
	}
	cmd := exec.Command("go", append(args, "./...")...) // #nosec G204 -- go list with fixed arguments
	cmd.Dir = moduleDir
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("go list in %s: %w: %s", moduleDir, err, stderr.String())
	}
	var packages []pkg
	// not lines: a package without dependencies ends its line in a tab
	for _, line := range strings.Split(string(out), "\n") {
		fields := strings.SplitN(line, "\t", 3)
		if len(fields) < 3 || fields[1] == "" {
			continue
		}
		p := pkg{path: fields[0], dir: fields[1]}
		for _, dep := range strings.Fields(fields[2]) {
			// a dependency compiled for a test, "a [b.test]", is still a
			if !strings.HasPrefix(dep, "[") {
				p.deps = append(p.deps, dep)
			}
		}
		packages = append(packages, p)
	}
	return packages, nil
}

// dependsOn tells whether deps names one of the paths.
func dependsOn(deps []string, paths map[string]bool) bool {
	for _, d := range deps {
		if paths[d] {
			return true
		}
	}
	return false
}

// within tells whether the file f lies in the folder dir, both relative to the root, "" for the root.
func within(f, dir string) bool {
	return dir == "" || strings.HasPrefix(f, dir+"/")
}

// dotted writes a folder relative to the root as steps.sh names it: "." or "./a".
func dotted(dir string) string {
	if dir == "" {
		return "."
	}
	return "./" + dir
}

func lines(out []byte) []string {
	var result []string
	s := bufio.NewScanner(bytes.NewReader(out))
	for s.Scan() {
		if line := strings.TrimSpace(s.Text()); line != "" {
			result = append(result, line)
		}
	}
	return result
}
