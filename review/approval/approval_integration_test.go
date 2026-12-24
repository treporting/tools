//go:build integration

package approval

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/treporting/tools/review"
)

// gitIn runs git in dir and answers its output.
func gitIn(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...) // #nosec G204 -- git or a command the user of the tool names, not input from outside
	cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=Mathias Fischer", "GIT_AUTHOR_EMAIL=m@example.org",
		"GIT_COMMITTER_NAME=Mathias Fischer", "GIT_COMMITTER_EMAIL=m@example.org")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

func write(t *testing.T, root, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Join(root, filepath.Dir(path)), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, path), []byte(content), 0o600); err != nil { // #nosec G703 -- the path comes from the user of the tool, not from outside
		t.Fatal(err)
	}
}

const schema = `{"properties": {"requirements": {"items": {"attributes_for_version_x": ["object_text"]}}}}`

// tool writes a file of tool requirements: each key with its text and status.
func tool(keys, texts []string, status string) string {
	var b strings.Builder
	b.WriteString("schema: schemas/tool.schema.json\ntype: requirements\nlevel: tool\nrequirements:\n")
	for i, key := range keys {
		b.WriteString("- object_key: " + key + "\n  object_version: '1.1.1'\n  object_text: " + texts[i] + "\n  status: " + status + "\n")
	}
	return b.String()
}

func documentsYAML(hash, status string) string {
	return "type: documents\ndocuments:\n- name: a.md\n  object_version: '1.1.1'\n  object_hash: '" + hash +
		"'\n  status: " + status + "\n  verification_method: [review]\n"
}

func reviewResult(at, target, revision, verdict string) string {
	return "created_at: '" + at + "'\nresults:\n- object_key: RR_1\n  target_ids: [" + target +
		"]\n  revision: '" + revision + "'\n  verdict: " + verdict + "\n"
}

// A history of three commits: the objects as drafts; approved, with their reviews of the first
// commit; then TOOL_3 and a.md changed while approved.
func history(t *testing.T) (root, approved string) {

	root = t.TempDir()
	gitIn(t, root, "init", "-q")
	keys := []string{"TOOL_1", "TOOL_2", "TOOL_3", "TOOL_4"}
	texts := []string{"one", "two", "three", "four"}
	write(t, root, "schemas/tool.schema.json", schema)
	write(t, root, "reviews/criteria-tool.yaml", "level: tool\n")
	write(t, root, "reviews/criteria-documents.yaml", "level: document\n")
	write(t, root, "requirements/tool.yaml", tool(keys, texts, "draft"))
	write(t, root, "requirements/other.yaml", tool([]string{"TOOL_9"}, []string{"nine"}, "draft"))
	write(t, root, "a.md", "# A\n")
	write(t, root, "documents.yaml", documentsYAML("", "draft"))
	gitIn(t, root, "add", "-A")
	gitIn(t, root, "commit", "-q", "-m", "drafts")
	drafts := gitIn(t, root, "rev-parse", "--short", "HEAD")

	write(t, root, "requirements/tool.yaml", tool(keys, texts, "approved"))
	write(t, root, "requirements/other.yaml", tool([]string{"TOOL_9"}, []string{"nine"}, "approved"))
	write(t, root, "documents.yaml", documentsYAML(gitIn(t, root, "hash-object", "a.md")[:7], "approved"))
	write(t, root, "reviews/results/1.yaml", reviewResult("2026-11-02T10:00:00+01:00", "TOOL_1", drafts, "passed"))
	write(t, root, "reviews/results/2.yaml", reviewResult("2026-11-02T10:00:00+01:00", "TOOL_2", drafts, "passed"))
	write(t, root, "reviews/results/3.yaml", reviewResult("2026-11-02T11:00:00+01:00", "TOOL_2", drafts, "failed"))
	write(t, root, "reviews/results/4.yaml", reviewResult("2026-11-02T10:00:00+01:00", "TOOL_3", drafts, "passed"))
	write(t, root, "reviews/results/5.yaml", reviewResult("2026-11-02T10:00:00+01:00", "a.md", drafts, "passed"))
	gitIn(t, root, "add", "-A")
	gitIn(t, root, "commit", "-q", "-m", "approved")
	approved = gitIn(t, root, "rev-parse", "--short", "HEAD")

	write(t, root, "requirements/tool.yaml", tool(keys, []string{"one", "two", "three, changed", "four"}, "approved"))
	write(t, root, "a.md", "# A, changed\n")
	gitIn(t, root, "commit", "-q", "-am", "changed while approved")
	return root, approved
}

func messages(t *testing.T, root, base string) string {
	t.Helper()
	index, err := review.IndexAt(root)
	if err != nil {
		t.Fatal(err)
	}
	findings, err := Check(root, base, review.ExecGit{Root: root}, index)
	if err != nil {
		t.Fatal(err)
	}
	var lines []string
	for _, f := range findings {
		lines = append(lines, f.String())
	}
	return strings.Join(lines, "\n")
}

// Every approved object, and the findings each error gives.
//
// @implements TC_38@1.1.1, TC_40@1.1.1, TC_42@1.1.1, TC_44@1.1.1, TC_46@1.1.1, TC_47@1.1.1, TC_49@1.1.1, TC_54@1.1.1, TC_56@1.1.1
func TestEveryApprovedObject(t *testing.T) {

	root, _ := history(t)
	got := messages(t, root, "")

	for _, want := range []string{
		"requirements/tool.yaml: TOOL_2: the last review result that names it, reviews/results/3.yaml, has the verdict failed",
		"requirements/tool.yaml: TOOL_3: its content for x is not the one reviews/results/4.yaml reviewed at",
		"requirements/tool.yaml: TOOL_3: its attributes for x are not those of its approval with x 1",
		"requirements/tool.yaml: TOOL_4: approved, and no review result names it",
		"requirements/other.yaml: TOOL_9: approved, and no review result names it",
		"a.md: a.md: its content for x is not the one reviews/results/5.yaml reviewed at",
		"documents.yaml: a.md: its object_hash",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in\n%s", want, got)
		}
	}
	if strings.Contains(got, "TOOL_1") {
		t.Errorf("TOOL_1 has a passed review of its content, and is reported:\n%s", got)
	}
	if n := strings.Count(got, "\n") + 1; n != 7 {
		t.Errorf("%d findings, want 7:\n%s", n, got)
	}
}

// With a base commit, only the objects in the files changed against it.
//
// @implements TC_52@1.1.1
func TestTheFilesChangedAgainstTheBase(t *testing.T) {

	root, approved := history(t)
	got := messages(t, root, approved)

	if strings.Contains(got, "TOOL_9") {
		t.Errorf("TOOL_9 is in a file the base commit and HEAD share, and is reported:\n%s", got)
	}
	for _, want := range []string{"TOOL_3", "TOOL_4", "a.md"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %s in\n%s", want, got)
		}
	}
}

// A passed result that is still open is a proposal, not an approval.
//
// @implements TC_55@1.1.1
func TestAnOpenResultIsNoApproval(t *testing.T) {

	root, approved := history(t)
	write(t, root, "reviews/results/6.yaml", "status: open\n"+reviewResult("2026-11-02T12:00:00+01:00", "TOOL_1", approved, "passed"))
	gitIn(t, root, "add", "-A")
	gitIn(t, root, "commit", "-q", "-m", "an open review of TOOL_1")
	got := messages(t, root, "")

	want := "requirements/tool.yaml: TOOL_1: the last review result that names it, reviews/results/6.yaml, is open"
	if !strings.Contains(got, want) {
		t.Errorf("missing %q in\n%s", want, got)
	}
}

// A completed document, a record a tool wrote, has its hash checked, and needs no review.
//
// @implements TC_50@1.1.1
func TestACompletedDocumentHasItsHash(t *testing.T) {

	root, _ := history(t)
	write(t, root, "sbom.md", "# SBOM\n")
	data, err := os.ReadFile(filepath.Join(root, "documents.yaml")) // #nosec G304 -- the path comes from the user of the tool, not from outside
	if err != nil {
		t.Fatal(err)
	}
	write(t, root, "documents.yaml", string(data)+"- name: sbom.md\n  object_version: '1.1.1'\n  object_hash: 'ccccccc'\n"+
		"  status: completed\n  verification_method: [generated]\n")
	gitIn(t, root, "add", "-A")
	gitIn(t, root, "commit", "-q", "-m", "sbom.md written")
	got := messages(t, root, "")

	want := "documents.yaml: sbom.md: its object_hash ccccccc is not the hash of its file"
	if !strings.Contains(got, want) {
		t.Errorf("missing %q in\n%s", want, got)
	}
	if strings.Count(got, ": sbom.md: ") != 1 {
		t.Errorf("sbom.md is reported for more than its hash:\n%s", got)
	}
}

// commit commits every change in root.
func commit(t *testing.T, root, message string) {
	t.Helper()
	gitIn(t, root, "add", "-A")
	gitIn(t, root, "commit", "-q", "-m", message)
}

// A document with its hash and no review is reported for the review, not for the hash.
//
// @implements TC_39@1.1.1, TC_51@1.1.1
func TestADocumentWithoutAReview(t *testing.T) {

	root, _ := history(t)
	write(t, root, "b.md", "# B\n")
	data, err := os.ReadFile(filepath.Join(root, "documents.yaml")) // #nosec G304 -- the path comes from the user of the tool, not from outside
	if err != nil {
		t.Fatal(err)
	}
	write(t, root, "documents.yaml", string(data)+"- name: b.md\n  object_version: '1.1.1'\n  object_hash: '"+
		gitIn(t, root, "hash-object", "b.md")[:7]+"'\n  status: approved\n  verification_method: [review]\n")
	commit(t, root, "b.md approved")
	got := messages(t, root, "")

	if !strings.Contains(got, "b.md: approved, and no review result names it") {
		t.Errorf("missing the review of b.md in\n%s", got)
	}
	if strings.Count(got, ": b.md: ") != 1 {
		t.Errorf("b.md is reported for more than its review:\n%s", got)
	}
}

// @implements TC_41@1.1.1
func TestAKindWithoutCriteria(t *testing.T) {

	root, _ := history(t)
	write(t, root, "requirements/system.yaml", strings.Replace(tool([]string{"SYS_1"}, []string{"one"}, "approved"), "level: tool", "level: r2", 1))
	commit(t, root, "SYS_1 approved")
	got := messages(t, root, "")

	if strings.Contains(got, "SYS_1") {
		t.Errorf("SYS_1 has no criteria file for its level, and is reported:\n%s", got)
	}
}

// @implements TC_43@1.1.1
func TestALaterPassedResult(t *testing.T) {

	root, approved := history(t)
	write(t, root, "reviews/results/6.yaml", reviewResult("2026-11-02T12:00:00+01:00", "TOOL_2", approved, "passed"))
	commit(t, root, "TOOL_2 reviewed again")
	got := messages(t, root, "")

	if strings.Contains(got, "TOOL_2") {
		t.Errorf("TOOL_2 passed its last review, and is reported:\n%s", got)
	}
}

// @implements TC_45@1.1.1, TC_48@1.1.1
func TestOnlyALinkChanged(t *testing.T) {

	root, _ := history(t)
	keys := []string{"TOOL_1", "TOOL_2", "TOOL_3", "TOOL_4"}
	content := tool(keys, []string{"one", "two", "three, changed", "four"}, "approved")
	write(t, root, "requirements/tool.yaml", strings.Replace(content, "object_text: one\n", "object_text: one\n  source_ids: [PROC_1@1.1.1]\n", 1))
	commit(t, root, "a link of TOOL_1 added while approved")
	got := messages(t, root, "")

	if strings.Contains(got, "TOOL_1") {
		t.Errorf("only a link of TOOL_1 changed, and it is reported:\n%s", got)
	}
}

// @implements TC_53@1.1.1
func TestOnlyTheEntryOfADocumentChanged(t *testing.T) {

	root, _ := history(t)
	base := gitIn(t, root, "rev-parse", "--short", "HEAD")
	data, err := os.ReadFile(filepath.Join(root, "documents.yaml")) // #nosec G304 -- the path comes from the user of the tool, not from outside
	if err != nil {
		t.Fatal(err)
	}
	write(t, root, "documents.yaml", strings.Replace(string(data), "object_version: '1.1.1'", "object_version: '1.1.2'", 1))
	commit(t, root, "the entry of a.md changed")
	got := messages(t, root, base)

	if !strings.Contains(got, "a.md") {
		t.Errorf("the entry of a.md changed against the base, and a.md is not checked:\n%s", got)
	}
}

// moveSchemas moves the schemas of root into a repo above of their own, and answers its root.
func moveSchemas(t *testing.T, root string) string {
	t.Helper()
	above := t.TempDir()
	if err := os.Rename(filepath.Join(root, "schemas"), filepath.Join(above, "schemas")); err != nil {
		t.Fatal(err)
	}
	return above
}

// @implements TC_170@1.1.1
func TestASchemaIsTakenFromTheRepoAbove(t *testing.T) {

	root, _ := history(t)
	want := messages(t, root, "")
	above := moveSchemas(t, root)

	index, err := review.IndexAt(root)
	if err != nil {
		t.Fatal(err)
	}
	findings, err := CheckWithAbove(root, above, "", review.ExecGit{Root: root}, index)
	if err != nil {
		t.Fatal(err)
	}
	var lines []string
	for _, f := range findings {
		lines = append(lines, f.String())
	}
	if got := strings.Join(lines, "\n"); got != want {
		t.Errorf("with the repo above:\n%s\nwant, as with the schema in the repo itself:\n%s", got, want)
	}
}

// @implements TC_171@1.1.1
func TestWithoutTheRepoAboveTheSchemaIsMissing(t *testing.T) {

	root, _ := history(t)
	moveSchemas(t, root)

	index, err := review.IndexAt(root)
	if err != nil {
		t.Fatal(err)
	}
	_, err = Check(root, "", review.ExecGit{Root: root}, index)
	if err == nil || !strings.Contains(err.Error(), "schemas/tool.schema.json") {
		t.Errorf("error %v, want one that names schemas/tool.schema.json", err)
	}
}

// twoFiles is a repo whose two files both hold TOOL_1 approved, with the results given, which
// name the first commit.
func twoFiles(t *testing.T, files []string, results ...string) string {

	root := t.TempDir()
	gitIn(t, root, "init", "-q")
	write(t, root, "schemas/tool.schema.json", schema)
	write(t, root, "reviews/criteria-tool.yaml", "level: tool\n")
	for _, file := range files {
		write(t, root, file, tool([]string{"TOOL_1"}, []string{"one"}, "draft"))
	}
	gitIn(t, root, "add", "-A")
	gitIn(t, root, "commit", "-q", "-m", "drafts")
	drafts := gitIn(t, root, "rev-parse", "--short", "HEAD")

	for _, file := range files {
		write(t, root, file, tool([]string{"TOOL_1"}, []string{"one"}, "approved"))
	}
	for i, res := range results {
		write(t, root, "reviews/results/"+string(rune('1'+i))+".yaml", strings.ReplaceAll(res, "REV", drafts))
	}
	gitIn(t, root, "add", "-A")
	gitIn(t, root, "commit", "-q", "-m", "approved")
	return root
}

// withFile is a passed result of TOOL_1 that names the file of its target.
func withFile(file string) string {
	return "created_at: '2026-11-02T10:00:00+01:00'\nresults:\n- object_key: RR_1\n  target_ids: [TOOL_1]\n  file: " +
		file + "\n  revision: 'REV'\n  verdict: passed\n"
}

// withFileInHead is a passed result of TOOL_1 whose review names the file of its target in its head.
func withFileInHead(file string) string {
	return "created_at: '2026-11-02T10:00:00+01:00'\nfile: " + file +
		"\nresults:\n- object_key: RR_1\n  target_ids: [TOOL_1]\n  revision: 'REV'\n  verdict: passed\n"
}

// @implements TC_193@2.1.1
func TestAResultCountsForItsFile(t *testing.T) {

	for name, res := range map[string]string{"in the result": withFile("b/requirements.yaml"), "in the head": withFileInHead("b/requirements.yaml")} {
		root := twoFiles(t, []string{"a/requirements.yaml", "b/requirements.yaml"}, res)
		got := messages(t, root, "")
		if !strings.Contains(got, "a/requirements.yaml: TOOL_1: approved, and no review result names it") {
			t.Errorf("%s: want TOOL_1 of a without review, got\n%s", name, got)
		}
		if strings.Contains(got, "b/requirements.yaml: TOOL_1") {
			t.Errorf("%s: want TOOL_1 of b reviewed, got\n%s", name, got)
		}
	}
}

// @implements TC_194@3.1.1
func TestAResultWithoutAFileCountsWhereTheIdIsUnique(t *testing.T) {

	plain := reviewResult("2026-11-02T10:00:00+01:00", "TOOL_1", "REV", "passed")
	if got := messages(t, twoFiles(t, []string{"a/requirements.yaml"}, plain), ""); strings.Contains(got, "TOOL_1") {
		t.Errorf("want TOOL_1 in one file reviewed, got\n%s", got)
	}
	got := messages(t, twoFiles(t, []string{"a/requirements.yaml", "b/requirements.yaml"}, plain), "")
	for _, file := range []string{"a", "b"} {
		if !strings.Contains(got, file+"/requirements.yaml: TOOL_1: approved, and no review result names it") {
			t.Errorf("want TOOL_1 of %s without review, got\n%s", file, got)
		}
	}
}

// A result without a file names the file that held the id at its revision: a second file taking
// the id later, and the first file changing, leave it naming the first.
//
// @implements TC_194@3.1.1
func TestAResultWithoutAFileCountsWhereTheIdWasUniqueAtItsRevision(t *testing.T) {

	plain := reviewResult("2026-11-02T10:00:00+01:00", "TOOL_1", "REV", "passed")
	root := twoFiles(t, []string{"a/requirements.yaml"}, plain)
	write(t, root, "a/requirements.yaml", tool([]string{"TOOL_1", "TOOL_2"}, []string{"one", "two"}, "approved"))
	write(t, root, "b/requirements.yaml", tool([]string{"TOOL_1"}, []string{"one"}, "approved"))
	commit(t, root, "b takes TOOL_1, a changes")

	got := messages(t, root, "")
	if strings.Contains(got, "a/requirements.yaml: TOOL_1") {
		t.Errorf("want TOOL_1 of a reviewed by the result of its revision, got\n%s", got)
	}
	if !strings.Contains(got, "b/requirements.yaml: TOOL_1: approved, and no review result names it") {
		t.Errorf("want TOOL_1 of b without review, got\n%s", got)
	}
}

// A file of requirements moved after the revision of the review: its objects are read there under
// the path the file had.
//
// @implements TC_227@1.1.1
func TestAMovedFileIsInTheRevisionOfItsReview(t *testing.T) {

	root, _ := history(t)
	write(t, root, "requirements/moved/.keep", "")
	gitIn(t, root, "mv", "requirements/tool.yaml", "requirements/moved/tool.yaml")
	commit(t, root, "requirements/tool.yaml moved")
	got := messages(t, root, "")

	if strings.Contains(got, "does not hold it") {
		t.Errorf("the revision of a review holds the moved file under its old path, and it is reported:\n%s", got)
	}
	if strings.Contains(got, "TOOL_1") {
		t.Errorf("TOOL_1 moved with its file, its content unchanged, and it is reported:\n%s", got)
	}
}
