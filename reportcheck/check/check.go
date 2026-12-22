// Package check finds the reports a subsystem of a repo lacks in its baseline: a test report, a
// section of its coverage report, a section of its object code report, or its go.mod or
// package.json in the original data of sbom.md. A subsystem is a folder that holds requirements/.
package check

import (
	"bufio"
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"

	"github.com/treporting/tools/sbom/create"
)

// Output is a build output, a line of the list the build writes: binary <file> <module> <main
// package>, or bundle <file> <package>.
type Output struct {
	Kind string // binary or bundle
	File string // its file, as the build stored it
	Dir  string // the module or the package it was built in, from the root
	Main string // the main package of a binary, from Dir
}

// Name is the file name of the output, as the head of its section names it.
func (o Output) Name() string { return path.Base(o.File) }

// Path is the folder of its main package or of its bundle, from the root.
func (o Output) Path() string {
	if o.Kind == "binary" {
		return path.Clean(path.Join(o.Dir, o.Main))
	}
	return path.Clean(o.Dir)
}

// ReadOutputs reads the list of the build outputs.
//
// @implements SR_138@1.1.1
func ReadOutputs(data []byte) ([]Output, error) {
	var outputs []Output
	s := bufio.NewScanner(bytes.NewReader(data))
	for n := 1; s.Scan(); n++ {
		f := strings.Fields(s.Text())
		switch {
		case len(f) == 0:
			continue
		case f[0] == "binary" && len(f) == 4:
			outputs = append(outputs, Output{Kind: f[0], File: f[1], Dir: f[2], Main: f[3]})
		case f[0] == "bundle" && len(f) == 3:
			outputs = append(outputs, Output{Kind: f[0], File: f[1], Dir: f[2]})
		default:
			return nil, fmt.Errorf("line %d: not binary <file> <module> <main> or bundle <file> <package>: %q", n, s.Text())
		}
	}
	return outputs, s.Err()
}

// skipped is a folder no subsystem and no source code lies in: node_modules and a folder whose name
// starts with a dot, below the root.
func skipped(rel string, d fs.DirEntry) bool {
	return d.IsDir() && rel != "." && (d.Name() == "node_modules" || strings.HasPrefix(d.Name(), "."))
}

// Subsystems answers the subsystems of the repo in root, sorted: each folder that holds
// requirements/, . for the root.
//
// @implements SR_138@1.1.1
func Subsystems(root string) ([]string, error) {
	var subs []string
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, p)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if skipped(rel, d) {
			return filepath.SkipDir
		}
		if d.IsDir() && d.Name() == "requirements" {
			subs = append(subs, path.Dir(rel))
			return filepath.SkipDir
		}
		return nil
	})
	sort.Strings(subs)
	return subs, err
}

// SubsystemOf answers the subsystem a path from the root lies in - the innermost of subs that is it
// or holds it - or nothing where none does.
func SubsystemOf(subs []string, p string) string {
	p = path.Clean(p)
	best := ""
	for _, s := range subs {
		if s == "." || p == s || strings.HasPrefix(p, s+"/") {
			if best == "" || best == "." || len(s) > len(best) {
				best = s
			}
		}
	}
	return best
}

// source is what a subsystem has of source code: whether it has Go, the folders of the go.mod its
// Go belongs to, and the folders of its packages of JavaScript, each with a package-lock.json.
type source struct {
	goCode  bool
	modules map[string]bool
	js      []string
}

// sourceOf answers the source code of sub in its folder and in no subsystem inside it.
func sourceOf(root, sub string, subs []string) (source, error) {
	src := source{modules: map[string]bool{}}
	err := filepath.WalkDir(filepath.Join(root, filepath.FromSlash(sub)), func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, p)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if skipped(rel, d) || d.IsDir() && d.Name() == "testdata" {
			return filepath.SkipDir
		}
		if d.IsDir() {
			if rel != sub && SubsystemOf(subs, rel) != sub {
				return filepath.SkipDir
			}
			return nil
		}
		switch {
		case strings.HasSuffix(d.Name(), ".go") && !strings.HasSuffix(d.Name(), "_test.go"):
			src.goCode = true
			if m := moduleOf(root, path.Dir(rel)); m != "" {
				src.modules[m] = true
			}
		case d.Name() == "package-lock.json":
			src.js = append(src.js, path.Dir(rel))
		}
		return nil
	})
	return src, err
}

// moduleOf answers the folder of the nearest go.mod at dir or above it, from the root, or nothing.
func moduleOf(root, dir string) string {
	for d := dir; ; d = path.Dir(d) {
		if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(d), "go.mod")); err == nil {
			return d
		}
		if d == "." {
			return ""
		}
	}
}

// headings answers the heads of the sections of a report, ## <head>, or nil where it is missing.
func headings(file string) (map[string]bool, bool) {
	data, err := os.ReadFile(file) // #nosec G304 -- a report of the repo the caller names
	if err != nil {
		return nil, false
	}
	heads := map[string]bool{}
	for _, line := range strings.Split(string(data), "\n") {
		if h, ok := strings.CutPrefix(strings.TrimRight(line, "\r"), "## "); ok {
			heads[strings.TrimSpace(h)] = true
		}
	}
	return heads, true
}

// Check answers every gap of the repo in root, one line each, sorted: a report a subsystem lacks,
// or a build output in no subsystem.
//
// @implements SR_138@1.1.1
func Check(root string, outputs []Output) ([]string, error) {
	subs, err := Subsystems(root)
	if err != nil {
		return nil, err
	}
	sbom, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(create.Name))) // #nosec G304 -- sbom.md of the repo the caller names
	if err != nil {
		sbom = nil
	}
	var gaps []string
	for _, sub := range subs {
		g, err := ofSubsystem(root, sub, subs, string(sbom))
		if err != nil {
			return nil, err
		}
		gaps = append(gaps, g...)
	}
	for _, o := range outputs {
		sub := SubsystemOf(subs, o.Path())
		if sub == "" {
			gaps = append(gaps, fmt.Sprintf("%s: the %s %s lies in no subsystem", o.Path(), o.Kind, o.Name()))
			continue
		}
		report := path.Join(sub, "testreports", "object-code.md")
		heads, ok := headings(filepath.Join(root, filepath.FromSlash(report)))
		if !ok || !heads[o.Name()] {
			gaps = append(gaps, fmt.Sprintf("%s: no section of the %s %s in %s", sub, o.Kind, o.Name(), report))
		}
	}
	sort.Strings(gaps)
	return gaps, nil
}

// ofSubsystem answers the gaps of sub: its test reports, its coverage report and its manifests in
// sbom.md.
func ofSubsystem(root, sub string, subs []string, sbom string) ([]string, error) {
	var gaps []string
	at := func(p string) string { return filepath.Join(root, filepath.FromSlash(path.Join(sub, p))) }
	exists := func(p string) bool { _, err := os.Stat(at(p)); return err == nil }

	cases, err := filepath.Glob(at("testcases/*.yaml"))
	if err != nil {
		return nil, err
	}
	var reports []string
	for _, c := range cases {
		reports = append(reports, "testreports/"+strings.TrimSuffix(filepath.Base(c), ".yaml")+".md")
	}
	if len(cases) == 0 && exists("requirements/software-requirements.yaml") {
		reports = append(reports, "testreports/software.md")
	}
	for _, r := range reports {
		if !exists(r) {
			gaps = append(gaps, fmt.Sprintf("%s: no test report %s", sub, path.Join(sub, r)))
		}
	}

	src, err := sourceOf(root, sub, subs)
	if err != nil {
		return nil, err
	}
	var languages []string
	if src.goCode {
		languages = append(languages, "Go")
	}
	if len(src.js) > 0 {
		languages = append(languages, "JavaScript")
	}
	coverage := path.Join(sub, "testreports", "coverage.md")
	heads, ok := headings(at("testreports/coverage.md"))
	for _, l := range languages {
		switch {
		case !ok:
			gaps = append(gaps, fmt.Sprintf("%s: no coverage report %s, of %s", sub, coverage, l))
		case !heads[l]:
			gaps = append(gaps, fmt.Sprintf("%s: no section %s in %s", sub, l, coverage))
		}
	}

	var modules []string
	for m := range src.modules {
		modules = append(modules, m)
	}
	sort.Strings(modules)
	for _, m := range modules {
		if !inOriginals(sbom, create.GoListOriginal(root, filepath.Join(root, filepath.FromSlash(m)), "", "").File) {
			gaps = append(gaps, fmt.Sprintf("%s: the go.mod of %s is not in the original data of %s", sub, m, create.Name))
		}
	}
	for _, p := range src.js {
		if !inOriginals(sbom, create.LockOriginal(root, filepath.Join(root, filepath.FromSlash(p)), nil).File) {
			gaps = append(gaps, fmt.Sprintf("%s: the package.json of %s is not in the original data of %s", sub, p, create.Name))
		}
	}
	return gaps, nil
}

// inOriginals answers whether sbom.md names file in its table of original data.
func inOriginals(sbom, file string) bool {
	return strings.Contains(sbom, "\n| "+file+" |")
}
