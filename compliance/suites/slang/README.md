# slang's unit test sources

The SystemVerilog inside the unit tests of
[slang](https://github.com/MikePopoloski/slang), MIT licensed (see `LICENSE`),
vendored by `scripts/slangtests.py`. Each file is named for the test it comes
from; a directory holds the files one test compiles together. `expected.txt`
gives the commit and slang version, and the lines slang reports an error on.

`internal/conformance.TestSlangCorpus` checks each unit and compares the lines.
`../slang-tests-baseline.txt` lists every difference: `missing` lines only slang
reports, `extra` lines only svparse reports, and a reason. The reason names a
note in the issues repository, or says how the LRM settles it. A difference is
not always a svparse fault: slang is stricter than the LRM in places, and
lenient in others.

Change the baseline only on purpose, as the other baselines. An entry goes when
a fix lands. To refresh the corpus from a newer slang:

    python3 -I scripts/slangtests.py PATH/TO/slang
