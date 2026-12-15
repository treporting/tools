// Command testscope prints what the job test of build.yml tests for the files changed since a
// commit, for steps.sh test where build.yml is passed the input base.
//
//	testscope -base <commit> [-root dir]
//
// It prints a line per Go module with packages to test, and a line per JavaScript package to test:
//
//	go <module> <package>...
//	npm <package>
//
// each folder as steps.sh names it, the module relative to the root as "." or "./a", its packages
// relative to the module as "./x". It prints nothing where nothing is to be tested, and exits with
// 2 where it cannot read the repo or the commit.
package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/treporting/tools/testscope/scope"
)

// @implements SR_134@1.1.1
func main() {
	root := flag.String("root", ".", "the root of the repo")
	base := flag.String("base", "", "the commit the changes are counted from")
	flag.Parse()
	if *base == "" {
		fmt.Fprintln(os.Stderr, "testscope: -base is needed")
		os.Exit(2)
	}

	s, err := scope.Find(*root, *base)
	if err != nil {
		fmt.Fprintln(os.Stderr, "testscope:", err)
		os.Exit(2)
	}
	for _, m := range s.Modules {
		fmt.Printf("go %s %s\n", m.Dir, strings.Join(m.Packages, " "))
	}
	for _, p := range s.JavaScript {
		fmt.Printf("npm %s\n", p)
	}
}
