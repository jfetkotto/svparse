#!/usr/bin/env python3
"""Compare what svparse and slang report on real designs.

    scripts/cmp.py [--svparse PATH] [--slang PATH] [--samples N] [--json FILE]
                   [--design DIR:TOP ...]

Runs two matched pairs on each design of bench.py: svparse `check` against
slang's default warnings, and svparse `lint` against slang `-Weverything`.
slang reports once per instance and per macro expansion, so each tool's
findings are reduced to unique sites (file, line, rule) before they are
compared. Rules that check the same thing are paired through RULES; for each
pair it prints the sites both report, those only slang reports and those only
svparse reports. Rules with no partner are listed by size. --samples prints
example sites with their source line; --json writes everything for a later
run to be compared with. --design compares a directory holding a files.f
instead of bench.py's designs; scripts/testdata/cmp is a small one with a case
for each paired rule, which both tools should report at the same line.
"""
import argparse, collections, json, os, re, shutil, subprocess, sys, tempfile

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from bench import DESIGNS, slang_args, svparse_args  # noqa: E402

# svparse rule -> the slang warnings that check the same thing. Left out on
# purpose: slang's empty-output-connection (".q()"), which svparse treats as
# leaving an output open on purpose (lint/rule_unconnected.go).
RULES = {
    "width-truncation": ["width-trunc"],
    "width-extension": ["width-expand"],
    "unused-parameter": ["unused-parameter"],
    "unused-signal": ["unused-net", "unused-variable", "unused-but-set-variable", "unused-but-set-net"],
    "undriven-signal": ["unassigned-variable"],
    "unused-port": ["unused-port"],
    "undriven-port": ["undriven-port"],
    "sign-compare": ["sign-compare"],
    "latch-inferred": ["inferred-latch"],
    "case-no-default": ["case-default", "case-incomplete"],
    "unconnected-input-explicit": ["empty-input-connection"],
    "shadowed-declaration": ["shadow-value", "shadow-hierarchy"],
    "unsized-concat": ["unsized-concat"],
    "arith-op-mismatch": ["arith-op-mismatch"],
    "bitwise-op-mismatch": ["bitwise-op-mismatch"],
    "case-type": ["case-type"],
    "case-redundant-default": ["case-redundant-default"],
    "packed-array-conv": ["packed-array-conv"],
    "implicit-conv": ["implicit-conv"],
    "unused-def": ["unused-def"],
    "unused-typedef": ["unused-typedef"],
    "unused-package-parameter": ["unused-package-parameter"],
    "unused-wildcard-import": ["unused-wildcard-import"],
}
SLANG_TO_SV = {w: sv for sv, ws in RULES.items() for w in ws}

# svparse rules whose sites also count toward another's pair: slang's
# op-mismatch warnings cover a signed operand mixed with an unsigned one, which
# svparse reports as sign-mixing, a warning, where both vary.
# A sign-mixing message names its operator, which says which pair it is in.
SV_ALSO = {"arith-op-mismatch": [("sign-mixing", re.compile(r"^operator [-+*/%] "))],
           "bitwise-op-mismatch": [("sign-mixing", re.compile(r"^operator [&|^] "))]}

PAIRINGS = [("check", []), ("lint", ["-Weverything"])]

# The first quoted name in a message: slang quotes with '', svparse with "".
QUOTED = re.compile(r"""['"]([A-Za-z_$][\w$]*)['"]""")

# file:line:col: severity: message [-Wname]; a note continues the one before.
SLANG_LINE = re.compile(r"^(.+?):(\d+):\d+: (error|warning): (.*?)(?: \[-W([\w-]+)\])?$")


def norm(design, path):
    return os.path.normpath(os.path.relpath(os.path.join(design, path), design))


def run_slang(slang, design, flist, top, extra):
    p = subprocess.run([slang, "-f", flist, "--top", top, "--color-diagnostics=false"] + slang_args(design) + extra,
                       cwd=design, capture_output=True, text=True)
    out = []
    for line in (p.stdout + p.stderr).splitlines():
        m = SLANG_LINE.match(line)
        if m:
            f, ln, sev, msg, name = m.groups()
            out.append({"file": norm(design, f), "line": int(ln), "severity": sev,
                        "rule": name or ("error" if sev == "error" else "warning"), "message": msg})
    return out


def run_svparse(sv, cmd, design, flist, top):
    p = subprocess.run([sv, cmd, "-f", flist, "--top", top, "--format", "json"] + svparse_args(design),
                       cwd=design, capture_output=True, text=True)
    out = []
    for d in json.loads(p.stdout or "[]"):
        out.append({"file": norm(design, d["file"]), "line": d["line"], "severity": d["severity"],
                    "rule": d.get("code", ""), "message": d["message"]})
    return out


def sites(diags, key):
    """Unique (file, line) per rule key, with every message reported there,
    sorted: slang's output order changes from run to run, and one line (a
    macro use) can declare several things."""
    out = collections.defaultdict(lambda: collections.defaultdict(set))
    for d in diags:
        out[key(d)][(d["file"], d["line"])].add(d["message"])
    return {k: {site: sorted(msgs) for site, msgs in v.items()} for k, v in out.items()}


def names(messages):
    """The names a site's messages are about, in order."""
    return sorted({m.group(1) for msg in messages for m in [QUOTED.search(msg)] if m})


def source(design, f, line):
    try:
        with open(os.path.join(design, f), errors="replace") as fh:
            for i, text in enumerate(fh, 1):
                if i == line:
                    return text.strip()[:120]
    except OSError:
        pass
    return ""


def compare(design, mine, theirs):
    """The result for one design and pairing, as plain data."""
    errs = {"svparse": sorted({(d["file"], d["line"], d["message"]) for d in mine if d["severity"] == "error"}),
            "slang": sorted({(d["file"], d["line"], d["message"]) for d in theirs if d["severity"] == "error"})}
    sv_sites = sites([d for d in mine if d["severity"] != "error"], lambda d: d["rule"])
    sl_mapped = sites([d for d in theirs if d["rule"] in SLANG_TO_SV], lambda d: SLANG_TO_SV[d["rule"]])
    sl_other = sites([d for d in theirs if d["severity"] != "error" and d["rule"] not in SLANG_TO_SV], lambda d: d["rule"])
    pairs = {}
    for rule in RULES:
        a, b = dict(sv_sites.get(rule, {})), sl_mapped.get(rule, {})
        for also, op in SV_ALSO.get(rule, []):
            for site, msgs in sv_sites.get(also, {}).items():
                msgs = [m for m in msgs if op.search(m)]
                if msgs:
                    a[site] = sorted(set(a.get(site, [])) | set(msgs))
        exact = set(a) & set(b)
        only_a, only_b = sorted(set(a) - exact), sorted(set(b) - exact)
        # The tools place some findings differently: a declaration a macro
        # makes is reported by slang where the macro is used and by svparse
        # where it is defined, and a port connection by svparse at the
        # instance and by slang at the connection. What is left is paired one
        # to one by the name the message is about, in site order.
        by_name = collections.defaultdict(list)
        for site in only_b:
            for n in names(b[site]):
                by_name[n].append(site)
        named, still_a, matched_b = [], [], set()
        for site in only_a:
            partner = None
            for n in names(a[site]):
                while by_name.get(n) and by_name[n][0] in matched_b:
                    by_name[n].pop(0)
                if by_name.get(n):
                    partner = by_name[n].pop(0)
                    break
            if partner:
                named.append((site, partner))
                matched_b.add(partner)
            else:
                still_a.append(site)
        pairs[rule] = {"both": sorted(exact), "both_by_name": named,
                       "slang_only": [x for x in only_b if x not in matched_b], "svparse_only": still_a,
                       "messages": {**{f"{k[0]}:{k[1]}": v[0] for k, v in b.items()},
                                    **{f"{k[0]}:{k[1]}": v[0] for k, v in a.items()}}}
    unmapped_slang = {r: sorted(s) for r, s in sl_other.items()}
    unmapped_sv = {r: sorted(s) for r, s in sv_sites.items() if r not in RULES}
    raw = {"svparse": len(mine), "slang": len(theirs)}
    return {"raw": raw, "errors": errs, "pairs": pairs, "unmapped_slang": unmapped_slang, "unmapped_svparse": unmapped_sv}


def show(design, res, samples):
    def sample(site_list, messages=None):
        for f, ln in site_list[:samples]:
            msg = (messages or {}).get(f"{f}:{ln}", "")
            print(f"        {f}:{ln}: {msg[:90]}")
            src = source(design, f, ln)
            if src:
                print(f"          | {src}")

    print(f"  raw findings: svparse {res['raw']['svparse']}, slang {res['raw']['slang']}")
    print(f"  errors: svparse {len(res['errors']['svparse'])}, slang {len(res['errors']['slang'])}")
    for side in ("svparse", "slang"):
        for f, ln, msg in res["errors"][side][:samples]:
            print(f"      {side}: {f}:{ln}: {msg[:100]}")
    print(f"  {'paired rule (sites)':<28} {'same line':>9} {'by name':>8} {'slang only':>11} {'svparse only':>13}")
    for rule, p in res["pairs"].items():
        if not (p["both"] or p["both_by_name"] or p["slang_only"] or p["svparse_only"]):
            continue
        print(f"  {rule:<28} {len(p['both']):>9} {len(p['both_by_name']):>8} {len(p['slang_only']):>11} {len(p['svparse_only']):>13}")
        if samples:
            for (fa, la), (fb, lb) in p["both_by_name"][:samples]:
                print(f"      by name: svparse {fa}:{la}, slang {fb}:{lb}")
            for name in ("slang_only", "svparse_only"):
                if p[name]:
                    print(f"      {name}:")
                    sample(p[name], p["messages"])
    for title, table in (("slang rules with no svparse partner", res["unmapped_slang"]),
                         ("svparse rules with no slang partner", res["unmapped_svparse"])):
        if table:
            print(f"  {title} (sites):")
            for rule, s in sorted(table.items(), key=lambda kv: -len(kv[1])):
                print(f"    {rule:<32} {len(s):>6}")
                if samples:
                    sample(s)


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--svparse")
    ap.add_argument("--slang", default=shutil.which("slang"))
    ap.add_argument("--samples", type=int, default=0)
    ap.add_argument("--json")
    ap.add_argument("--design", action="append", default=[], metavar="DIR:TOP")
    a = ap.parse_args()
    designs = DESIGNS
    if a.design:
        designs = []
        for spec in a.design:
            d, _, top = spec.rpartition(":")
            designs.append((os.path.basename(os.path.normpath(d)), os.path.abspath(d), "files.f", top))
    if not a.slang:
        sys.exit("slang not found; pass --slang")
    sv = a.svparse
    if not sv:
        sv = os.path.join(tempfile.mkdtemp(), "svparse")
        root = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
        subprocess.run(["go", "build", "-o", sv, "./cmd/svparse"], cwd=root, check=True)
    everything = {}
    for name, d, flist, top in designs:
        if not os.path.exists(os.path.join(d, flist)):
            print(f"{name}: skipped (no {d})")
            continue
        for cmd, flags in PAIRINGS:
            label = f"svparse {cmd} vs slang {' '.join(flags) or 'defaults'}"
            print(f"== {name}: {label}")
            res = compare(d, run_svparse(sv, cmd, d, flist, top), run_slang(a.slang, d, flist, top, flags))
            show(d, res, a.samples)
            everything[f"{name}/{cmd}"] = res
    if a.json:
        with open(a.json, "w") as fh:
            json.dump(everything, fh, indent=1, sort_keys=True, default=list)


if __name__ == "__main__":
    main()
