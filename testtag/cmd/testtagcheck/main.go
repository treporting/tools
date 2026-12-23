// Command testtagcheck checks that every Go test file of a repo carries the tag of its test level
// (SR_139): a *_test.go of a Go module names unit or integration in its build constraint, so that
// steps.sh test, which runs the tests once with each of the two tags, runs it once.
//
//	testtagcheck [-root dir]
//
// It prints each test file that names neither, and exits with 1 where there is one, with 2 where it
// cannot read the repo.
package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/treporting/tools/testtag/check"
)

// @implements SR_139@1.1.1
func main() {

	root := flag.String("root", ".", "the root of the repo")
	flag.Parse()

	untagged, checked, err := check.Check(*root)
	if err != nil {
		fmt.Fprintln(os.Stderr, "testtagcheck:", err)
		os.Exit(2)
	}
	for _, path := range untagged {
		fmt.Printf("%s: its build constraint names neither unit nor integration\n", path)
	}
	fmt.Printf("%d test files checked, %d without the tag of their test level\n", checked, len(untagged))
	if len(untagged) > 0 {
		os.Exit(1)
	}
}
