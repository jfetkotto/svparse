#!/usr/bin/env python3
"""Vendor the SystemVerilog inside slang's unit tests into testdata/slang-tests.

    python3 -I scripts/slangtests.py SLANG_CHECKOUT [--slang PATH]

Every raw string a slang test hands to the compiler becomes a file named for
the test; strings one compilation takes together become a directory. Beside
them expected.txt records, for each, the lines slang reports an error on, so
that TestSlangCorpus needs no slang. It writes the corpus and expected.txt and
never the baseline, which changes only on purpose.
"""
import argparse, concurrent.futures, pathlib, re, shutil, subprocess, tempfile

ROOT = pathlib.Path(__file__).resolve().parent.parent
OUT = ROOT / "testdata/slang-tests"

RAW = re.compile(r'R"([A-Za-z_]*)\((.*?)\)\1"', re.S)
# What comes just before a raw string that is source text, not expected output.
TAKES = re.compile(r'(fromText\(|parseCompilationUnit\(|SensitivityHarness \w+\(|'
                   r'\b(?:text|code|src|source|testSource)\d?\s*=)\s*$')
OPTIONS = re.compile(r"CompilationFlags::(?!None)\w+|AnalysisFlags::\w+|LanguageVersion::v1800_2017|"
                     r"LexerOptions|PreprocessorOptions|ParserOptions|AnalysisOptions|"
                     r"\b(?:options|coptions)\.\w+\s*=")
# Tests that hand a piece of a file to the parser, which no tool can compile.
FRAGMENT = re.compile(r"\b(?:parseStatement|parseExpression|parseMember|parseName|parseGuess|"
                      r"lexToken|lexRawToken)\s*\(")
ERROR = re.compile(r"^(.+?)\.sv:(\d+):\d+: (?:fatal )?error: ")


def slug(name):
    return re.sub(r"[^a-z0-9]+", "-", name.lower()).strip("-")[:60].rstrip("-") or "case"


def units(src):
    """Yield (name, sources, why it is not compared or None, expects clean)."""
    seen = {}
    for cpp in sorted(src.rglob("*.cpp")):
        text = cpp.read_text()
        group_of = re.sub(r"Tests$", "", cpp.stem).lower()
        starts = [m.start() for m in re.finditer(r"^TEST_CASE\(", text, re.M)]
        for i, at in enumerate(starts):
            body = text[at: starts[i + 1] if i + 1 < len(starts) else len(text)]
            m = re.match(r'TEST_CASE\(\s*"((?:[^"\\]|\\.)*)"', body)
            test = m.group(1) if m else f"case {i}"
            sources = [r.group(2) for r in RAW.finditer(body)
                       if TAKES.search(body[max(0, r.start() - 80): r.start()])]
            if not sources:
                continue
            bare = RAW.sub('""', body)
            why = "fragment" if FRAGMENT.search(bare) else "options" if OPTIONS.search(bare) else None
            clean = "NO_COMPILATION_ERRORS" in bare and "diag::" not in bare
            # Several trees added to one compilation are one program.
            together = bare.count("addSyntaxTree") >= 2 and len(re.findall(r"\bCompilation \w+[;(]", bare)) == 1
            for group in ([sources] if together else [[s] for s in sources]):
                name = f"{group_of}/{slug(test)}"
                seen[name] = seen.get(name, 0) + 1
                if seen[name] > 1:
                    name += f"-{seen[name]}"
                yield name, group, why, clean


def verdict(slang, unit):
    name, sources, why, clean = unit
    path = OUT / name if len(sources) > 1 else OUT / f"{name}.sv"
    if len(sources) > 1:
        path.mkdir(parents=True)
        files = [path / f"t{i}.sv" for i in range(len(sources))]
    else:
        path.parent.mkdir(parents=True, exist_ok=True)
        files = [path]
    for f, s in zip(files, sources):
        f.write_text(s)
    rel = name
    if why:
        return f"{rel}\tskip:{why}"
    with tempfile.TemporaryDirectory() as cwd:
        try:
            out = subprocess.run([slang, "--std", "1800-2023", "--error-limit=0"] + [str(f) for f in files],
                                 cwd=cwd, capture_output=True, text=True, errors="replace", timeout=20)
        except subprocess.TimeoutExpired:
            return f"{rel}\tskip:slang-timeout"
    lines = set()
    for line in (out.stdout + out.stderr).splitlines():
        if m := ERROR.match(line):
            stem = pathlib.Path(m.group(1)).name
            lines.add((stem if len(sources) > 1 else "", int(m.group(2))))
    if out.returncode < 0:
        return f"{rel}\tskip:slang-crash"
    # A test that expects no errors, where slang's command line reports some,
    # needs something the command line was not given.
    if clean and lines:
        return f"{rel}\tskip:slang-cli-differs"
    said = ",".join(f"{f}:{n}" if f else str(n) for f, n in sorted(lines))
    return f"{rel}\t{said or 'clean'}"


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("checkout", type=pathlib.Path)
    ap.add_argument("--slang", default="slang")
    a = ap.parse_args()
    for d in OUT.iterdir() if OUT.exists() else []:
        if d.is_dir():
            shutil.rmtree(d)
    OUT.mkdir(parents=True, exist_ok=True)
    shutil.copy(a.checkout / "LICENSE", OUT / "LICENSE")
    commit = subprocess.run(["git", "-C", str(a.checkout), "rev-parse", "--short", "HEAD"],
                            capture_output=True, text=True, check=True).stdout.strip()
    version = subprocess.run([a.slang, "--version"], capture_output=True, text=True).stdout.strip()
    with concurrent.futures.ThreadPoolExecutor(8) as ex:
        rows = list(ex.map(lambda u: verdict(a.slang, u), units(a.checkout / "tests/unittests")))
    head = f"# slang's unit test sources at {commit}, judged by {version}.\n# path<TAB>lines slang reports an error on, or clean, or skip:why.\n"
    (OUT / "expected.txt").write_text(head + "\n".join(sorted(rows)) + "\n")
    print(len(rows), "units,", sum("\tskip:" in r for r in rows), "not compared")


main()
