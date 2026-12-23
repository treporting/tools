//go:build unit

package write

import (
	"strings"
	"testing"
)

// fixedCoverage answers the coverage of each function by its key.
type fixedCoverage map[string][3]int

func (c fixedCoverage) Coverage(f Function) (called bool, ran, statements int) {
	v := c[f.Key]
	return v[0] > 0, v[1], v[2]
}

// A section of the coverage report has a row per function and the total of them.
//
// @verifies SR_137@1.1.1
func TestCoverageSectionRowsAndTotal(t *testing.T) {

	functions := []Function{{Key: "a/a.go@A"}, {Key: "a/a.go@B"}}
	got := CoverageSection("Go", functions, fixedCoverage{"a/a.go@A": {1, 3, 4}, "a/a.go@B": {0, 0, 2}})

	for _, want := range []string{
		"## Go\n",
		"| a/a.go@A | yes | 3/4 |\n",
		"| a/a.go@B | no | 0/2 |\n",
		"| Total | 1/2 | 3/6 |\n",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("want %q in\n%s", want, got)
		}
	}
}

// The coverage report has the head of a document, the section Build, its sections and the Change
// history.
//
// @verifies SR_137@1.1.1
func TestCoverageReportOfItsSections(t *testing.T) {

	got := CoverageMarkdown(Document{Label: "P053.0", Commit: "abc1234", Date: "2026-12-22",
		Sections: []string{"## Go\n\n| Total | 0/0 | 0/0 |\n"}, History: []string{"| 1.1.1 | 2026-12-22 | P053.0 | #1 | objectcode x |"}})

	for _, want := range []string{"# Coverage report\n", "- Label: P053.0\n", "## Go\n", "## Change history\n", "| 1.1.1 | 2026-12-22 | P053.0 |"} {
		if !strings.Contains(got, want) {
			t.Errorf("want %q in\n%s", want, got)
		}
	}
}
