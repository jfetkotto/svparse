# Speed and memory: svparse against the other tools

Measured on 2026-12-12 with `v2/scripts/tools.py --runs 3` (median of 3), svparse
`devel` at 7123d39, slang 12.2.0, Verilator 5.052, svlint 0.9.5, on an Apple
Silicon Mac. The 18 designs are the real projects in `~/proj/sigilsbench` (7k to
96k lines; blackparrot, cva6, uvm, taxi and riscv-dv are the largest). Time is
wall clock, memory is peak resident set size from `/usr/bin/time -l`.

What each column runs:

| Column | Command | Work |
|---|---|---|
| svparse | `svparse check` | parse, elaborate, type-check |
| slang | `slang -q` | the same, default warnings |
| svlint | `svlint`, every rule off | parse only |
| verilator | `verilator --lint-only -Wno-fatal` | elaborate, its warnings |
| svparse-lint | `svparse lint` | check plus every lint rule |
| slang-all | `slang -Weverything` | every slang warning |
| svlint-all | `svlint`, every rule on | parse plus 170 style rules |

svparse0 (the v0/v1 parser) has no command-line tool, so it is not measured.

## Summary

| Tool | Total time, 18 designs | Geometric mean | Total of peak memory | Geometric mean |
|---|---:|---:|---:|---:|
| svparse (check) | 2.04 s | 65 ms | 3,110 MB | 122 MB |
| slang | 1.57 s | 56 ms | 2,400 MB | 85 MB |
| svparse-lint | 2.83 s | 97 ms | 3,723 MB | 142 MB |
| slang -Weverything | 1.96 s | 61 ms | 2,398 MB | 86 MB |
| verilator | 28.5 s | 519 ms | 7,264 MB | 173 MB |
| svlint (parse only) | 42.2 s | 1,306 ms | 1,314 MB | 62 MB |
| svlint (all rules) | 149.4 s | 4,795 ms | 1,375 MB | 66 MB |

- **svparse against slang:** `check` is about 1.16 times slower (geometric
  mean of per-design ratios) and uses about 1.43 times the memory. It is as
  fast or faster on 9 of 18 designs. The gap is largest on the big ones:
  cva6 0.12 s against 0.07 s, uvm 0.22 against 0.12, riscv-dv 0.34 against 0.18.
- **With every lint rule on,** svparse takes 1.58 times as long as slang
  `-Weverything` and 1.66 times the memory. It wins 3 designs of 18.
- **Verilator** is 10 to 14 times slower than svparse in total and the
  heaviest on memory: 2.5 GB on blackparrot and 1.5 GB on taxi.
- **svlint** has the lowest memory because it does not elaborate, but it is
  20 to 70 times slower in total than svparse, and 4.8 s typical with all
  rules on.

## Wall time, median (s)

| design | svparse | slang | svlint | verilator | svparse-lint | slang-all | svlint-all |
|---|---:|---:|---:|---:|---:|---:|---:|
| blackparrot | 0.37 | 0.31 | 11.02 | 11.05 | 0.55 | 0.56 | 43.38 |
| cva6 | 0.12 | 0.07 | 5.11 | 2.05 | 0.20 | 0.07 | 22.76 |
| cv32e40p | 0.02 | 0.02 | 0.89 | 0.19 | 0.04 | 0.02 | 4.19 |
| ibex | 0.04 | 0.03 | 1.82 | 0.12 | 0.05 | 0.03 | 5.41 |
| scr1 | 0.03 | 0.03 | 0.11 | 0.07 | 0.04 | 0.03 | 0.25 |
| cvw | 0.05 | 0.04 | 1.86 | 0.57 | 0.08 | 0.04 | 8.60 |
| soomrv | 0.05 | 0.05 | 1.26 | 0.07 | 0.10 | 0.05 | 4.56 |
| rsd | 0.06 | 0.10 | 1.71 | 3.35 | 0.09 | 0.10 | 8.21 |
| axi | 0.03 | 0.03 | 0.68 | 0.87 | 0.05 | 0.03 | 3.27 |
| taxi | 0.13 | 0.15 | 0.16 | 6.18 | 0.25 | 0.16 | 0.63 |
| projf | 0.02 | 0.02 | 0.34 | 0.09 | 0.02 | 0.02 | 1.73 |
| uvm | 0.22 | 0.12 | 5.39 | 0.78 | 0.26 | 0.15 | 14.21 |
| cvfpu | 0.06 | 0.04 | 1.33 | 0.89 | 0.10 | 0.04 | 6.03 |
| cv32e40s | 0.03 | 0.04 | 1.01 | 0.36 | 0.05 | 0.04 | 5.12 |
| zipcpu | 0.02 | 0.02 | 0.80 | 0.13 | 0.03 | 0.02 | 4.35 |
| cva5 | 0.03 | 0.02 | 0.95 | 0.39 | 0.05 | 0.03 | 4.47 |
| riscv-dv | 0.34 | 0.18 | 4.01 | 1.08 | 0.38 | 0.24 | 3.96 |
| tnoc | 0.42 | 0.30 | 3.73 | 0.23 | 0.49 | 0.33 | 8.29 |

## Peak memory, median (MB)

| design | svparse | slang | svlint | verilator | svparse-lint | slang-all | svlint-all |
|---|---:|---:|---:|---:|---:|---:|---:|
| blackparrot | 628 | 425 | 118 | 2,558 | 956 | 424 | 121 |
| cva6 | 212 | 127 | 84 | 373 | 230 | 128 | 89 |
| cv32e40p | 52 | 33 | 73 | 65 | 70 | 33 | 76 |
| ibex | 94 | 45 | 62 | 68 | 134 | 45 | 63 |
| scr1 | 78 | 35 | 27 | 25 | 74 | 35 | 30 |
| cvw | 92 | 62 | 57 | 175 | 111 | 62 | 61 |
| soomrv | 87 | 72 | 57 | 35 | 109 | 73 | 61 |
| rsd | 102 | 138 | 45 | 644 | 122 | 137 | 53 |
| axi | 110 | 65 | 44 | 241 | 114 | 65 | 48 |
| taxi | 258 | 240 | 30 | 1,510 | 356 | 239 | 33 |
| projf | 35 | 21 | 30 | 37 | 37 | 21 | 33 |
| uvm | 259 | 206 | 203 | 346 | 277 | 206 | 205 |
| cvfpu | 88 | 67 | 52 | 274 | 117 | 67 | 54 |
| cv32e40s | 62 | 55 | 55 | 107 | 81 | 55 | 59 |
| zipcpu | 54 | 27 | 46 | 49 | 51 | 28 | 50 |
| cva5 | 64 | 37 | 55 | 123 | 71 | 37 | 58 |
| riscv-dv | 397 | 313 | 120 | 525 | 398 | 313 | 124 |
| tnoc | 438 | 432 | 156 | 109 | 415 | 430 | 157 |

## Caveats

- **Times are not like for like where a tool reads less.** svlint does not
  elaborate, so where it cannot parse a design (taxi 278 errors, scr1 26) it
  lints less and is faster than it would be. Verilator's errors on ibex (51)
  and uvm (51) are constructs it does not support. The error-count table is in
  `~/proj/sigilsbench/results/tools-*.txt` format and `scripts/tools.py`
  prints it; svparse and slang agree on all but a few designs (rsd 94 and 57,
  riscv-dv 0 and 7, cva5 17 and 12, tnoc 20 and 18, uvm 0 and 2).
- **Small designs are in the noise.** Below about 50 ms, process start and
  file reading dominate and one run varies by a few ms; the geometric mean
  weights those designs as much as blackparrot.
- **rsd:** slang's 0.10 s is with `--error-limit=0` and 57 errors to print;
  an earlier run that gave 0.01 s had stopped at the error limit.
- **Memory is the peak of the whole process.** svparse is a Go program, so the
  collector lets the heap grow before it collects; the figure is higher than
  the live data.
- **Machine load:** three runs each on an otherwise idle machine, so spread
  is small, but this is one machine and one day.
- The CPU time in `check` is spread over about two cores (parse, name check
  and elaboration run in parallel), so wall time is below the CPU total; the
  slang figures are also multi-threaded.
