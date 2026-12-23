# tools

The tools of our work: what checks and supports the requirements, reviews and documents of
treporting. Tools are code (see [devops.md](https://github.com/treporting/specs-and-deploy-process/blob/main/devops.md)): every tool realizes an approved tool
requirement of [tool-requirements.yaml](https://github.com/treporting/specs-and-deploy-process/blob/main/requirements/tool-requirements.yaml). It is written for
whoever builds, runs or reviews the tools.

## Where the tools live

**Decision**: in a repo of its own, tools, below specs-and-deploy-process, whose rules, schemas and tool
requirements it follows (specs-and-deploy-process#637). The tools are checked against the repo above:
`-above` names its root, and a schema or an uplink this repo does not hold is found there.

**Why**: one repo held the product and our process with its tools. A level selects the criteria of
its review, and the tool requirements on r2 would have met the criteria of the system requirements
of the product. Each repo now has its own levels, criteria and reviews.

**Rejected**:

- `tools/` of specs-and-deploy-process, as until 2026-11-12 - what is checked and what checks lay
  together, but the tools shared the levels and the criteria of the product
- reporter-annotations - it is meant as a tool beside the product, but a check of reviews has
  nothing to do with annotations

## Language

**Decision**: Go.

**Why**: the same language as the subsystems, and its toolchain stands in devops.md already - no
new language in the chain of our tools, which the threat of an outdated toolchain asks to keep
small. A tool is one program
with no dependency at run time, which the CI runs as it is. It is tested like the code of the
product - a checker with a fault would let faults pass unseen.

**Rejected**:

- Python - quickly written, but a new tool in the chain, with packages of its own, not in
  devops.md, and a setup of its own in the CI
- shell - no dependency, but too error-prone for reading YAML and schemas

## The chain of a tool

**Decision**: a tool requirement leads to software requirements, and those to code and tests - as
for a subsystem. The software requirements of the tools are in
[requirements/software-requirements.yaml](requirements/software-requirements.yaml), each naming its tool requirement as
uplink. The code names them in `@implements SR_n`, a test in `@verifies SR_n`. The tests are on
the levels MT and SwIT.

**Why**: the first tool showed it. TOOL_3 holds five behaviours that can each be tested on their
own; by ISO29148 each is a requirement of its own (singular). Its review noted it, and
each test of reviewcheck verified one of the five while all named only TOOL_3 - which of them a
test verifies could not be told. A tool requirement says what a tool does for our work; a
software requirement says how it behaves.

**Rejected**: a tool requirement leading straight to code and tests - the first decision here. It
held a tool requirement as concrete as a software requirement, which TOOL_3 proved wrong.

## Who changed a requirement

**Decision**: `modified_by` holds the original as git records it: the author of the last commit,
not a merge, that changed the requirement, and its co-authors - `Claude Opus 5.5`, or `Mathias Fischer`.
Nothing is derived from it and kept beside it; there is no `mmodified_by`.

**Why**: git records author and co-authors by itself; a record made by a computer is the evidence an
audit trail asks for (REG_CFR21-11_1), and the original stays original (ARCR_1, REG_FDADI_1).

**Rejected**:

- only the one who wrote it, `claude-code` - a value already interpreted would stand in the field of
  the original, and the author of the commit would be lost
- a field `created_by` or `modified_by` written by hand in the YAML - visible in the file, but a
  claim rather than a record, it can drift from git unseen, and it would be a second source of the
  same truth

## Who the author of a requirement or a document is

**Decision**: the authors of a requirement or a document are the names in its `modified_by` - the
author and the co-authors of the last commit, not a merge, that changed it, whatever names stand
there. The reviewer is none of them (PROC_15; TOOL_3, TOOL_11). Who writes the text is the author of the commit:
Claude Code commits with `--author="Claude Opus 5.5 <noreply@anthropic.com>"`; the Product Owner
stays its committer.

```bash
git commit --author="Claude Opus 5.5 <noreply@anthropic.com>" -m "..."
```

**Why**: git tells author and committer apart by itself. With the writer as author, the check needs
no rule about names: it holds for any assistant or person, and needs no change when the assistant
changes. A commit the Product Owner writes alone names them, and they may not review it - as it
should be.

A merge commit is no authorship: the one who merges approves, and writes nothing. Where two pull
requests change one file from an older `main`, the merge commit equals neither of its parents, and
git counts it as a change of the file - with the one who merged as its author. The merge commit
stays as the record of the approval; it is only not read as authorship. The known limit: a conflict
resolved by hand in a merge is a change no author is found for.

**Rejected**:

- the co-author whose name begins with `Claude`, else the author of the commit - the first decision;
  it names a product, so another assistant, such as Copilot, would need a change of the rule
- the authors without the committer, where none is left the committer - it keeps the history valid,
  but it is a rule about git again, not the record of git
- the check left to the approver by hand - TOOL_3 asks for it
- rebase merges, so that `main` has no merge commits - git would no longer record who merged, the
  evidence of the approval

*Note*: Every review result made before this decision reviewed commits with the Product Owner as
author.

## The component review

**Decision**: everything of the component `review` lies below `review/`:

```
review/                      the component: what its tools share - git, and finding an id in its file
  check/                     the module review/check: reviewcheck
  skeleton/                  the module review/skeleton: reviewskeleton
  approval/                  the module review/approval: approvalcheck
  cmd/reviewcheck/           the command
  cmd/reviewskeleton/        the command
  cmd/approvalcheck/         the command
```

**Why**: the hierarchy of the component can be read from the folders. `check`, `skeleton` and
`approval` depend on `review`, not on each other. A command keeps the name of its tool: Go names a
program by the last part of its path. An SR names the component, `review`; the module is set by the code.

**Rejected**:

- the commands in `cmd/` and the packages beside them - the component would be spread over
  the tree
- a folder `lib/` - in Go every package without `main` is a library already
- commands named `check` and `skeleton` - too general a name for a program
- the module as the component of an SR - which package realizes a behaviour is a decision of the
  design, on the levels r6 and r7

**Decision**: a tool finds the files of requirements by their `type`. The component `review` reads
the head of every YAML git knows in the working tree, and keeps those whose `type` holds
requirements: `requirements`, `normative`, `architecture`, `hazards` and `rules` (formats.md, table
types). From the `object_key` in them it knows the file of every id. In an old revision a tool reads
an id in the file the working tree names for it.

**Why**: a file says itself what it holds (formats.md, section The head of a file). A new level, a
new file or a changed prefix needs no change of code.

**Rejected**:

- the id tells its file, by a fixed list of prefixes and the rule `REG_<module>_n` →
  `regulatory/<module>.yaml`, as before - every new level or prefix is a change of code, and the
  list stood a second time beside the table files of the levels in formats.md
- a file `levels.yaml` - see formats.md, section Documents

## reviewcheck

Checks every review result in `reviews/results/` against the rules of formats.md (TOOL_3, TOOL_11; SR_1
to SR_8, SR_16, SR_84 and SR_103 in [requirements/software-requirements.yaml](requirements/software-requirements.yaml)): every criterion of its
criteria file once, the verdict passed only when every criterion passed, a note to every failed
criterion, no value but passed or failed, the revision reviewed exists, the criteria revision changed
the criteria file, the reviewer is none of the authors of the requirement or document, and a
completed review has a `completed_at` not before its `created_at`. It
reports the findings of a result by criterion, in the order of its criteria file, the same in every run.

```bash
cd tools
go run ./review/cmd/reviewcheck -root ../specs-and-deploy-process        # every result in reviews/results/
go run ./review/cmd/reviewcheck -root ../specs-and-deploy-process -base origin/main   # those changed against main
go test ./...                            # MT
go test -tags integration ./...          # SwIT, on a history of git made in the test
```

With `-base`, as the CI runs it, it checks only the results a pull request adds or changes: a result
names fixed commits, so its check does not change once it passed. It exits with 1 where a result
breaks a rule. It depends on `gopkg.in/yaml.v3` (MIT and Apache-2.0).

## reviewskeleton

Writes the skeleton of a review result into `reviews/results/` (TOOL_4; SR_11 to SR_15 in
[requirements/software-requirements.yaml](requirements/software-requirements.yaml)): the name from the time and the scope,
the criteria file of the level and the last commit that changed it, the commit `HEAD` as the
revision of each, and every criterion and the verdict as `todo`. It writes nothing where a target is
not found, or where the targets belong to more than one level.

Where an id stands in more than one file of the repo - SR_1 of two subsystems in one code repo -
`-file` names the file of the ids, and the review names it once, in the field `file` of its head
(SR_123). Without `-file` it writes nothing and names the files. The file of a result is the one of
its head, or its own where a result written before names it there. approvalcheck counts a result
only for the object in that file, or, without one, where the id stands in one file alone (SR_124);
reviewcheck takes the author from that file and reports a file that holds none of the targets
(SR_125, SR_126).

```bash
go run ./review/cmd/reviewskeleton -root ../trace -reviewer "Mathias Fischer" -scope viewer-sr -file viewer/requirements/software-requirements.yaml SR_1 SR_2
```

```bash
cd tools
go run ./review/cmd/reviewskeleton -root ../specs-and-deploy-process -reviewer "Mathias Fischer" -scope harness harness.md
go run ./review/cmd/reviewskeleton -root ../specs-and-deploy-process -reviewer "Mathias Fischer" -scope sr-11-15 SR_11 SR_12 SR_13
```

In its head the skeleton names its schema, the type `review` and the level of its criteria file
(SR_17), and is a record still being made: `object_version` 1.1.1 and `status` open (SR_83). The
decision of the reviewer sets `completed` and `completed_at`. It prints the path of the file it
wrote. The code is the package `review/skeleton`, in the component `review`.

## approvalcheck

Checks every approval from the approved objects (TOOL_32, TOOL_33; SR_75 to SR_80 and SR_85 in
[requirements/software-requirements.yaml](requirements/software-requirements.yaml)). It reports:

- an approved object that needs a review, and that no review result names
- one whose last review result, by its `created_at`, has the verdict failed
- one whose last review result is still open: a proposal, not a decision
- one whose content x counts in the revision of that result is not its content now
- an approved requirement whose attributes for x are not those of the first commit in which it was
  approved with its x
- an approved or completed document whose `object_hash` is not the hash of its file

An object needs a review where its kind has a criteria file in `reviews/`, as reviewskeleton finds
it; a document where it has the verification method `review` as well. What x counts is read from
the schema of its file, `attributes_for_version_x`; of a document it is the hash of its file.

```bash
cd tools
go run ./review/cmd/approvalcheck -root ../specs-and-deploy-process              # every approved object
go run ./review/cmd/approvalcheck -root ../specs-and-deploy-process -base main   # the objects in the files changed against main
```

With `-base`, it checks the objects in the files changed against that commit - a requirement in its
file, a document in its file or its entry in `documents.yaml`. It runs so on every pull request
(SR_81), and without `-base` in the baseline (SR_82). It reads the history of git, so a checkout
needs all of it. It exits with 1 where an approval does not hold. The code is the package
`review/approval`, in the component `review`.

With `-above`, the root of the repo above, it takes the schema of a file this repo does not hold from
there (SR_110). In this repo every approval before its split from specs-and-deploy-process has its review
there: without `-base` each of them is reported, so here it runs with `-base`.

## schemacheck

Checks every YAML file of our own data under version control against the schema it names in its
field `schema` (TOOL_5; SR_18 and SR_19 in [requirements/software-requirements.yaml](requirements/software-requirements.yaml)),
and reports each place where one does not match, with the file and the path within it. A YAML in
`.github/` has a form GitHub owns, and a compose file of docker - `docker-compose.yml` or
`docker-compose.*.yml`, in any folder - one docker owns, which refuses a field `schema`; neither is
checked. The CI runs it on every pull request (SR_20).

```bash
cd tools
go run ./schema/cmd/schemacheck -root ../specs-and-deploy-process
```

With `-above`, the root of the repo above, a schema this repo does not hold is taken from there
(SR_107). Without it, such a schema is reported as not there.

A requirement names its uplinks or gives a rationale, never both (formats.md of
specs-and-deploy-process). schemacheck reports a requirement with both, with its file and its key
(SR_136).

A finding reads `requirements/tool-requirements.yaml /requirements/6/status: value must be one of
'draft', 'review', 'approved', 'obsolete'`. The code is the component `schema`: the package
`schema/check` and the command `schema/cmd/schemacheck`. Its dependencies are in devops.md.

## rulesetcheck

Compares the ruleset of main on GitHub with `.github/rulesets/main.json` (TOOL_13; SR_21 and SR_22 in
[requirements/software-requirements.yaml](requirements/software-requirements.yaml)), and reports each difference in its
target, enforcement, conditions and rules. What GitHub sets itself is left out, and `bypass_actors`,
which cannot be read without the rights of an admin; that main has no bypass, its demonstration
shows. A ruleset that cannot be read, or no ruleset of the name in the file, is a finding, not a
pass. The CI runs it on every pull request (SR_23), with the token of the workflow, read only.

```bash
cd tools
GITHUB_TOKEN=$(gh auth token) go run ./ruleset/cmd/rulesetcheck -root ../specs-and-deploy-process
```

The code is the component `ruleset`: the package `ruleset/check` and the command
`ruleset/cmd/rulesetcheck`. Its tests stand in for GitHub with a server in the test process
(`net/http/httptest`), so they run without a network.

## annotationcheck

Checks that every id named in `@implements`, `@verifies` or `@refines` is in the requirements of the
base commit of the pull request, and approved there (TOOL_6; SR_24, SR_25 and SR_35 in
[requirements/software-requirements.yaml](requirements/software-requirements.yaml)), and that it names its version, as
`ID@x.y.z` (TOOL_20, SR_30). The id is read apart from its version and checked as before. A requirement approved in the same pull
request does not count: it has to be through before the code (PROC_5, PROC_12).

It reads a file by its kind, from the two lists in [kinds.yaml](annotation/kinds.yaml): the
whitelist of the kinds that are code, the blacklist of those that are no code. A file of a kind on
neither list is a finding (SR_27), until its kind is set; a YAML that names a schema is our data and
is not read. In a file it reads, an annotation stands first in a line of comment: after spaces, a
comment mark of one to three signs other than a quote, then `@implements` or `@verifies` - in every
language, with no list of languages. Why both lists: formats.md, "Where an annotation is read".
`@refines` it reads in the `$comment` of each schema in [schemas/](https://github.com/treporting/specs-and-deploy-process/tree/main/schemas) (SR_35).

**Decision**: a line of comment is told by its start alone, with no knowledge of the strings of a
language. Its known limit: a line of a string over lines - a raw string of Go, a template of
JavaScript - that begins with a comment mark and an annotation is read as one. A test writes such
content with `\n`, not over lines.

**Why**: the limit does the gate no harm. With an id that is approved, no breach gets through; with
one that is not, the false alarm is loud, and the remedy is a line in a test. It arises in practice
only in tests that need annotations as their content.

**Rejected**:

- a lexer for each kind, set in `kinds.yaml` - comment marks, strings, escapes - a large effort,
  with traps of its own (escapes that differ, a `'` that is no string, strings with no quotes), for
  an error that does the gate no harm
- a parser for each language - right where an error harms: in reporter-annotations, which counts an
  annotation as a realization; not for the gate
- `go/scanner` for Go alone - exact for Go, but a switch by language again

The CI runs it on every pull request with the base commit GitHub gives (SR_26, SR_31).

```bash
cd tools
go run ./annotation/cmd/annotationcheck -root ../specs-and-deploy-process                 # base: where HEAD branched from main
go run ./annotation/cmd/annotationcheck -root ../specs-and-deploy-process -base <commit>
```

The code is the component `annotation`: the package `annotation/check` and the command
`annotation/cmd/annotationcheck`.

## uplinkcheck

Checks that every approved requirement names approved uplinks only (TOOL_9; SR_28 and SR_29 in
[requirements/software-requirements.yaml](requirements/software-requirements.yaml)). It reads every file of requirements as it
stands - the levels, the tools, the rules - and reports each uplink in `source_ids` of an approved
requirement that no file holds, or that is not approved. The version after `@` is not compared here;
that is PROC_20.

It checks the state, not a change: on `main` a requirement stays approved until its change passes
its review, and a change whose review failed does not reach `main` (harness.md, step 10). So an
approved requirement never names a draft there, unless someone merges one.

It also checks where a requirement of r3, r6 or r7 stands (TOOL_39; SR_129 to SR_131): its
`component` names a part of its level - on r3 a subsystem by its `repo` - and its `interface` an
interface of its level, by its name. A part no requirement names is no finding: a missing link
blocks nothing (traceability.md, section Where a suspect link blocks).

The CI runs it on every pull request (SR_29).

```bash
cd tools
go run ./uplink/cmd/uplinkcheck -root ../specs-and-deploy-process
```

With `-above`, the root of the repo above, an uplink no file of this repo holds is looked up there,
and checked there to be approved (SR_108).

The code is the component `uplink`: the package `uplink/check` and the command
`uplink/cmd/uplinkcheck`. It finds an id in its file through the component `review`.

## linkcheck

Makes the link check (TOOL_16; SR_32 to SR_34 and SR_87 in [requirements/software-requirements.yaml](requirements/software-requirements.yaml)),
as definitions.md sets it out in the section Link check and impact assessment. It compares the
version each entry names with the version its object has, and reports each whose object has
another x (traceability.md, section When a link is suspect):

- the links in `source_ids` and the entries of `controls` in every file of objects (SR_32)
- the targets in `target_ids` of every test case (SR_87)
- the ids of `@implements`, `@verifies` and `@refines`, found as annotationcheck finds them (SR_33)

It reads the files as they stand. An entry whose object no file holds, or that names no version, is
not compared: uplinkcheck, schemacheck and annotationcheck report it. It reports and does not
decide whether the child still fits; that is the impact assessment.

The CI runs it on every pull request in a job of its own (SR_34). The job does not fail and is no
required check: a suspect link blocks the baseline, not the pull request (PROC_20).

The baseline runs it with `-fail` and without `-above` (SR_132): it compares only the links whose
both ends the repo holds, and exits with 1 where one is suspect. A link to an object of the repo
above blocks the baseline that holds that object (traceability.md, section Where a suspect link
blocks).

```bash
cd tools
go run ./link/cmd/linkcheck -root ../specs-and-deploy-process
```

With `-above`, the root of the repo above, an entry or an id whose object this repo does not hold
is compared with its object there (SR_109).

The code is the component `link`: the package `link/check` and the command `link/cmd/linkcheck`. It
finds an id in its file through the component `review`, and the annotations through the component
`annotation`.

## sbom

Creates the SBOM of a subsystem as `sbom/sbom.md` of its repo (TOOL_21; SR_36 to SR_46, SR_59, SR_66, SR_101 and SR_102 in
[requirements/software-requirements.yaml](requirements/software-requirements.yaml)). It runs in the repo checked out at the
baseline and lists every package the subsystem delivers, each once, sorted by PURL:

- the package of the subsystem itself, with the label of the baseline as its version (SR_46)
- where a directory of the repo holds a `go.mod`: the Go modules of its commands (SR_36) and the
  standard library of Go (SR_44)
- for each `package-lock.json` of the repo: its packages that are not marked `dev` (SR_37)
- for each image named: the Alpine packages of `/lib/apk/db/installed` (SR_38)

A run keeps the rows of the Change history of an `sbom.md` that is there and adds one, with the
version of `sbom.md` and the ticket given (SR_40). It sets the entry of `sbom.md` in `documents.yaml`
of the repo: x of its version raised by one, the hash of the file written, `completed` and
`[generated]` - a generated document is a record and passes no review (PROC_13, SR_59). The repo
needs a `documents.yaml`. A package whose licence is unknown is listed in Open (SR_45).

Original data names the files `sbom.md` is written from (SR_101). With `-store` they are kept in
`sbom/`, beside `sbom.md`, and named in `sbom/<ts>.yaml` (SR_102).

Made with names, with `-tools` and `-above`, the tags of the baselines of the tools and of the repo
above `sbom.md` is made with, and is `<empty>` without them (SR_113). `-check` compares the packages
only.

```bash
cd tools
go build -o sbom ./sbom/cmd/sbom
./sbom -root ../specs-and-deploy-process/../storages -label 1.2.0 -ticket 343 -image storages:1.2.0
```

With `-check` it writes nothing (TOOL_28, SR_66). It compares the packages delivered with the table
of `sbom.md`, with the label of the last row of its Change history as the version of the package of
the subsystem. It exits with 1 and names each package that differs: delivered and not listed,
listed and not delivered, or listed with another name, version or licence.

The code is the component `sbom`: the package `sbom/create` and the command `sbom/cmd/sbom`.

**Decision**: the licence of a Go module is recognized by sentences that only its licence text
holds, such as "Permission is hereby granted, free of charge" for MIT, in the licence file of its
directory in the module cache. A text that holds those of several licences names them all, joined
by AND; a text that holds none is unknown.

**Why**: Go keeps the licence file beside the code, but names no licence. The sentences need no
tool from outside and no list to keep up to date.

**Rejected**:

- the whole text compared with the texts of SPDX - the copyright lines and the spacing differ from
  module to module, and the texts would have to be kept here
- a licence scanner from outside - a new tool in the chain, which the threat of an outdated
  toolchain asks to keep small

**Decision**: a licence that a package names itself - the field `license` of `package-lock.json`,
the field `L` of an Alpine package - is taken as it is where it has the form of an SPDX expression:
identifiers joined by AND, OR or WITH. A licence named in words, such as "2-clause BSD-like
license", is unknown; Open shows the words.

**Why**: npm and Alpine name the licence in SPDX already. Words are no identifier: the check of the
licences (PROC_8) cannot compare them, so a human has to look.

**Rejected**: the identifiers checked against the list of SPDX - the list would have to be kept
here. The known limit: an identifier of the right form that SPDX does not list, such as
`Public-Domain`, passes.

**Decision**: the packages of an image are read by `docker run --rm --entrypoint cat <image>
/lib/apk/db/installed`, on the image built at the baseline.

**Why**: the image is what is delivered; its database of packages names what it holds, the
Dockerfile only what it asks for.

**Rejected**: unpacking the layers of `docker save` - the same content, with much more code.

**Decision**: the tool is the version of the commit of tools it was built from, as Go
records it in the build, with `-dirty` where the working tree had changes. A run with `go run`
records none and shows `(devel)`, so a release builds the tool first.

**Why**: the version needs no care by hand, and it names the code that wrote the SBOM.

**Rejected**: a version in the code - it would have to be raised by hand and can drift.

## licence check

Checks the licences of `sbom.md` against Apache-2.0 (TOOL_22; SR_47 to SR_50 in
[requirements/software-requirements.yaml](requirements/software-requirements.yaml)). It reads `sbom/sbom.md` of the
repo of a subsystem, and `licences_assessed.yaml` where the root holds one. It prints every package
that fails with its PURL and its licence, and exits with 1 where one fails.

```bash
cd tools
go build -o licencecheck ./licence/cmd/licencecheck
./licencecheck -root ../specs-and-deploy-process/../storages
```

An entry of `licences_assessed.yaml`:

```yaml
- purl: pkg:apk/alpine/nginx@1.30.5-r1
  licence: BSD-2-Clause
  reason: the text of nginx is the BSD-2-Clause
```

The code is the component `licence`: the package `licence/check` and the command
`licence/cmd/licencecheck`.

**Decision**: the check tells two kinds of package apart. A package linked into the code of the
subsystem - a Go module, an npm package - needs a licence that fits Apache-2.0. A package that lies
beside it in an image - an Alpine package - may have any licence that is known. An unknown licence
fails both.

**Why**: a licence such as the GPL binds the code it is linked with, not a program that only lies
beside it. The image delivers such programs: busybox, the shell of Alpine, is GPL-2.0-only.

**Rejected**:

- one list for every package - every image on Alpine would fail
- any known licence for every package - a Go module under the GPL would pass

**Decision**: a licence that a human has assessed for one package is kept in
`licences_assessed.yaml` in the root of the repo of the subsystem: the PURL with its version, the
licence, and the reason. The check takes that licence in place of the one in `sbom.md`.

**Why**: some packages name their licence in words, such as nginx with "2-clause BSD-like
license". A human can read the text and name the licence; the check cannot. The version is part of
the PURL because a licence can change from one version to the next.

**Rejected**:

- the PURL without its version - an update would keep an assessment made for another text
- a list in specs-and-deploy-process for every subsystem - the packages differ per subsystem, and so does
  its baseline
- the name `licences_whitelist.yaml` - the file allows no licence; it names the licence of a
  package

## build steps

The build steps of every repo (TOOL_23 to TOOL_26; SR_51 to SR_58 in
[requirements/software-requirements.yaml](requirements/software-requirements.yaml)): build, linters and tests fail; the
report on test coverage and structural debt blocks nothing.

Where a pull request changes `sbom.md`, the job `build` also runs `steps.sh sbom` (TOOL_28, SR_67):
it builds each image the repo names in the input `images`, one `name=Dockerfile` per line, and runs
`sbom -check` with them. So a pull request with an `sbom.md` that no longer fits its head cannot be
merged.

The workflow `.github/workflows/build.yml` has a job for each: `build`, `lint`, `test` and
`report`. Each runs `.github/build/steps.sh` in the root of the repo. A Go module is every directory
with a `go.mod`, a JavaScript package every directory with a `package-lock.json`. A package names
`build` and `test` in the scripts of its `package.json`, and `coverage` where it reports its test
coverage. The script runs by hand too, with go, golangci-lint v2, deadcode and node on the `PATH`:

```bash
../tools/.github/build/steps.sh lint
../tools/.github/build/steps.sh sbom storages=Dockerfile
```

`.github/build` holds the configurations: `.golangci.yml` for the gate, `debt.golangci.yml` for the
structural debt, and `eslint.config.js`. They lie there, not in the root, because a YAML file outside
`.github` is our data and names a schema.

Where a caller passes the input `test` as false, the job `test` is left out and reported as
skipped, which a required check `build / test` takes as passed (SR_133). A caller does so where the
tests have nothing to say, e.g. trace for a pull request that changes only specification;
`baseline.yml` never does.

Where a caller passes a commit as the input `base`, the job `test` tests only what the files
changed since it touch (SR_134). These are the Go packages whose folder holds such a file, and the
packages that import them, in their code or their tests. A file in a folder without Go counts for
the nearest folder above with Go. A changed `go.mod` or `go.sum` tests its whole module. A
JavaScript package is tested only where a file of it changed. So a configuration read by one test
runs that test, not all of them. `testscope` (`testscope/cmd/testscope`) finds the packages, and
`steps.sh test` runs them where `BASE` is set; the log of the job lists them first. A caller passes
e.g. `github.event.pull_request.base.sha`. `baseline.yml` never does, so every baseline tests
everything.

```bash
BASE=origin/main ../tools/.github/build/steps.sh test
```

Where the input `object-code` is true, as `baseline.yml` sets it, `build` keeps its outputs, `test`
the coverage of its run, and a job `object-code` writes from both the sections of the object code
report (section objectcode).

The code is the component `ci`: the workflow and the files of `.github/build` but `baseline.sh`.
The helpers `steps.sh` shares with `baseline.sh` lie in `common.sh`.

**Decision**: the build steps are one reusable workflow, `.github/workflows/build.yml` of tools,
which every repo calls; until 2026-11-12 it lay in specs-and-deploy-process:

```yaml
jobs:
  build:
    uses: treporting/tools/.github/workflows/build.yml@main
    with:
      images: |
        storages=Dockerfile
```

**Why**: a reusable workflow may lie in any public repo. Here the requirement, the code and its
`@implements` stay in one place, beside the tools it uses.

**Rejected**: a repo `treporting/.github` - one more repo with a baseline of its own, its SRs apart
from its code.

**Decision**: the linters are configured once, by `.golangci.yml` and `eslint.config.js` of
tools, for every repo.

**Why**: every repo is held to the same rules, and a change of them is a change of an SR with its
review.

**Rejected**: a configuration in each repo - it can drift from repo to repo unnoticed. The cost of
the decision: an exception is made at its place, as `#nosec` with its reason, not by a path here.

**Decision**: the structural debt is what nothing uses - unused and unparam with `--tests=false`,
and deadcode - and every function of a cyclomatic complexity of 15 and more (gocyclo). The test
coverage of Go is measured with `-coverpkg=./...`.

**Why**: code nothing uses, and a function too complex to test, are what grows unseen. With
`--tests=false` a function only the tests still call is named. With `-coverpkg` a test counts for
the package it reaches, not only for its own. 15 is the example gocyclo gives; a report blocks
nothing, so the stricter bound costs nothing.

**Rejected**:

- unused and unparam in the linters of the gate - they report on the line of a declaration, which
  does not change when its last caller goes
- the bound 30 of golangci-lint - it names hardly any function

## baseline

Prepares the baseline of a repo (TOOL_27; SR_60 to SR_65 in
[requirements/software-requirements.yaml](requirements/software-requirements.yaml)). Whoever wants one opens a ticket with the
template Baseline and names the label in it. Whoever may label tickets of the repo sets the label
`baseline` on it. The caller of the repo, `.github/workflows/ticket-baseline.yml`, then runs
`.github/workflows/baseline.yml` of tools. A repo below another names it with `above`, such as
`treporting/specs-and-deploy-process`: the steps read its schemas and `levels.yaml`. With `approval-base` the
approvals are checked only in the files changed since that commit - in tools its first commit, as
every approval before it has its review in specs-and-deploy-process.

The tools and the repo above come at the tags of their baselines (TOOL_27, SR_111 to SR_113): the
caller names the commit of the tag of tools after the `@` of `uses`, the tag in a comment beside it and
once more as `tools-ref`, as `uses` takes no expression, and the tag of the repo above as `above-ref`.
The commit, not the tag: where the tag is a signed one, GitHub looks for the `build.yml` that
`baseline.yml` calls at the object of the tag, not at its commit, and the call fails before a job
runs. In tools, the tools are the head itself and `tools-ref` stays empty. A pull request raises the
tags before a baseline:

```yaml
    uses: treporting/tools/.github/workflows/baseline.yml@0398e569b70945026ffc604211022110421fbcca # T0471.0
    with:
      tools-ref: T0471.0
      above: treporting/specs-and-deploy-process
      above-ref: T0471
    secrets: inherit
```

The tests of a repo may read another repo than the one whose schemas the steps read: those of
trace hold the routes of the reporter against `architecture/rest-api-trace.json` of
specs-and-deploy-product. The caller names that repo with `tests-above` and its tag with
`tests-above-ref` (SR_135). The jobs of `build.yml` then read it as their repo above; the schemas and
`levels.yaml` stay those of `above`. `start` fails where `tests-above-ref` names no tag of it.

```yaml
      above: treporting/specs-and-deploy-process
      above-ref: T051
      tests-above: treporting/specs-and-deploy-product
      tests-above-ref: P051
```

1. `start`: reads the label from the field Label of the ticket - letters, digits, `.`, `_` and `-`
   only, as it becomes a tag. It fails where the field is empty, or where the branch
   `<ticket number>-baseline-<label>`, the tag `<label>` or another run of the caller exists, or
   where `tools-ref` or `above-ref` names no tag of its repo.
2. `build`: the jobs of `build.yml` on the head of `main` as the ticket event names it, from the same
   commit of tools as `baseline.yml`, with the tools and the repo above at their tags.
3. `sbom`: `baseline.sh <label> <ticket number> [name=Dockerfile]...` builds the images,
   writes `sbom.md` with both tags in its table made with, and its entry in `documents.yaml`,
   checks the licences, and checks the
   approvals of every approved object (approvalcheck, SR_82) and the links whose both ends the repo
   holds (linkcheck, SR_132). It writes the test reports, and the
   object code report from the sections of the job `object-code` of `build` (SR_120). Last it checks
   that each subsystem has its reports (reportcheck, SR_138). Where it passes, it
   pushes the branch with one commit and opens the pull request, with a token of the GitHub App
   `treporting-baseline` (devops.md, section Baseline).
4. `result`: a comment on the ticket - the pull request, or the step that failed, with the link to
   the run, and each report a subsystem lacks.

To start it again, take the label `baseline` off the ticket and set it again. The step runs by hand
too, in the root of the repo; it writes `sbom/sbom.md` and `documents.yaml` and opens nothing:

```bash
TOOLS_TAG=T046.0 ABOVE_TAG=T046 ../tools/.github/build/baseline.sh 1.2.0 343 storages=Dockerfile
```

By hand, the tools and the repo above are the checkouts it runs from; `TOOLS_TAG` and `ABOVE_TAG` only
name them in sbom.md, so they are checked out at these tags first.

The code is the component `baseline`: the two workflows, the template, and `.github/build/baseline.sh`.

**Decision**: every job of a run checks out `github.sha`, the head of `main` when the label was set.

**Why**: `main` may move while the run lasts. Each job checks out on its own; with the head of each
moment, sbom.md could describe another commit than the one built and tested.

**Rejected**: the head of `main` in each job - shorter, and wrong as soon as a pull request is merged
during the run.

## pdf

Makes the documents of a commit or tag into one ZIP of PDFs (TOOL_1, TOOL_2, TOOL_30, TOOL_31;
SR_68 to SR_74 in [requirements/software-requirements.yaml](requirements/software-requirements.yaml)). It reads the repo at the
ref without checking it out: `documents.yaml`, and the Markdown of every document it names. The ZIP
`<repo>-<ref>-documents.zip` holds one PDF per document, named after its path, and `index.pdf`,
which lists every document with its title, version, revision and status.

- the header of a page: the title of the document, the name of the repo
- the footer: the date of the commit of the ref, page x of y, and the path, version, revision and
  status of the document, such as `devops.md · 2.1.1 · a1b2c3d · approved` - the version and status
  from `documents.yaml` at the ref, the revision the last commit up to the ref that changed the file
- A4, margins of 2 cm at top and bottom, 1.5 cm at the sides

Markdown is rendered as GitHub renders it (goldmark with its extension GFM), and printed by headless
Chrome (chromedp). A document with a Mermaid diagram loads Mermaid 11.4.1 from jsDelivr, with the
hash of the script: Chrome refuses a script that differs, and the run fails.

The workflow `.github/workflows/pdf.yml` runs it, a reusable workflow that each repo calls with a
workflow of its own, started by hand: Actions, pdf, Run workflow, with
the commit or tag. The ZIP is an artifact of the run, to download from there; GitHub keeps it 90
days, and the ZIP of a tag can be made again. By hand, from the checkout of tools, with Google Chrome or Chromium
installed:

```bash
go run ./pdf/cmd/pdf -root ../specs-and-deploy-process -ref T044 -out ..
```

## testreport

Writes the test report of a test level as `testreports/<test level>.md` beside `testcases/`
(TOOL_34; SR_88 to SR_98 and SR_104 in [requirements/software-requirements.yaml](requirements/software-requirements.yaml)),
from the junit.xml of a run of the tests. A test that fails does not fail it; the run of the tests
does. In a baseline each subsystem gets one for each file of test cases it has, and that of its
software requirements, `testreports/software.md`, where it has none (SR_99). With `-store` it copies each junit.xml into `testreports/` beside the test report, named in
`testreports/<ts>_<test level>.yaml`, as sbom does with its original data.

```bash
cd tools
go install gotest.tools/gotestsum@v1.12.3
gotestsum --junitfile junit-go.xml -- -tags integration ./...
echo "Go $(go env GOVERSION)" >junit-go.runtime
go build -o testreport ./testreport/cmd/testreport
./testreport -root . -dir . -level r5tc -junit junit-go.xml \
  -made-by "gotestsum --junitfile junit-go.xml -- -tags integration ./..." -runtimes junit-go.runtime
```

The code is the component `testreport`: the package `testreport/write` and the command
`testreport/cmd/testreport`. It uses the entry in `documents.yaml` of the component `sbom`.

**Decision**: a test procedure is a test function of Go, or an `it` or `test` of Vitest, with an
`@implements` or an `@verifies` in the comment above it. Its result in the junit.xml is found by its
package and name for Go, by its file and the end of its name for Vitest.

**Why**: gotestsum names a test by the import path of its package; Vitest by its file, relative to
its own root, and by the names of its describe blocks before its own.

**Rejected**: `go test -json` as input - Vitest does not write it; JUnit XML is written by both.

## objectcode

Writes the object code report of each subsystem as `<subsystem>/testreports/object-code.md` (TOOL_35;
SR_115 to SR_120 in [requirements/software-requirements.yaml](requirements/software-requirements.yaml)): for each build output
of the subsystem a section with a row per function of its source code - whether it is in the output and the hash of
its code there; the columns of the coverage hold `-`. A Go binary is read by `go tool objdump`. A
JavaScript bundle is read by its source map, the functions of the source from the
`coverage-final.json` of istanbul, as Vitest writes it. A bundle without its source map or without the coverage gets its head and a note that
says which; the report does not fail on it. A subsystem is a folder that holds `requirements/`, and
a build output belongs to the one whose folder holds its main package or its bundle, the innermost
where they nest: in trace `extractor/` for extractor-trace and extractyaml, in tools the root. An
output in no subsystem is in no report.

It writes the coverage report of each subsystem as `<subsystem>/testreports/coverage.md` too
(TOOL_26; SR_137): a section per language with a row per function in the folder of the subsystem
and in no subsystem inside it - whether the tests call it and how many of its statements they run -
and the total. `-coverage-section go` writes the section of Go from the coverage profile given,
`-coverage-section js` that of JavaScript from the `coverage-final.json` given; `-document
-coverage-report` makes the report of the sections given.

A call writes the section of one output to the standard output; `-document` makes the report of
the sections given below the folder `-dir`, the root where it is empty, and sets its entry in
`documents.yaml`:

```bash
cd tools
go build -o annotationcheck ./annotation/cmd/annotationcheck
go run ./objectcode/cmd/objectcode -binary annotationcheck -main ./annotation/cmd/annotationcheck \
  >annotationcheck.md
go run ./objectcode/cmd/objectcode -document -dir . annotationcheck.md
```

In the build steps, the outputs are every main package of each Go module, and every `.js` that
`npm run build` leaves in a package and git does not track. The tools a bundle names are those of
webpack, vite, rollup, esbuild, @babel/core and terser in its `node_modules`, its configuration the
files `*.config.*` and `.babelrc` of the package. Each section goes into `$SECTIONS/<subsystem>/`,
beside them `coverage-go.md` and `coverage-js-<package>.md` of each subsystem, and `baseline.sh`
makes both reports of each of these folders:

```bash
OUTPUTS=/tmp/oc/outputs ../tools/.github/build/steps.sh build
COVERAGE=/tmp/oc/coverage ../tools/.github/build/steps.sh test
OUTPUTS=/tmp/oc/outputs COVERAGE=/tmp/oc/coverage SECTIONS=/tmp/oc/sections ../tools/.github/build/steps.sh objectcode
```

Apart from a baseline, `.github/workflows/object-code.yml` writes the report at any time (SR_121,
SR_122), a reusable workflow that each repo calls with a workflow of its own, in tools
`ticket-object-code.yml`. It runs the jobs of `build.yml` with `object-code` true, on the commit
given:

- by the label `object-code` on a ticket of the repo: the head of `main` as the ticket event names
  it. It pushes the report of each subsystem on the branch `<ticket number>-object-code` and opens a pull request
  naming the ticket, with a token of the GitHub App `treporting-baseline`. It fails where the branch
  exists.
- by hand - Actions, ticket-object-code, Run workflow - with a commit or tag: the reports are the
  artifact `object-code-report` of the run, and nothing is written to the repo. It fails where the
  commit or tag does not exist.

Where a test fails, the run fails, and the report is still written. In tools at a commit or tag, the steps are those of `tools-ref`, `main`, as those of an
old commit may lack one.

The code is the component `objectcode`: the package `objectcode/write`, the command
`objectcode/cmd/objectcode`, and the workflows `object-code.yml` and `ticket-object-code.yml`. It uses the Change history of the component `testreport` and the entry
in `documents.yaml` of the component `sbom`.

**Decision**: the report is written from the outputs the job `build` built, kept as artifacts of the
run.

**Why**: the report names the code that was built and tested, not that of a build of its own.

**Rejected**: a job that builds and tests once more - simpler, but its outputs are another build.

**Decision**: the columns `Called by tests` and `Statements` stay in the table, with `-` in every
row.

**Why**: no coverage is measured on the object code, as it is not instrumented; the coverage of the
`go test` profile and of istanbul is that of the source code, in `coverage.md`. Instrumented object
code would fill the columns.

**Rejected**: the columns removed - instrumented object code would need them back, and extractyaml
of trace reads them, taking `-` in both as no coverage.

## reportcheck

Checks in the baseline that each subsystem - a folder that holds `requirements/` - has its reports
(TOOL_27; SR_138 in [requirements/software-requirements.yaml](requirements/software-requirements.yaml)), after `baseline.sh` wrote them and before the
branch with sbom.md is pushed:

- the test report `testreports/<file>.md` of each file `testcases/<file>.yaml`, or
  `testreports/software.md` where it has none and has `requirements/software-requirements.yaml`
- its coverage report `testreports/coverage.md`, with the section Go where it has a Go file that is
  no test, and the section JavaScript where it has a `package-lock.json` - each in its folder and in
  no subsystem inside it
- a section `## <file>` in its `testreports/object-code.md` for each build output whose main package
  or bundle lies in it, the innermost where they nest
- in the original data of `sbom/sbom.md`, the go.mod nearest above each of its Go files and each of
  its `package-lock.json`, by the names sbom gives them

A build output that lies in no subsystem is a gap too. The outputs come from
`$SECTIONS/outputs.txt`, the list of the build that `steps.sh objectcode` keeps beside the sections.
reportcheck prints every gap, writes them into the file `-gaps` names, and exits with 1 where there
is one. `baseline.yml` puts them into the comment on the ticket.

```bash
reportcheck -root . -outputs "$SECTIONS/outputs.txt" -gaps gaps.txt
```

**Decision**: it fails the baseline; a missing report is a gap of the baseline, not a finding to
read later.

**Why**: P052.0 of connector passed every step with no object code report and a test report of one
subsystem only. Every step wrote what it could without failing, and no step asked for what was
missing.

**Rejected**: a list of the gaps in the log, the baseline passing - as with P052.0, a gap no one
reads goes into the baseline.

## Open

- `treporting = 1_tools` - **Checks of the code repos**: not set up yet. They are to call
  `build.yml` of tools.

## Change history

| Version | Date | Change | Reason | By |
|---|---|---|---|---|
| 1.1.1 | 2026-10-28 | - | #272 | Claude Opus 5.5 and Mathias Fischer, authors; Mathias Fischer, reviewer |
| 2.1.1 | 2026-10-28 | annotationcheck | #279 | Claude Opus 5.5, author; Mathias Fischer, reviewer |
| 3.1.1 | 2026-10-28 | uplinkcheck; linkcheck | #280 | Claude Opus 5.5, author; Mathias Fischer, reviewer |
| 4.1.1 | 2026-10-28 | The component review | #290 | Claude Opus 5.5, author; Mathias Fischer, reviewer |
| 5.1.1 | 2026-10-28 | Who changed a requirement | #40 | Claude Opus 5.5, author; Mathias Fischer, reviewer |
| 6.1.1 | 2026-10-28 | The chain of a tool; Who changed a requirement; Who the author of a requirement or a document is; reviewcheck; reviewskeleton; schemacheck; rulesetcheck; annotationcheck; uplinkcheck; linkcheck | #291 | Claude Opus 5.5, author; Mathias Fischer, reviewer |
| 7.1.1 | 2026-10-29 | annotationcheck; linkcheck | #283 | Claude Opus 5.5, author; Mathias Fischer, reviewer |
| 8.1.1 | 2026-10-29 | reviewskeleton | #304 | Claude Opus 5.5, author; Mathias Fischer, reviewer |
| 9.1.1 | 2026-10-29 | reviewcheck; reviewskeleton | #307 | Claude Opus 5.5, author; Mathias Fischer, reviewer |
| 10.1.1 | 2026-10-29 | The component review | #303 | Claude Opus 5.5, author; Mathias Fischer, reviewer |
| 11.1.1 | 2026-10-29 | Where the tools live; linkcheck; Open | #322 | Claude Opus 5.5, author; Mathias Fischer, reviewer |
| 12.1.1 | 2026-10-30 | Open | #322 | Claude Opus 5.5, author; Mathias Fischer, reviewer |
| 13.1.1 | 2026-10-30 | Change history | #323 | Claude Opus 5.5, author; Mathias Fischer, reviewer |
| 14.1.1 | 2026-10-30 | Who the author of a requirement or a document is | #320 | Claude Opus 5.5, author; Mathias Fischer, reviewer |
| 15.1.1 | 2026-10-31 | sbom | #343 | Claude Opus 5.5, author; Mathias Fischer, reviewer |
| 16.1.1 | 2026-10-31 | licence check | #343 | Claude Opus 5.5, author; Mathias Fischer, reviewer |
| 17.1.1 | 2026-10-31 | licence check | #343 | Claude Opus 5.5, author; Mathias Fischer, reviewer |
| 18.1.1 | 2026-10-31 | build steps; Open | #342 | Claude Opus 5.5, author; Mathias Fischer, reviewer |
| 19.1.1 | 2026-10-31 | build steps | #342 | Claude Opus 5.5, author; Mathias Fischer, reviewer |
| 20.1.1 | 2026-11-01 | sbom | #343 | Claude Opus 5.5, author; Mathias Fischer, reviewer |
| 21.1.1 | 2026-11-01 | sbom; build steps | #343 | Claude Opus 5.5, author; Mathias Fischer, reviewer |
| 22.1.1 | 2026-11-01 | baseline | #343 | Claude Opus 5.5, author; Mathias Fischer, reviewer |
| 23.1.1 | 2026-11-01 | sbom; Open | #370 | Claude Opus 5.5, author; Mathias Fischer, reviewer |
| 24.1.1 | 2026-11-01 | pdf | #392 | Claude Opus 5.5, author; Mathias Fischer, reviewer |
| 25.1.1 | 2026-11-02 | The component review; approvalcheck; baseline | #399 | Claude Opus 5.5, author; Mathias Fischer, reviewer |
| 26.1.1 | 2026-11-02 | reviewcheck; reviewskeleton | #153 | Claude Opus 5.5, author; Mathias Fischer, reviewer |
| 27.1.1 | 2026-11-03 | approvalcheck: an open review result | #429 | Claude Opus 5.5, author; Mathias Fischer, reviewer |
| 28.1.1 | 2026-11-03 | sbom; approvalcheck: a generated document is a completed record | #423 | Claude Opus 5.5, author; Mathias Fischer, reviewer |
| 29.1.1 | 2026-11-03 | linkcheck: the targets of a test case | #449 | Claude Opus 5.5, author; Mathias Fischer, reviewer |
| 30.1.1 | 2026-11-04 | testreport | #438 | Claude Opus 5.5, author; Mathias Fischer, reviewer |
| 31.1.1 | 2026-11-04 | sbom; licence check; baseline: sbom.md in sbom/ | #491 | Claude Opus 5.5, author; Mathias Fischer, reviewer |
| 32.1.1 | 2026-11-05 | sbom: Original data and -store | #480 | Claude Opus 5.5, author; Mathias Fischer, reviewer |
| 33.1.1 | 2026-11-05 | reviewcheck: -base | #497 | Claude Opus 5.5, author; Mathias Fischer, reviewer |
| 34.1.1 | 2026-11-05 | testreport: -store | #492 | Claude Opus 5.5, author; Mathias Fischer, reviewer |
| 35.1.1 | 2026-11-12 | schemacheck, uplinkcheck, linkcheck: -above | #638 | Claude Opus 5.5, author; Mathias Fischer, reviewer |
| 36.1.1 | 2026-11-12 | Where the tools live: a repo of its own; links and paths from this repo; the numbers of the tickets above name those of specs-and-deploy | specs-and-deploy#639 | Claude Opus 5.5, author; Mathias Fischer, reviewer |
| 37.1.1 | 2026-11-12 | approvalcheck: -above | specs-and-deploy#639 | Claude Opus 5.5, author; Mathias Fischer, reviewer |
| 38.1.1 | 2026-11-12 | build steps, baseline, pdf: from specs-and-deploy into tools | specs-and-deploy#639 | Claude Opus 5.5, author; Mathias Fischer, reviewer |
| 39.1.1 | 2026-11-13 | specs-and-deploy is named specs-and-deploy-process | specs-and-deploy-process#641 | Claude Opus 5.5, author; Mathias Fischer, reviewer |
| 40.1.1 | 2026-11-15 | baseline: `baseline.sh` of its own, the shared helpers in `common.sh` | #12 | Claude Opus 5.5, author; Mathias Fischer, reviewer |
| 41.1.1 | 2026-11-15 | baseline: the tools and the repo above at the tags of their baselines, named in sbom.md | #18 | Claude Opus 5.5, author; Mathias Fischer, reviewer |
| 42.1.1 | 2026-11-17 | Keys without a leading zero | treporting/specs-and-deploy-process#679 | Claude Opus 5.5, author; Mathias Fischer, reviewer |
| 43.1.1 | 2026-11-18 | baseline: the caller names the commit of the tag of tools after the @ | #34 | Claude Opus 5.5, author; Mathias Fischer, reviewer |
| 44.1.1 | 2026-11-20 | build steps; baseline; objectcode | #37 | Claude Opus 5.5, author; Mathias Fischer, reviewer |
| 45.1.1 | 2026-11-20 | objectcode: object-code.yml | #37 | Claude Opus 5.5, author; Mathias Fischer, reviewer |
| 46.1.1 | 2026-11-21 | reviewskeleton: -file, where an id is not unique in the repo | #49 | Claude Opus 5.5, author; Mathias Fischer, reviewer |
| 47.1.1 | 2026-11-23 | uplinkcheck: component and interface; linkcheck: no entry of `allocated` | #57 | Claude Opus 5.5, author; Mathias Fischer, reviewer |
| 48.1.1 | 2026-11-25 | baseline; linkcheck: -fail | #71 | Claude Opus 5.5, author; Mathias Fischer, reviewer |
| 49.1.1 | 2026-11-30 | reviewskeleton, approvalcheck, reviewcheck: the file once in the head of a review result | #74 | Claude Opus 5.5, author; Mathias Fischer, reviewer |
| 50.1.1 | 2026-12-14 | build steps: the input test | #81 | Claude Opus 5.5, author; Mathias Fischer, reviewer |
| 51.1.1 | 2026-12-15 | schemacheck: a compose file of docker is not checked | #84 | Claude Opus 5.5, author; Mathias Fischer, reviewer |
| 52.1.1 | 2026-12-15 | build steps: the input base | #88 | Claude Opus 5.5, author; Mathias Fischer, reviewer |
| 53.1.1 | 2026-12-15 | baseline: the repo the tests read | #94 | Claude Opus 5.5, author; Mathias Fischer, reviewer |
| 54.1.1 | 2026-12-18 | baseline: rest-api-trace.json, the new name of the contract of reporter-trace | #119 | Claude Opus 5.5, author; Mathias Fischer, reviewer |
| 55.1.1 | 2026-12-19 | objectcode: the object code report of each subsystem below its folder | #121 | Claude Opus 5.5, author; Mathias Fischer, reviewer |
| 56.1.1 | 2026-12-20 | testreport: the runtimes of each junit.xml with -runtimes, a test report lists only those of its tests | #117 | Claude Opus 5.5, author; Mathias Fischer, reviewer |
| 57.1.1 | 2026-12-20 | schemacheck: a rationale beside an uplink | #118 | Claude Opus 5.5, author; Mathias Fischer, reviewer |
| 58.1.1 | 2026-12-22 | the software requirements in requirements/software-requirements.yaml, as in every subsystem | #137 | Claude Opus 5.5, author; Mathias Fischer, reviewer |
| 59.1.1 | 2026-12-22 | testreport, objectcode: the test report and the coverage report of each subsystem, a folder that holds requirements/ | #136 | Claude Opus 5.5, author; Mathias Fischer, reviewer |
| 60.1.1 | 2026-12-22 | baseline, reportcheck: the check that each subsystem has its reports | #134 | Claude Opus 5.5, author; Mathias Fischer, reviewer |
| 61.1.1 | 2026-12-23 | objectcode: - in the columns of the coverage, as none is measured on the object code | #152 | Claude Opus 5.5, author; Mathias Fischer, reviewer |
