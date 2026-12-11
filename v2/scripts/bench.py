#!/usr/bin/env python3
"""Compare svparse with slang on real designs.

    scripts/bench.py [--svparse PATH] [--slang PATH] [--runs N] [--cmd check|lint]
                     [--profile DIR]

Builds svparse if no binary is given. Each design is a directory holding a
files.f and the name of its top module; designs that are not on this machine are
skipped. Prints the median wall time and peak memory of each tool over N runs,
and svparse's own stage times, so a change can be judged against the gap that
matters. `check` is timed against slang's default warnings and `lint` against
slang -Weverything, so each pair does about the same work (scripts/cmp.py
compares what they report). --profile writes svparse's CPU and memory
profiles for each design to DIR, for `go tool pprof`. The designs are the
real designs in ~/proj/sigilsbench (see its README); a design that needs
extra options for one tool lists them in slang.args or svparse.args beside
its files.f. Edit DESIGNS to add more.
"""
import argparse, os, re, shutil, statistics, subprocess, sys, tempfile, time

HOME = os.path.expanduser("~/proj")
DESIGNS = [
    ("blackparrot", f"{HOME}/sigilsbench/blackparrot", "files.f", "wrapper"),
    ("cva6", f"{HOME}/sigilsbench/cva6", "files.f", "cva6"),
    ("cv32e40p", f"{HOME}/sigilsbench/cv32e40p", "files.f", "cv32e40p_top"),
    ("ibex", f"{HOME}/sigilsbench/ibex", "files.f", "ibex_top_tracing"),
    ("scr1", f"{HOME}/sigilsbench/scr1", "files.f", "scr1_top_tb_axi"),
    ("cvw", f"{HOME}/sigilsbench/cvw", "files.f", "wallywrapper"),
    ("soomrv", f"{HOME}/sigilsbench/soomrv", "files.f", "Top"),
    ("rsd", f"{HOME}/sigilsbench/rsd", "files.f", "TestMain"),
    ("axi", f"{HOME}/sigilsbench/axi", "files.f", "tb_axi_xbar"),
    ("taxi", f"{HOME}/sigilsbench/taxi", "files.f", "bench_top"),
    ("projf", f"{HOME}/sigilsbench/projf", "files.f", "bench_top"),
    ("uvm", f"{HOME}/sigilsbench/uvm", "files.f", "top"),
    ("cvfpu", f"{HOME}/sigilsbench/cvfpu", "files.f", "fpnew_top"),
    ("cv32e40s", f"{HOME}/sigilsbench/cv32e40s", "files.f", "cv32e40s_core"),
    ("zipcpu", f"{HOME}/sigilsbench/zipcpu", "files.f", "zipsystem"),
    ("cva5", f"{HOME}/sigilsbench/cva5", "files.f", "cva5"),
    ("riscv-dv", f"{HOME}/sigilsbench/riscv-dv", "files.f", "riscv_instr_gen_tb_top"),
    ("tnoc", f"{HOME}/sigilsbench/tnoc", "files.f", "top"),
]


def tool_args(design, tool):
    """Extra options a design needs for one tool, from its TOOL.args file,
    such as the --timescale its simulator is given (slang.args) or -mfcu for
    a design compiled as one unit (svparse.args)."""
    try:
        return open(os.path.join(design, tool + ".args")).read().split()
    except OSError:
        return []


def slang_args(design):
    return tool_args(design, "slang")


def svparse_args(design):
    return tool_args(design, "svparse")


def timed(cmd, cwd):
    """Run cmd, returning (seconds, peak resident MB, stderr)."""
    start = time.time()
    p = subprocess.run(["/usr/bin/time", "-l" if sys.platform == "darwin" else "-v"] + cmd,
                       cwd=cwd, capture_output=True, text=True)
    took = time.time() - start
    m = re.search(r"(\d+)\s+maximum resident set size", p.stderr)
    if m:
        mb = int(m.group(1)) / 1e6  # bytes on macOS
    else:
        m = re.search(r"Maximum resident set size \(kbytes\): (\d+)", p.stderr)
        mb = int(m.group(1)) / 1e3 if m else float("nan")
    return took, mb, p.stderr


def median(xs):
    return statistics.median(xs) if xs else float("nan")


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--svparse")
    ap.add_argument("--slang", default=shutil.which("slang"))
    ap.add_argument("--runs", type=int, default=3)
    ap.add_argument("--cmd", default="check", choices=["check", "lint"])
    ap.add_argument("--profile")
    a = ap.parse_args()
    slang_flags = ["-Weverything"] if a.cmd == "lint" else []
    sv = a.svparse
    if not sv:
        sv = os.path.join(tempfile.mkdtemp(), "svparse")
        root = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
        subprocess.run(["go", "build", "-o", sv, "./cmd/svparse"], cwd=root, check=True)
    print(f"{'design':<12} {'svparse s':>10} {'slang s':>9} {'ratio':>7} {'svparse MB':>11} {'slang MB':>9}   stages (ms)")
    for name, d, flist, top in DESIGNS:
        if not os.path.exists(os.path.join(d, flist)):
            print(f"{name:<12} skipped (no {d})")
            continue
        mine = [timed([sv, a.cmd, "-f", flist, "--top", top] + svparse_args(d), d) for _ in range(a.runs)]
        theirs = [timed([a.slang, "-f", flist, "--top", top, "-q"] + slang_args(d) + slang_flags, d) for _ in range(a.runs)] if a.slang else []
        if a.profile:
            os.makedirs(a.profile, exist_ok=True)
            base = os.path.join(os.path.abspath(a.profile), f"{name}-{a.cmd}")
            # Separate runs: the memory profiler unwinds the stack at each
            # sample, which would show in the CPU profile as runtime time.
            for flag, ext in (("--cpuprofile", ".cpu"), ("--memprofile", ".mem")):
                subprocess.run([sv, a.cmd, "-f", flist, "--top", top, flag, base + ext], cwd=d, capture_output=True)
        stages = subprocess.run([sv, a.cmd, "-f", flist, "--top", top, "--timings"], cwd=d, capture_output=True, text=True).stderr
        stages = " ".join(f"{l.split()[0]}={float(l.split()[1]):.0f}" for l in stages.splitlines() if l.endswith(" ms") and l.split()[0] in
                          ("parse", "compile", "statements", "names", "elaborate", "lint"))
        ms, ss = median([r[0] for r in mine]), median([r[0] for r in theirs])
        print(f"{name:<12} {ms:>10.2f} {ss:>9.2f} {ms / ss if ss == ss and ss else float('nan'):>6.1f}x "
              f"{median([r[1] for r in mine]):>11.0f} {median([r[1] for r in theirs]):>9.0f}   {stages}")


if __name__ == "__main__":
    main()
