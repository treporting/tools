#!/usr/bin/env bash
# The baseline of every repo (TOOL_27), run by .github/workflows/baseline.yml in the root of the
# repo; the same script runs by hand.
#
#	baseline.sh <label> <ticket number> [name=Dockerfile]...
#
# It builds the images, writes sbom.md with the label and the ticket, and checks its licences, the
# approvals and the links whose both ends the repo holds; it exits with 1 where they do not fit.
# Last it checks that each subsystem has its reports, and exits with 1 where one lacks one; GAPS,
# where set, names the file it writes each gap into. Where JUNIT names a directory - the junit.xml
# that steps.sh test wrote there - it writes the test report of each test level from them.
#
# ABOVE names the root of the repo above - specs-and-deploy-process for the tools: baseline takes the schemas
# and levels.yaml from there. APPROVAL_BASE, where set, is the commit baseline checks the approvals
# against: in tools, the first commit, as every approval before it has its review in specs-and-deploy-process.
# TOOLS_TAG and ABOVE_TAG, where set, are the tags of the baselines of the tools and of the repo
# above it runs with; sbom names them in sbom.md (SR_113).
#
# It needs go and docker on the PATH.
set -uo pipefail

# shellcheck source=common.sh
. "$(dirname "$0")/common.sh"

#	@implements SR_63@1.1.1, SR_82@2.1.3, SR_120@3.1.1, SR_132@1.1.1, SR_138@1.1.1
baseline() {
	local label="$1" ticket="$2" bin_sbom bin_licence bin_approval bin_link bin_testreport bin_objectcode bin_report kinds
	shift 2
	#	every tool before the first of them writes, so that none is built from a changed working
	#	tree and records its revision with -dirty
	bin_sbom="$(tool sbom/cmd/sbom)"
	bin_licence="$(tool licence/cmd/licencecheck)"
	bin_approval="$(tool review/cmd/approvalcheck)"
	bin_link="$(tool link/cmd/linkcheck)"
	bin_testreport="$(tool testreport/cmd/testreport)"
	bin_objectcode="$(tool objectcode/cmd/objectcode)"
	bin_report="$(tool reportcheck/cmd/reportcheck)"
	build_images "$@"
	run . "$bin_sbom" -label "$label" -ticket "$ticket" ${TOOLS_TAG:+-tools "$TOOLS_TAG"} \
		${ABOVE_TAG:+-above "$ABOVE_TAG"} ${image_flags[@]+"${image_flags[@]}"}
	[ "$failed" = 0 ] || return
	run . "$bin_licence" -root .
	#	every approved object of the head, after the licences - or those changed since APPROVAL_BASE
	run . "$bin_approval" -root . ${ABOVE:+-above "$ABOVE"} ${APPROVAL_BASE:+-base "$APPROVAL_BASE"}
	#	the links whose both ends the repo holds, so without the repo above: a link to an object there
	#	blocks the baseline that holds that object (traceability.md, section Where a suspect link blocks)
	kinds=annotation/kinds.yaml
	[ -f kinds.yaml ] && kinds=kinds.yaml
	run . "$bin_link" -root . -kinds "$kinds" -fail
	[ "$failed" = 0 ] || return
	if [ -n "${JUNIT:-}" ]; then
		testreports "$bin_testreport" "$label" "$ticket"
	fi
	if [ -n "${SECTIONS:-}" ]; then
		objectcodereport "$bin_objectcode" "$label" "$ticket"
		coveragereport "$bin_objectcode" "$label" "$ticket"
	fi
	#	every report of each subsystem, after they are written: GAPS, where set, gets each gap for
	#	the ticket
	run . "$bin_report" -root . ${SECTIONS:+-outputs "$SECTIONS/outputs.txt"} ${GAPS:+-gaps "$GAPS"}
}

#	objectcodereport <bin> <label> <ticket>: write with the objectcode at <bin> the object code report
#	of each subsystem from its sections, $SECTIONS/<subsystem>/*.md, in the order of their names
#
#	@implements SR_120@3.1.1
objectcodereport() {
	local sections s sub
	while IFS= read -r sub; do
		sections=()
		for s in "$SECTIONS/$sub"/[0-9]*.md; do
			[ -e "$s" ] && sections+=("$s")
		done
		[ ${#sections[@]} -gt 0 ] || continue
		run . "$1" -document -root . -dir "$sub" -label "$2" -ticket "$3" "${sections[@]}"
	done < <(cd "$SECTIONS" && find . -name '[0-9]*.md' -exec dirname {} \; | sed 's#^\./##' | sort -u)
}

#	coveragereport <bin> <label> <ticket>: write with the objectcode at <bin> the coverage report of
#	each subsystem from its sections, $SECTIONS/<subsystem>/coverage-*.md, Go first
#
#	@implements SR_137@1.1.1
coveragereport() {
	local sections s sub
	while IFS= read -r sub; do
		sections=()
		for s in "$SECTIONS/$sub"/coverage-go.md "$SECTIONS/$sub"/coverage-js-*.md; do
			[ -e "$s" ] && sections+=("$s")
		done
		[ ${#sections[@]} -gt 0 ] || continue
		run . "$1" -document -coverage-report -root . -dir "$sub" -label "$2" -ticket "$3" "${sections[@]}"
	done < <(cd "$SECTIONS" && find . -name 'coverage-*.md' -exec dirname {} \; | sed 's#^\./##' | sort -u)
}

#	testreports <bin> <label> <ticket>: write with the testreport at <bin> the test reports of each
#	subsystem - one for each test level it has a file of test cases of, testcases/<file>.yaml with its
#	level in its head, and that of its software requirements (r5tc) where it has none - from every
#	junit.xml in $JUNIT, each with the runtimes and test runners its .runtime file names
#
#	@implements SR_99@3.1.1, SR_90@1.2.1
testreports() {
	local bin="$1" label="$2" ticket="$3" sub file level xml files
	local flags=()
	for xml in "$JUNIT"/*.xml; do
		[ -e "$xml" ] || continue
		flags+=(-junit "$xml" -made-by "$(cat "${xml%.xml}.cmd")" -runtimes "${xml%.xml}.runtime")
	done
	[ ${#flags[@]} -gt 0 ] || return
	for sub in $(subsystems); do
		files="$(find "$sub/testcases" -maxdepth 1 -name '*.yaml' 2>/dev/null | sort)"
		if [ -z "$files" ]; then
			[ -f "$sub/requirements/software-requirements.yaml" ] || continue
			run . "$bin" -root . -dir "$sub" -level r5tc -label "$label" -ticket "$ticket" \
				-levels "${ABOVE:-.}/levels.yaml" "${flags[@]}"
			continue
		fi
		for file in $files; do
			level="$(awk '/^level:/ {print $2; exit}' "$file")"
			run . "$bin" -root . -dir "$sub" -level "$level" -label "$label" -ticket "$ticket" \
				-levels "${ABOVE:-.}/levels.yaml" "${flags[@]}"
		done
	done
}

[ $# -ge 2 ] || {
	echo "usage: baseline.sh <label> <ticket number> [name=Dockerfile]..." >&2
	exit 2
}
baseline "$@"
exit "$failed"
