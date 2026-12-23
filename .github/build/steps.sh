#!/usr/bin/env bash
# The build steps of every repo (TOOL_23 to TOOL_26), run by .github/workflows/build.yml in the root
# of the repo; the same script runs by hand. The baseline is baseline.sh beside it.
#
#	steps.sh build|lint|test|cover|debt|objectcode
#	steps.sh sbom [name=Dockerfile]...
#
# A Go module is every directory with a go.mod, a JavaScript package every directory with a
# package-lock.json - neither below node_modules nor below a directory whose name starts with a dot.
# build, lint and test exit with 1 where a step fails. cover and debt report and exit with 0; they
# exit otherwise only where the measuring itself did not happen. sbom builds each image named from
# its Dockerfile, and exits with 1 where sbom.md does not list the packages delivered. Where JUNIT
# names a directory, test writes the junit.xml of each run there - of the Go tests and of the Vitest
# tests - for the test reports of baseline.sh. Where BASE names a commit, test tests only the
# packages the files changed since it touch, as testscope finds them; baseline.sh never sets it.
#
# For the object code report (TOOL_35): where OUTPUTS names a directory, build also builds each main
# package of each module into it, copies each bundle of each package there - each file with .js
# that npm run build leaves and git does not track, with its .map - and lists them in
# OUTPUTS/outputs.txt. Where COVERAGE names a directory, test writes there the coverage profile of
# each run of the Go tests and the coverage-final.json of the tests of each package, by Vitest.
# objectcode writes from both the section of each build output into SECTIONS, in the folder of its
# subsystem there, and exits with 2 where it cannot.
#
# It needs go, golangci-lint v2 and deadcode on the PATH, gotestsum where JUNIT is set, and node with
# npm where there is a JavaScript package.
set -uo pipefail

# shellcheck source=common.sh
. "$(dirname "$0")/common.sh"

#	@implements SR_51@1.1.1
modules() {
	find . -name go.mod -not -path '*/node_modules/*' -not -path '*/.*/*' | sed 's#/go.mod$##' | sort
}

#	@implements SR_52@1.1.1
packages() {
	find . -name package-lock.json -not -path '*/node_modules/*' -not -path '*/.*/*' | sed 's#/package-lock.json$##' | sort
}

#	slug <dir>: the name of a module or package in a file name: root, or its path with - for /
slug() {
	if [ "$1" = . ]; then
		echo root
	else
		echo "${1#./}" | tr '/' '-'
	fi
}

#	@implements SR_51@1.1.1, SR_52@1.1.1, SR_120@3.1.1
build() {
	for m in $(modules); do
		run "$m" go build ./...
		[ -z "${OUTPUTS:-}" ] || binaries "$m"
	done
	for p in $(packages); do
		run "$p" npm ci --no-audit --no-fund
		run "$p" npm run build
		[ -z "${OUTPUTS:-}" ] || bundles "$p"
	done
}

#	output <file>...: copy the files of a build output into a folder of its own in $OUTPUTS, and
#	print the path of the first there
output() {
	local n dir
	mkdir -p "$OUTPUTS"
	n="$(find "$OUTPUTS" -mindepth 2 -maxdepth 2 -path "$OUTPUTS/files/*" -type d | wc -l | tr -d ' ')"
	dir="files/$((n + 1))"
	mkdir -p "$OUTPUTS/$dir"
	cp "$@" "$OUTPUTS/$dir/"
	echo "$dir/$(basename "$1")"
}

#	binaries <module>: build each main package of the module, and list it in $OUTPUTS/outputs.txt as
#	binary <file> <module> <main package>
#
#	@implements SR_120@3.1.1
binaries() {
	local m="$1" root dir main bin
	root="$(cd "$m" && pwd)"
	for dir in $(cd "$m" && go list -f '{{if eq .Name "main"}}{{.Dir}}{{end}}' ./...); do
		main=".${dir#"$root"}"
		bin="$(mktemp -d)/$(basename "$dir")"
		run "$m" go build -o "$bin" "$main"
		[ -f "$bin" ] || continue
		echo "binary $(output "$bin") $m $main" >>"$OUTPUTS/outputs.txt"
	done
}

#	bundles <package>: list each bundle of the package in $OUTPUTS/outputs.txt as bundle <file>
#	<package>
#
#	@implements SR_120@3.1.1
bundles() {
	local p="$1" f files
	for f in $( (cd "$p" && git ls-files --others --exclude-standard -- '*.js' &&
		git ls-files --others --ignored --exclude-standard -- '*.js') | grep -v '\(^\|/\)node_modules/' | sort -u); do
		files=("$p/$f")
		[ ! -f "$p/$f.map" ] || files+=("$p/$f.map")
		echo "bundle $(output "${files[@]}") $p" >>"$OUTPUTS/outputs.txt"
	done
}

#	the packages eslint.config.js imports, installed beside it once
eslint_install() {
	[ -x "$steps/node_modules/.bin/eslint" ] && return
	(cd "$steps" && npm install --no-save --no-audit --no-fund \
		eslint@10.14.0 @eslint/js@10.0.1 globals@17.13.0) || exit 2
}

#	@implements SR_53@2.1.1, SR_54@2.1.1, SR_139@1.1.1
lint() {
	#	every test file with the tag of its test level, which the runs of test select by
	if [ -n "$(modules)" ]; then
		run . "$(tool testtag/cmd/testtagcheck)"
	fi
	for m in $(modules); do
		run "$m" golangci-lint run -c "$steps/.github/build/.golangci.yml" --build-tags unit ./...
		run "$m" golangci-lint run -c "$steps/.github/build/.golangci.yml" --build-tags integration ./...
	done
	if [ -n "$(packages)" ]; then
		eslint_install
	fi
	for p in $(packages); do
		run "$p" "$steps/node_modules/.bin/eslint" -c "$steps/.github/build/eslint.config.js" .
	done
}

#	junit <module> <kind> <flags of go test>...: run the tests of a module with gotestsum, which writes
#	their junit.xml into $JUNIT as <module>-<kind>.xml, the command that made it beside it, as
#	<module>-<kind>.cmd, and the Go they ran with, with its version, as <module>-<kind>.runtime (SR_99)
junit() {
	local m="$1" kind="$2" name cd=""
	shift 2
	name="$(echo "${m#./}" | tr '/' '-')"
	if [ "$m" = . ]; then
		name=root
	else
		cd="cd ${m#./} && "
	fi
	name="$name-$kind.xml"
	mkdir -p "$JUNIT"
	echo "${cd}gotestsum --junitfile $name -- $*" >"$JUNIT/${name%.xml}.cmd"
	echo "Go $(cd "$m" && go env GOVERSION)" >"$JUNIT/${name%.xml}.runtime"
	run "$m" gotestsum --junitfile "$JUNIT/$name" -- "$@"
}

#	vitest <package> <flags of vitest>...: run the tests of a package with npm test, which writes their
#	junit.xml into $JUNIT as <package>-vitest.xml, the command that made it beside it as
#	<package>-vitest.cmd, and the runtime and the test runner they ran with, with their versions, as
#	<package>-vitest.runtime, one per line (SR_99)
vitest() {
	local p="$1" name cd=""
	shift
	name="$(slug "$p")-vitest.xml"
	[ "$p" = . ] || cd="cd ${p#./} && "
	mkdir -p "$JUNIT"
	echo "${cd}npm test -- --reporter=default --reporter=junit --outputFile.junit=$name${*:+ $*}" >"$JUNIT/${name%.xml}.cmd"
	printf 'Node %s\nVitest %s\n' "$(node --version)" \
		"$(cd "$p" && node -p 'require("./node_modules/vitest/package.json").version')" >"$JUNIT/${name%.xml}.runtime"
	run "$p" npm test -- --reporter=default --reporter=junit "--outputFile.junit=$JUNIT/$name" "$@"
}

#	@implements SR_55@2.1.1, SR_56@1.1.1, SR_120@3.1.1, SR_134@1.1.1
test() {
	local unit integration coverage scope="" pkgs timeout=30m
	[ -z "${COVERAGE:-}" ] || mkdir -p "$COVERAGE"
	#	with the coverage of every package, as in a baseline, a package of trace takes longer than 30m
	[ -z "${COVERAGE:-}" ] || timeout=90m
	#	where BASE names a commit, only what the files changed since it touch, as testscope prints it
	if [ -n "${BASE:-}" ]; then
		scope="$("$(tool testscope/cmd/testscope)" -base "$BASE")" || exit 2
		echo "== tested for the changes since $BASE:"
		echo "${scope:-nothing}"
	fi
	for m in $(modules); do
		pkgs=(./...)
		if [ -n "${BASE:-}" ]; then
			read -r -a pkgs <<<"$(echo "$scope" | awk -v m="$m" '$1 == "go" && $2 == m { $1 = ""; $2 = ""; print }')"
			[ "${#pkgs[@]}" -gt 0 ] || continue
		fi
		unit=()
		integration=()
		if [ -n "${COVERAGE:-}" ]; then
			unit=(-coverpkg=./... "-coverprofile=$COVERAGE/$(slug "$m")-unit.out")
			integration=(-coverpkg=./... "-coverprofile=$COVERAGE/$(slug "$m")-integration.out")
		fi
		if [ -n "${JUNIT:-}" ]; then
			junit "$m" unit -race -timeout "$timeout" -tags unit ${unit[@]+"${unit[@]}"} "${pkgs[@]}"
			junit "$m" integration -race -timeout "$timeout" -tags integration ${integration[@]+"${integration[@]}"} "${pkgs[@]}"
		else
			run "$m" go test -race -timeout "$timeout" -tags unit ${unit[@]+"${unit[@]}"} "${pkgs[@]}"
			run "$m" go test -race -timeout "$timeout" -tags integration ${integration[@]+"${integration[@]}"} "${pkgs[@]}"
		fi
	done
	for p in $(packages); do
		if [ -n "${BASE:-}" ] && ! grep -qx "npm $p" <<<"$scope"; then
			continue
		fi
		run "$p" npm ci --no-audit --no-fund
		coverage=()
		[ -z "${COVERAGE:-}" ] || coverage=(--coverage --coverage.reporter=json "--coverage.reportsDirectory=$COVERAGE/$(slug "$p")")
		if [ -n "${JUNIT:-}" ]; then
			vitest "$p" ${coverage[@]+"${coverage[@]}"}
		else
			run "$p" npm test -- ${coverage[@]+"${coverage[@]}"}
		fi
	done
}

#	@implements SR_57@2.1.2
cover() {
	local profile
	profile="$(mktemp)"
	for m in $(modules); do
		echo "== $m: test coverage of MT and SwIT, with -coverpkg=./..."
		if ! (cd "$m" && go test -tags unit,integration -coverpkg=./... -coverprofile="$profile" ./... >/dev/null); then
			echo "a test failed; the coverage is of the tests that ran"
		fi
		(cd "$m" && go tool cover -func="$profile") || exit 2
	done
	for p in $(packages); do
		echo "== $p: test coverage"
		if (cd "$p" && npm pkg get scripts.coverage | grep -qv '{}'); then
			(cd "$p" && npm ci --no-audit --no-fund && npm run coverage) || exit 2
		else
			echo "no script coverage in package.json"
		fi
	done
	rm -f "$profile"
}

#	@implements SR_58@2.1.2
debt() {
	for m in $(modules); do
		echo "== $m: what nothing uses, and a cyclomatic complexity of 15 and more"
		(cd "$m" && golangci-lint run -c "$steps/.github/build/debt.golangci.yml" --tests=false ./...)
		[ $? -le 1 ] || exit 2
		#	deadcode starts from the programs, and fails where a module has none
		if [ -z "$(cd "$m" && go list -f '{{if eq .Name "main"}}{{.ImportPath}}{{end}}' ./...)" ]; then
			echo "== $m: no program, so nothing a program does not reach (deadcode)"
			continue
		fi
		echo "== $m: what no program reaches (deadcode)"
		(cd "$m" && deadcode ./...) || exit 2
	done
}

#	profile <module>: the coverage profiles of the runs of the Go tests of the module in $COVERAGE, as
#	one; nothing where there is none
profile() {
	local f first=1
	for f in "$COVERAGE/$(slug "$1")"-*.out; do
		[ -f "$f" ] || continue
		if [ "$first" = 1 ]; then
			cat "$f"
			first=0
		else
			tail -n +2 "$f"
		fi
	done
}

#	subsystem <path>: the subsystem a path from the root lies in - the innermost folder of it or above
#	it that holds requirements/, . for the root - or nothing where none does
subsystem() {
	local p="${1#./}"
	p="${p%/}"
	while [ -n "$p" ] && [ "$p" != . ]; do
		if [ -d "$p/requirements" ]; then
			echo "$p"
			return
		fi
		case "$p" in
		*/*) p="${p%/*}" ;;
		*) p="" ;;
		esac
	done
	[ ! -d requirements ] || echo .
}

#	objectcode: write the section of each build output listed in $OUTPUTS/outputs.txt, with the
#	coverage in $COVERAGE, into $SECTIONS/<subsystem>/ as <n>.md, in the order of the list - the
#	subsystem of its main package or of its bundle; an output in none has no section. The list itself
#	goes beside them as $SECTIONS/outputs.txt
#
#	@implements SR_120@3.1.1, SR_138@1.1.1
objectcode() {
	local bin n=0 kind file dir main section cover flags t c sub
	bin="$(tool objectcode/cmd/objectcode)"
	OUTPUTS="$(cd "$OUTPUTS" && pwd)" || exit 2
	COVERAGE="$(mkdir -p "$COVERAGE" && cd "$COVERAGE" && pwd)" || exit 2
	mkdir -p "$SECTIONS"
	#	the list of the outputs beside the sections, empty where there is none, for the check of the
	#	reports in the baseline
	if [ ! -f "$OUTPUTS/outputs.txt" ]; then
		echo "no build outputs"
		: >"$SECTIONS/outputs.txt"
		coveragesections "$bin"
		return
	fi
	cp "$OUTPUTS/outputs.txt" "$SECTIONS/outputs.txt"
	while read -r kind file dir main <&3; do
		n=$((n + 1))
		if [ "$kind" = binary ]; then
			sub="$(subsystem "${dir%/}/${main#./}")"
		else
			sub="$(subsystem "$dir")"
		fi
		if [ -z "$sub" ]; then
			echo "== $dir: $kind $file, in no subsystem: no section"
			continue
		fi
		mkdir -p "$SECTIONS/$sub"
		section="$SECTIONS/$sub/$(printf '%03d' "$n").md"
		echo "== $dir: $kind $file, subsystem $sub"
		case "$kind" in
		binary)
			cover="$(mktemp)"
			profile "$dir" >"$cover"
			flags=()
			[ ! -s "$cover" ] || flags=(-coverprofile "$cover")
			(cd "$dir" && "$bin" -root . -binary "$OUTPUTS/$file" -main "$main" ${flags[@]+"${flags[@]}"}) >"$section" || exit 2
			rm -f "$cover"
			;;
		bundle)
			[ -d "$dir/node_modules" ] || (cd "$dir" && npm ci --no-audit --no-fund) || exit 2
			flags=()
			for t in webpack vite rollup esbuild @babel/core terser; do
				[ ! -f "$dir/node_modules/$t/package.json" ] || flags+=(-tool "$t")
			done
			for c in $(find "$dir" -maxdepth 1 -type f \( -name '*.config.*' -o -name .babelrc \) | sort); do
				flags+=(-config "$c")
			done
			"$bin" -root . -bundle "$OUTPUTS/$file" -dir "$dir" -coverage "$COVERAGE/$(slug "$dir")/coverage-final.json" \
				${flags[@]+"${flags[@]}"} >"$section" || exit 2
			;;
		esac
	done 3<"$OUTPUTS/outputs.txt"
	coveragesections "$bin"
}

#	coveragesections <bin>: write with the objectcode at <bin> the sections of the coverage report of
#	each subsystem into $SECTIONS/<subsystem>/ - coverage-go.md from the coverage profile of the Go
#	module that holds it, coverage-js-<package>.md from the coverage of each JavaScript package in
#	it - each with the functions in its folder and in no subsystem inside it; none where it has none
#
#	@implements SR_137@1.1.1
coveragesections() {
	local bin="$1" sub m cover flags p section
	for sub in $(subsystems); do
		mkdir -p "$SECTIONS/$sub"
		m="$(module "$sub")"
		if [ -n "$m" ]; then
			cover="$(mktemp)"
			profile "$m" >"$cover"
			flags=()
			[ ! -s "$cover" ] || flags=(-coverprofile "$cover")
			section="$SECTIONS/$sub/coverage-go.md"
			"$bin" -root . -coverage-section go -dir "$sub" ${flags[@]+"${flags[@]}"} >"$section" || exit 2
			rm -f "$cover"
			[ -s "$section" ] || rm -f "$section"
		fi
		for p in $(packages); do
			[ "$(subsystem "$p")" = "$sub" ] || continue
			section="$SECTIONS/$sub/coverage-js-$(slug "$p").md"
			"$bin" -root . -coverage-section js -dir "$sub" -coverage "$COVERAGE/$(slug "$p")/coverage-final.json" >"$section" || exit 2
			[ -s "$section" ] || rm -f "$section"
		done
		echo "== $sub: coverage of $(find "$SECTIONS/$sub" -name 'coverage-*.md' | wc -l | tr -d ' ') languages and packages"
	done
}

#	module <path>: the Go module a path from the root lies in - the innermost folder of it or above it
#	that holds go.mod, . for the root - or nothing where none does
module() {
	local p="${1#./}"
	p="${p%/}"
	while [ -n "$p" ] && [ "$p" != . ]; do
		if [ -f "$p/go.mod" ]; then
			echo "./$p"
			return
		fi
		case "$p" in
		*/*) p="${p%/*}" ;;
		*) p="" ;;
		esac
	done
	[ ! -f go.mod ] || echo .
}

#	@implements SR_67@1.1.1
sbom() {
	local bin
	bin="$(tool sbom/cmd/sbom)"
	build_images "$@"
	run . "$bin" -check ${image_flags[@]+"${image_flags[@]}"}
}

case "${1:-}" in
build | lint | test)
	"$1"
	exit "$failed"
	;;
sbom)
	shift
	sbom "$@"
	exit "$failed"
	;;
cover | debt | objectcode)
	"$1"
	;;
*)
	echo "usage: steps.sh build|lint|test|cover|debt|objectcode|sbom" >&2
	exit 2
	;;
esac
