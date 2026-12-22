package write

import (
	"fmt"
	"strings"
)

// CoverageSection is the section of one language in the coverage report: per function whether the
// tests call it and how many of its statements they run, then the total.
//
// @implements SR_137@1.1.1
func CoverageSection(language string, functions []Function, c Coverage) string {

	var s strings.Builder
	fmt.Fprintf(&s, "## %s\n\n", language)
	s.WriteString("| Function | Called by tests | Statements |\n|---|---|---|\n")
	called, ran, total := 0, 0, 0
	for _, f := range functions {
		yes, r, t := c.Coverage(f)
		mark := "no"
		if yes {
			mark = "yes"
			called++
		}
		ran += r
		total += t
		fmt.Fprintf(&s, "| %s | %s | %d/%d |\n", f.Key, mark, r, t)
	}
	fmt.Fprintf(&s, "| Total | %d/%d | %d/%d |\n", called, len(functions), ran, total)
	return s.String()
}

// CoverageMarkdown answers the coverage report: the head of a document, the section Build, a section
// per language, and the Change history.
//
// @implements SR_137@1.1.1
func CoverageMarkdown(d Document) string {

	var b strings.Builder
	b.WriteString("# Coverage report\n\n")
	b.WriteString("Each function of the source code of the subsystem, per language: whether the tests call it and\n")
	b.WriteString("how many of its statements they run, and the total. It is written by the tool objectcode\n")
	b.WriteString("(TOOL_26) and not edited by hand.\n\n")
	writeBody(&b, d)
	return b.String()
}

// writeBody writes the section Build, the sections and the Change history of a report.
func writeBody(b *strings.Builder, d Document) {

	label := d.Label
	if label == "" {
		label = "-"
	}
	b.WriteString("## Build\n\n")
	b.WriteString("- Label: " + label + "\n")
	b.WriteString("- Commit: " + d.Commit + "\n")
	b.WriteString("- Date: " + d.Date + "\n")
	for _, s := range d.Sections {
		b.WriteString("\n" + strings.TrimSpace(s) + "\n")
	}
	b.WriteString("\n## Change history\n\n")
	b.WriteString("| Version | Date | Change | Reason | By |\n|---|---|---|---|---|\n")
	for _, h := range d.History {
		b.WriteString(h + "\n")
	}
}
