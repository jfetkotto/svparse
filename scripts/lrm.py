#!/usr/bin/env python3
"""Search and read the SystemVerilog LRM, IEEE 1800-2023.

    scripts/lrm.py --setup           make the venv that holds pypdf (once)
    scripts/lrm.py REGEX [-w CHARS]  show each match with CHARS around it
    scripts/lrm.py --clause 16.14.1  print one clause

$LRM_PDF names your copy of the PDF; any other edition is refused. It is needed
to extract the text, not to search it afterwards. Page numbers printed are PDF
pages. The text is cached in .cache/lrm in the repository, which git ignores:
the standard is copyrighted and must not be committed.
"""
import argparse, json, os, re, subprocess, sys

PDF = os.environ.get("LRM_PDF")
ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
CACHE = os.path.join(ROOT, ".cache", "lrm")
VENV = os.path.join(CACHE, "venv")
TEXT = os.path.join(CACHE, "1800-2023.json")
# Licence footers repeated on every page: noise, and they name the licensee.
FOOTER = re.compile(r"Authorized licensed use|Downloaded on|Restrictions apply|^Copyright ©")


def setup():
    subprocess.run([sys.executable, "-m", "venv", VENV], check=True)
    subprocess.run([os.path.join(VENV, "bin", "pip"), "install", "-q", "pypdf"], check=True)


def pages():
    if os.path.exists(TEXT) and (not PDF or os.path.getmtime(TEXT) >= os.path.getmtime(PDF)):
        with open(TEXT) as f:
            return json.load(f)
    python = os.path.join(VENV, "bin", "python")
    if not os.path.exists(python):
        sys.exit("run scripts/lrm.py --setup first")
    if not PDF or not os.path.isfile(PDF):
        sys.exit("set LRM_PDF to your copy of the IEEE 1800-2023 PDF")
    code = ("import json,logging,sys,pypdf;logging.disable(logging.CRITICAL);"
            "json.dump([p.extract_text() for p in pypdf.PdfReader(sys.argv[1]).pages],sys.stdout)")
    out = subprocess.run([python, "-I", "-c", code, PDF], check=True, capture_output=True, text=True).stdout
    found = ["\n".join(l for l in p.split("\n") if not FOOTER.search(l)) for p in json.loads(out)]
    if not re.search(r"IEEE Std 1800\W*2023", found[0]):  # the title page
        sys.exit(f"{PDF} is not IEEE 1800-2023")
    with open(TEXT, "w") as f:
        json.dump(found, f)
    return found


def clause(found, number):
    """The text from the clause's heading to the next heading that is not
    inside it. Table of contents lines (dot leaders) are not headings."""
    # A heading has no period after its number and is a short line that does not
    # end a sentence; a cross-reference that wraps to a line start usually does.
    heading = re.compile(r"^(\d+(?:\.\d+)+|[A-Z](?:\.\d+)+) +[A-Z$`\"'“][^;]{0,90}(?<![.;,:]) *$")
    printing = False
    for i, page in enumerate(found):
        for line in page.split("\n"):
            m = None if "...." in line else heading.match(line)
            if m and m.group(1) == number:
                printing = True
                print(f"=== p {i + 1}")
            elif printing and m and is_after(m.group(1), number):
                return True
            if printing:
                print(line)
    return printing


def is_after(other, number):
    """Whether other is a later clause outside number: a cross-reference that
    wraps to the start of a line points elsewhere and is rarely the next one."""
    a, b = other.split("."), number.split(".")
    if a[: len(b)] == b:
        return False
    if a[0] != b[0]:  # the last subclause of a clause ends where the next begins
        return a[0].isdigit() and b[0].isdigit() and int(a[0]) == int(b[0]) + 1 and a[1:] == ["1"]
    return [int(x) for x in a[1:]] > [int(x) for x in b[1:]]


def main():
    ap = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    ap.add_argument("regex", nargs="?")
    ap.add_argument("-w", "--width", type=int, default=300)
    ap.add_argument("--clause")
    ap.add_argument("--setup", action="store_true")
    a = ap.parse_args()
    os.makedirs(CACHE, exist_ok=True)
    if a.setup:
        setup()
        print("ready:", len(pages()), "pages of IEEE 1800-2023")
    elif a.clause:
        if not clause(pages(), a.clause):
            sys.exit(f"no heading for clause {a.clause}: search for it instead")
    elif a.regex:
        hits = 0
        for i, page in enumerate(pages()):
            for m in re.finditer(a.regex, page):
                hits += 1
                print(f"=== p {i + 1}")
                print(page[max(0, m.start() - a.width) : m.end() + a.width])
        if not hits:
            sys.exit("no match (the text wraps lines: try \\s+ between words)")
    else:
        ap.error("give a regex, --clause or --setup")


if __name__ == "__main__":
    try:
        main()
    except BrokenPipeError:  # piped into head
        os.dup2(os.open(os.devnull, os.O_WRONLY), sys.stdout.fileno())
