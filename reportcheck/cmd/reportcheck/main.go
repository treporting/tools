// Command reportcheck checks, in the baseline, that each subsystem of a repo - a folder that holds
// requirements/ - has its reports (TOOL_27): the test report of each test level it has a file of
// test cases of, or of its software requirements where it has none; its coverage report with a
// section of each language it has source code of; a section in its object code report of each build
// output whose main package or bundle lies in it; and the go.mod or package.json its source code
// belongs to in the original data of sbom.md. A build output in no subsystem is a gap too.
//
//	reportcheck [-root dir] [-outputs file] [-gaps file]
//
// -outputs is the list of the build outputs that steps.sh objectcode keeps beside the sections;
// without it no output is checked. It prints every gap and writes them, one a line, into -gaps where
// given, for the ticket of the baseline. It exits with 1 where there is one, with 2 where it cannot
// read the repo or the list.
package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/treporting/tools/reportcheck/check"
)

// @implements SR_138@1.1.1
func main() {

	root := flag.String("root", ".", "the root of the repo")
	outputsFile := flag.String("outputs", "", "the list of the build outputs, empty for none")
	gapsFile := flag.String("gaps", "", "the file to write the gaps into, one a line, empty for none")
	flag.Parse()

	var outputs []check.Output
	if *outputsFile != "" {
		data, err := os.ReadFile(*outputsFile) // #nosec G304 -- the path comes from the user of the tool, not from outside
		if err != nil {
			fail(err)
		}
		if outputs, err = check.ReadOutputs(data); err != nil {
			fail(fmt.Errorf("%s: %w", *outputsFile, err))
		}
	}
	gaps, err := check.Check(*root, outputs)
	if err != nil {
		fail(err)
	}
	for _, g := range gaps {
		fmt.Println(g)
	}
	if *gapsFile != "" {
		text := ""
		if len(gaps) > 0 {
			text = strings.Join(gaps, "\n") + "\n"
		}
		if err := os.WriteFile(*gapsFile, []byte(text), 0o600); err != nil { // #nosec G703 -- the path comes from the user of the tool, not from outside
			fail(err)
		}
	}
	fmt.Printf("%d build outputs and the reports of each subsystem checked, %d gaps\n", len(outputs), len(gaps))
	if len(gaps) > 0 {
		os.Exit(1)
	}
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "reportcheck:", err)
	os.Exit(2)
}
