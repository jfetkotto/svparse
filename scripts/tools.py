#!/usr/bin/env python3
"""Compare svparse with other SystemVerilog tools on the real designs.

    scripts/tools.py [--svparse PATH] [--runs N] [--tools NAME,...]
                     [--designs NAME,...] [--json FILE]

Runs each tool on each design of bench.py's DESIGNS (the designs in
~/proj/sigilsbench, with their per-tool options) and prints three tables:
median wall time, peak memory, and how many errors each tool reported. An
error count is what a tool rejected: for svparse and slang, code they think
is wrong; for svlint, files its parser could not read (it then lints nothing
in them); for Verilator, also what it does not support. So a time is only
comparable where both tools read the whole design.

The tools, each skipped if it is not installed:

    svparse      svparse check           elaborates and type-checks
    slang        slang                   the same, slang's default warnings
    svlint       svlint, no rules        parse only (svlint does not elaborate)
    verilator    verilator --lint-only   elaborates, Verilator's warnings
    svparse-lint svparse lint            check plus every lint rule
    slang-all    slang -Weverything      every slang warning
    svlint-all   svlint, every rule      all 170 rules, style ones included

svlint has no single-compilation-unit option, so on a design that needs one
(-mfcu in svparse.args) it reads each file alone and may report errors that
come only from that. Its configuration files are made from the rule list of
the installed svlint (--config-update), with every rule off or on.
"""
import argparse, json, os, re, shutil, subprocess, sys, tempfile

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from bench import DESIGNS, median, slang_args, svparse_args, timed  # noqa: E402

ANSI = re.compile(r"\x1b\[[0-9;]*m|\x1b\(B")


def svlint_configs(svlint):
    """Write svlint configurations with every rule off and every rule on."""
    d = tempfile.mkdtemp()
    none, every = os.path.join(d, "none.toml"), os.path.join(d, "all.toml")
    with open(none, "w") as f:
        f.write("[option]\n[textrules]\n[syntaxrules]\n")
    subprocess.run([svlint, "--config", none, "--config-update"], cwd=d, capture_output=True)
    text = open(none).read()
    with open(every, "w") as f:
        f.write(re.sub(r"= false$", "= true", text, flags=re.M))
    return none, every


def tools(sv, svlint_cfg):
    """Each tool: name, the program it needs, and how to run and count it."""
    def svparse(cmd):
        return lambda d, top: [sv, cmd, "-f", "files.f", "--top", top] + svparse_args(d)

    def slang(extra):
        # Given twice, --error-limit=0 makes slang 12.2 print no errors at all
        # (rsd's slang.args has it already).
        def argv(d, top):
            own = slang_args(d)
            limit = [] if any(a.startswith("--error-limit") for a in own) else ["--error-limit=0"]
            return ["slang", "-f", "files.f", "--top", top, "-q"] + limit + own + extra
        return argv

    def svlint(cfg):
        return lambda d, top: ["svlint", "-c", cfg, "-f", "files.f"]

    def verilator(d, top):
        return ["verilator", "--lint-only", "-Wno-fatal", "--timing", "-f", "files.f", "--top-module", top]

    sv_err = re.compile(r": error\[|^svparse: ", re.M)
    slang_err = re.compile(r": error:|^error:", re.M)
    svlint_err = re.compile(r"^Error:", re.M)
    vl_err = re.compile(r"^%Error", re.M)
    out = [
        ("svparse", sv, svparse("check"), sv_err),
        ("slang", "slang", slang([]), slang_err),
        ("svlint", "svlint", svlint(svlint_cfg[0]) if svlint_cfg else None, svlint_err),
        ("verilator", "verilator", verilator, vl_err),
        ("svparse-lint", sv, svparse("lint"), sv_err),
        ("slang-all", "slang", slang(["-Weverything"]), slang_err),
        ("svlint-all", "svlint", svlint(svlint_cfg[1]) if svlint_cfg else None, svlint_err),
    ]
    return [t for t in out if t[2] and shutil.which(t[1])]


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--svparse")
    ap.add_argument("--runs", type=int, default=3)
    ap.add_argument("--tools", help="comma-separated tool names (default: all installed)")
    ap.add_argument("--designs", help="comma-separated design names (default: all present)")
    ap.add_argument("--json", help="also write every measurement to this file")
    a = ap.parse_args()
    sv = a.svparse
    if not sv:
        sv = os.path.join(tempfile.mkdtemp(), "svparse")
        root = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
        subprocess.run(["go", "build", "-o", sv, "./cmd/svparse"], cwd=root, check=True)
    cfg = svlint_configs("svlint") if shutil.which("svlint") else None
    ts = tools(sv, cfg)
    if a.tools:
        want = a.tools.split(",")
        ts = [t for t in ts if t[0] in want]
    designs = [x for x in DESIGNS if os.path.exists(os.path.join(x[1], x[2]))]
    if a.designs:
        designs = [x for x in designs if x[0] in a.designs.split(",")]
    results = {}
    for name, d, _, top in designs:
        for tname, _, argv, err in ts:
            runs = [timed(argv(d, top), d) for _ in range(a.runs)]
            # timed returns stderr; the tools print findings on either stream.
            p = subprocess.run(argv(d, top), cwd=d, capture_output=True, text=True)
            text = ANSI.sub("", p.stdout + p.stderr)
            results[(name, tname)] = {
                "seconds": median([r[0] for r in runs]),
                "mb": median([r[1] for r in runs]),
                "errors": len(err.findall(text)),
            }
        print(f"  {name} done", file=sys.stderr)
    names = [t[0] for t in ts]
    width = max(len(n) for n in names) + 1

    def table(title, key, fmt):
        print(f"\n{title}")
        print(f"{'design':<12}" + "".join(f"{n:>{width}}" for n in names))
        for name, *_ in designs:
            print(f"{name:<12}" + "".join(f"{fmt(results[(name, n)][key]):>{width}}" for n in names))

    table("wall time, median (s)", "seconds", lambda v: f"{v:.2f}")
    table("peak memory, median (MB)", "mb", lambda v: f"{v:.0f}")
    table("errors reported", "errors", str)
    if a.json:
        with open(a.json, "w") as f:
            json.dump([{"design": k[0], "tool": k[1], **v} for k, v in results.items()], f, indent=1)


if __name__ == "__main__":
    main()
