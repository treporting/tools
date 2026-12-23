// Package check finds the Go test files of a repo that carry no tag of their test level (SR_139):
// steps.sh test runs the tests once with the build tag unit and once with the build tag
// integration, so a file whose build constraint names neither runs in neither run, and a file
// without a constraint in both.
package check

import (
	"bufio"
	"bytes"
	"fmt"
	"go/build/constraint"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// the tags of the test levels, as steps.sh test runs them
var levels = []string{"unit", "integration"}

// Check answers the path of each *_test.go of a Go module below root - relative to root, with / -
// whose build constraint names neither unit nor integration, sorted, and how many test files it
// read. It leaves out what go leaves out of ./...: the folders testdata and vendor and those whose
// name starts with a dot or an underscore, and also node_modules.
//
// @implements SR_139@1.1.1
func Check(root string) (untagged []string, checked int, err error) {

	inModule := map[string]bool{}
	err = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			name := d.Name()
			if path != root && (name == "testdata" || name == "vendor" || name == "node_modules" ||
				strings.HasPrefix(name, ".") || strings.HasPrefix(name, "_")) {
				return filepath.SkipDir
			}
			_, statErr := os.Stat(filepath.Join(path, "go.mod"))
			inModule[path] = inModule[filepath.Dir(path)] || statErr == nil
			return nil
		}
		if !strings.HasSuffix(d.Name(), "_test.go") || !inModule[filepath.Dir(path)] {
			return nil
		}
		checked++
		tagged, err := namesALevel(path)
		if err != nil {
			return err
		}
		if !tagged {
			rel, err := filepath.Rel(root, path)
			if err != nil {
				return err
			}
			untagged = append(untagged, filepath.ToSlash(rel))
		}
		return nil
	})
	sort.Strings(untagged)
	return untagged, checked, err
}

// namesALevel says whether the build constraint of the file names the tag of a test level
//
//	A constraint is a //go:build line before the package clause, preceded only by blank lines
//	and other line comments, as go reads it; a //go:build line after it is a comment and no
//	constraint.
func namesALevel(path string) (bool, error) {

	data, err := os.ReadFile(path) // #nosec G304 -- a file of the repo the caller names
	if err != nil {
		return false, err
	}
	lines := bufio.NewScanner(bytes.NewReader(data))
	for lines.Scan() {
		line := strings.TrimSpace(lines.Text())
		if line == "" {
			continue
		}
		if !strings.HasPrefix(line, "//") {
			break
		}
		if !constraint.IsGoBuild(line) {
			continue
		}
		expr, err := constraint.Parse(line)
		if err != nil {
			return false, fmt.Errorf("%s: %w", path, err)
		}
		return names(expr), nil
	}
	return false, lines.Err()
}

// names says whether the expression names the tag of a test level, negated or not
func names(expr constraint.Expr) bool {

	switch e := expr.(type) {
	case *constraint.TagExpr:
		for _, level := range levels {
			if e.Tag == level {
				return true
			}
		}
	case *constraint.NotExpr:
		return names(e.X)
	case *constraint.AndExpr:
		return names(e.X) || names(e.Y)
	case *constraint.OrExpr:
		return names(e.X) || names(e.Y)
	}
	return false
}
