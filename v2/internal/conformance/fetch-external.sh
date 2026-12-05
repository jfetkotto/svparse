#!/bin/sh
# Fetches sv-tests with its real cores and the UVM library, and generates the
# core tests, for the opt-in external conformance run:
#
#   internal/conformance/fetch-external.sh ~/.cache/svparse/sv-tests
#   SVPARSE_SVTESTS_EXTERNAL=~/.cache/svparse/sv-tests go test ./internal/conformance -run External
#
# Nothing here is vendored: the cores and UVM keep their own licences. The
# generators run under $PYTHON (default python3); ariane needs the make_var
# module, so point PYTHON at a virtualenv with make-var installed. A generator
# that fails is skipped with a note.
set -eu

dir=${1:?usage: fetch-external.sh <cache-dir>}
commit=d8906a62b81b514f6c005242fe7d889e4d5ed9bc # keep in step with testdata/sv-tests/NOTICE.md

if [ ! -d "$dir/.git" ]; then
	git clone --quiet --filter=blob:none --no-checkout https://github.com/chipsalliance/sv-tests.git "$dir"
fi
cd "$dir"
git fetch --quiet origin "$commit"
git checkout --quiet "$commit"

cores="ariane basejump_stl black-parrot fx68k rggen-sample rggen-sv-rtl rsd scr1 tnoc veer-eh1 veer-el2"
subs="third_party/tests/uvm"
for c in $cores; do
	subs="$subs third_party/cores/$c"
done
# shellcheck disable=SC2086 # word splitting is intended
git submodule --quiet update --init --recursive --depth 1 $subs

THIRD_PARTY_DIR=$PWD/third_party
TESTS_DIR=$PWD/tests
CONF_DIR=$PWD/conf
export THIRD_PARTY_DIR TESTS_DIR CONF_DIR

rm -rf tests/generated
for g in ariane black-parrot fx68k path_generator rggen rsd scr1 template_generator tnoc veer-config; do
	if ! "${PYTHON:-python3}" "generators/$g" "$g" >"/tmp/svparse-gen-$$.log" 2>&1; then
		echo "skipped generator $g: $(tail -n 1 "/tmp/svparse-gen-$$.log")"
	fi
done
rm -f "/tmp/svparse-gen-$$.log"
echo "generated $(find tests/generated -name '*.sv' | wc -l | tr -d ' ') tests in $dir/tests/generated"
