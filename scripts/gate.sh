#!/usr/bin/env bash
# The whole pre-merge gate for the tree in the current directory.
#
#   scripts/gate.sh [--base REF] [--fuzz TIME]
#
# Runs, and keeps going after a failure so that one run shows everything:
#   root        the root module's CI commands (AGENTS.md, "Before merging")
#   compliance  the compliance module's CI commands, including "verify"
#   sigils      the tests of the sigils checkout built against this tree
#   fuzz        parser.FuzzParseNeverPanics
#   designs     check and lint output on the designs of scripts/bench.py,
#               compared with that of REF (default: merge base with devel)
#
# Exits 0 only if every step passes and the design output is unchanged.
# Environment:
#   SIGILS       the sigils checkout (required)
#   SIGILSBENCH  the directory holding the designs (required)
#   GATE_LOGS    where to write logs (default: a new temporary directory)
set -u
base="" fuzz=15s
while [ $# -gt 0 ]; do
	case $1 in
	--base) base=$2; shift 2 ;;
	--fuzz) fuzz=$2; shift 2 ;;
	*) echo "usage: $0 [--base REF] [--fuzz TIME]" >&2; exit 2 ;;
	esac
done
# The designs come from the bench.py beside this script, not the tree under test.
here=$(cd "$(dirname "$0")" && pwd) || exit 2
root=$(git rev-parse --show-toplevel) || exit 2
cd "$root" || exit 2
[ -n "$base" ] || base=$(git merge-base HEAD devel) || exit 2
# Checked here, so that a run does not fail minutes later.
for name in SIGILS SIGILSBENCH; do
	[ -d "${!name:-}" ] || { echo "$0: set $name to a directory (see the top of this script)" >&2; exit 2; }
done
sigils=$SIGILS
logs=${GATE_LOGS:-$(mktemp -d)}
mkdir -p "$logs"
tmp=$(mktemp -d)
trap 'git -C "$root" worktree remove --force "$tmp/base" >/dev/null 2>&1; rm -rf "$tmp"' EXIT
failed=0

step() { # step NAME COMMAND...
	local name=$1
	shift
	if "$@" >"$logs/$name.log" 2>&1; then
		echo "PASS  $name"
	else
		echo "FAIL  $name  ($logs/$name.log)"
		failed=1
	fi
}

root_ci() {
	go build ./... && go vet ./... && go mod tidy -diff && go test ./... -race &&
		test -z "$(gofmt -l .)"
}

compliance_ci() (
	cd compliance && go vet ./... && go mod tidy -diff && go test ./... -race &&
		go run -race . verify
)

sigils_tests() (
	(cd "$tmp" && go work init "$sigils" "$root") &&
		cd "$sigils" && GOWORK="$tmp/go.work" go test ./...
)

fuzz_parser() {
	go test ./parser -run xxx -fuzz FuzzParseNeverPanics -fuzztime "$fuzz"
}

run_designs() { # run_designs BINARY OUTDIR
	python3 -I - "$here" "$1" "$2" <<'PY'
import os, subprocess, sys
sys.dont_write_bytecode = True
scripts, binary, out = sys.argv[1:]
sys.path.insert(0, scripts)
from bench import DESIGNS, svparse_args
os.makedirs(out, exist_ok=True)
ran = 0
for name, d, flist, top in DESIGNS:
    if not os.path.exists(os.path.join(d, flist)):
        print("skipped", name)
        continue
    for cmd in ("check", "lint"):
        p = subprocess.run([binary, cmd, "-f", flist, "--top", top] + svparse_args(d),
                           cwd=d, capture_output=True, text=True, timeout=600)
        lines = sorted((p.stdout + p.stderr).splitlines())
        with open(f"{out}/{name}.{cmd}", "w") as f:
            f.write("\n".join(lines + [f"exit {p.returncode}"]) + "\n")
    ran += 1
print(ran, "designs run")
sys.exit(0 if ran else "no design found on this machine")
PY
}

designs() {
	git worktree add --detach "$tmp/base" "$base" &&
		(cd "$tmp/base" && GOWORK=off go build -o "$tmp/svparse-base" ./cmd/svparse) &&
		go build -o "$tmp/svparse-new" ./cmd/svparse &&
		run_designs "$tmp/svparse-base" "$logs/designs-base" &&
		run_designs "$tmp/svparse-new" "$logs/designs-new" &&
		diff -r "$logs/designs-base" "$logs/designs-new"
}

step root root_ci
step compliance compliance_ci
step sigils sigils_tests
step fuzz fuzz_parser
step designs designs

echo "--- compliance summary"
tail -8 "$logs/compliance.log"
# verify indents each case that differs from its baseline.
grep -E '^  [^ ]' "$logs/compliance.log" | head -20 | cut -c1-200
grep -E "designs run|^skipped" "$logs/designs.log" | sort -u
echo "--- base $(git rev-parse --short "$base"), logs in $logs"
exit $failed
