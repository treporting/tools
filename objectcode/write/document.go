package write

import "strings"

// Document is what the object code report is written from.
type Document struct {
	// Label is the label of the baseline, empty outside one; Commit the commit of the repo; Date the
	// day it is written.
	Label, Commit, Date string
	// Sections are the sections of the build outputs, as Section writes them.
	Sections []string
	// History are the rows of its Change history, the row of this run last.
	History []string
}

// Markdown answers the object code report: the head of a document, the section Build, a section per
// build output, and the Change history.
//
// @implements SR_120@4.1.1, SR_121@2.1.1
func Markdown(d Document) string {

	var b strings.Builder
	b.WriteString("# Object code report\n\n")
	b.WriteString("Each function of the source code of each build output of the subsystem: whether it is in\n")
	b.WriteString("the output and the hash of its code there. The columns of the coverage hold -, as no coverage\n")
	b.WriteString("is measured on the object code; that of the source code is in coverage.md. It is written by\n")
	b.WriteString("the tool objectcode (TOOL_35) and not edited by hand.\n\n")
	writeBody(&b, d)
	return b.String()
}
