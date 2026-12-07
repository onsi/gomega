#!/usr/bin/env bash
# deps.sh: the weekly dependency refresh.  Usually run through the Makefile (make deps-check,
# make deps-update, make deps); see "Maintaining dependencies" in CONTRIBUTING.md.
#
#   deps.sh check    read-only report; exits non-zero if anything needs attention
#   deps.sh update   set the go directive, update every dependency and every GitHub Action
#   deps.sh gates    gofmt, go mod tidy, then the GATES below
#
# Nothing here commits, pushes or writes to GitHub.  The project supports whichever Go releases Go
# itself supports (the stable releases at https://go.dev/dl/?mode=json - today the newest two),
# and the go directive is the oldest of them: go 1.N.0.
set -euo pipefail

cd "$(dirname "${BASH_SOURCE[0]}")/.."

# ---- CONFIG: everything repo-specific lives here ----

# Nested modules that update must leave alone, as find prints them (e.g. "./extensions/foo"; "."
# is the root module), each with the reason.  Gomega has no nested modules, so this is empty.
EXCLUDED_MODULES=()

# Extra checks for deps-check: shell commands that must exit zero.  None for Gomega.
EXTRA_CHECKS=()

# Gate commands, run in order after gofmt and the go mod tidy check.
GATES=(
	"go vet ./..."
	"go run github.com/onsi/ginkgo/v2/ginkgo -r -p --race"
	"go test ./..."
)

# ---- shared core: keep identical across ginkgo, gomega, biloba ----

say() { echo; echo "== $*"; }

# The directories of the modules to work on: every go.mod in the repo ("." is the root module).
modules() {
	local gomod dir excluded skip
	while IFS= read -r gomod; do
		dir=$(dirname "$gomod")
		skip=0
		for excluded in ${EXCLUDED_MODULES[@]+"${EXCLUDED_MODULES[@]}"}; do
			[[ "$dir" == "$excluded" ]] && skip=1
		done
		[[ $skip -eq 0 ]] && echo "$dir"
	done < <(find . -name go.mod -not -path './.git/*' | sort)
}

oldest_supported_go() {
	go run scripts/supported-go.go | tail -n 1
}

# "owner/repo@vN" for every remote action used in the workflows, deduplicated.
actions_in_use() {
	grep -hoE 'uses: *[A-Za-z0-9_.-]+/[A-Za-z0-9_./-]+@v[0-9]+' .github/workflows/*.yml 2>/dev/null |
		sed -E 's/uses: *//' | sort -u
}

latest_major() { # owner/repo[/path] -> vN, from the latest release of owner/repo
	gh api "repos/$(cut -d/ -f1-2 <<<"$1")/releases/latest" --jq .tag_name | sed -nE 's/^(v[0-9]+)(\..*)?$/\1/p'
}

check() {
	local problems=0 dir oldest want have cmd

	say "(a) direct dependencies with newer versions"
	for dir in $(modules); do
		out=$(cd "$dir" && go list -m -u -f '{{if and (not .Main) (not .Indirect) .Update}}  {{.Path}} {{.Version}} -> {{.Update.Version}}{{end}}' all | sed '/^$/d')
		if [[ -n "$out" ]]; then echo "$dir:"; echo "$out"; problems=1; else echo "$dir: up to date"; fi
	done

	say "(b) go directive vs the oldest supported Go"
	oldest=$(oldest_supported_go)
	want="$oldest.0"
	for dir in $(modules); do
		have=$(cd "$dir" && go mod edit -json | sed -n 's/.*"Go": *"\([^"]*\)".*/\1/p')
		if [[ "$have" == "$want" ]]; then echo "$dir: go $have (ok)"; else echo "$dir: go $have, want $want"; problems=1; fi
	done

	say "(c) govulncheck"
	go run golang.org/x/vuln/cmd/govulncheck@latest ./... || problems=1

	say "(d) GitHub Actions behind their latest major"
	if ! command -v gh >/dev/null || ! gh auth status >/dev/null 2>&1; then
		echo "skipped: gh is unavailable or not authenticated"
	else
		local action latest
		for action in $(actions_in_use); do
			latest=$(latest_major "${action%@*}")
			if [[ -z "$latest" ]]; then echo "${action%@*}: latest release tag is not vN, skipped"
			elif [[ "${action#*@}" == "$latest" ]]; then echo "${action%@*}: ${action#*@} (ok)"; else echo "${action%@*}: ${action#*@}, latest $latest"; problems=1; fi
		done
	fi

	for cmd in ${EXTRA_CHECKS[@]+"${EXTRA_CHECKS[@]}"}; do
		say "$cmd"
		bash -c "$cmd" || problems=1
	done

	echo
	if [[ $problems -ne 0 ]]; then echo "deps-check: something needs attention"; return 1; fi
	echo "deps-check: all clear"
}

update() {
	local dir oldest action latest
	oldest=$(oldest_supported_go)
	for dir in $(modules); do
		say "updating module $dir (go $oldest.0)"
		(
			cd "$dir"
			go mod edit -go="$oldest.0"
			go get -u ./...
			go get -u -t ./...
			go mod tidy
		)
	done

	say "updating GitHub Actions"
	if ! command -v gh >/dev/null || ! gh auth status >/dev/null 2>&1; then
		echo "skipped: gh is unavailable or not authenticated"
		return 0
	fi
	for action in $(actions_in_use); do
		latest=$(latest_major "${action%@*}")
		if [[ -z "$latest" ]]; then
			echo "${action%@*}: latest release tag is not vN, left alone"
		elif [[ "${action#*@}" != "$latest" ]]; then
			echo "${action%@*}: ${action#*@} -> $latest"
			# Write through a temp file: BSD and GNU sed -i disagree.
			for f in .github/workflows/*.yml; do
				sed "s#${action%@*}@${action#*@}\([^0-9]\|\$\)#${action%@*}@$latest\1#" "$f" >"$f.tmp" && mv "$f.tmp" "$f"
			done
		fi
	done
}

gates() {
	local dir tmp cmd changed f
	say "gofmt"
	# Only the Go files this run changed: files that were already unformatted are not its business.
	changed=$(git diff --name-only HEAD -- '*.go' | while IFS= read -r f; do [[ -f "$f" ]] && echo "$f"; done)
	[[ -z "$changed" ]] || [[ -z "$(echo "$changed" | xargs gofmt -l)" ]] || { echo "$changed" | xargs gofmt -l; echo >&2 "gofmt: the files above need formatting"; return 1; }
	say "go mod tidy"
	for dir in $(modules); do
		tmp=$(mktemp -d)
		cp "$dir/go.mod" "$dir/go.sum" "$tmp/"
		(cd "$dir" && go mod tidy)
		cmp "$tmp/go.mod" "$dir/go.mod" && cmp "$tmp/go.sum" "$dir/go.sum" || { echo >&2 "$dir: go mod tidy changed go.mod or go.sum"; return 1; }
		rm -rf "$tmp"
	done
	for cmd in ${GATES[@]+"${GATES[@]}"}; do
		say "$cmd"
		bash -c "$cmd"
	done
}

case "${1:-}" in
check) check ;;
update) update ;;
gates) gates ;;
*) echo >&2 "usage: $0 check|update|gates"; exit 2 ;;
esac
