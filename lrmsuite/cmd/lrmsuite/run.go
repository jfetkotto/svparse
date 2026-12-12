package main

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

// Verdicts: how a tool's answer compares with what the LRM says.
const (
	vOK          = "ok"
	vFalseReject = "false-reject" // rejects a legal file
	vFalseAccept = "false-accept" // accepts an illegal file
	vCrash       = "crash"        // killed, panicked or timed out
	// vWrongError: an illegal file is rejected, but not on any line its
	// error-line: names, so the tool objects to something else.
	vWrongError = "wrong-error"
)

// A tool is one parser or compiler the suite runs. accepts reports how it
// answers for a file: argv builds the command line.
type tool struct {
	name string
	// prepare makes the tool ready (building it) and reports whether it can run.
	prepare func(dir string) (bool, error)
	argv    func(t *Test, abs string) []string
	bin     string
	// rejected reports, from the output, a rejection the exit status does
	// not show (nil: the exit status alone decides).
	rejected func(out string) bool
	// locates is set for a tool that gives every error a line: one that
	// rejects a file without naming a line is then wrong-error too.
	locates bool
}

func tools() []*tool {
	empty := ""
	return []*tool{
		{
			name: "svparse2",
			prepare: func(dir string) (bool, error) {
				return buildGo(dir, "svparse2", "github.com/jfetkotto/svparse/v2/cmd/svparse")
			},
			locates: true,
			argv: func(t *Test, abs string) []string {
				a := []string{"check"}
				if t.Top != "" {
					a = append(a, "--top", t.Top)
				}
				for _, d := range t.Defines {
					a = append(a, "-D", d)
				}
				return append(a, abs)
			},
		},
		{
			name: "svparse0",
			prepare: func(dir string) (bool, error) {
				return buildGo(dir, "svparse0", "github.com/jfetkotto/svparse/lrmsuite/cmd/rootparse")
			},
			argv: func(t *Test, abs string) []string { return []string{abs} },
		},
		{
			name: "slang",
			prepare: func(string) (bool, error) {
				_, err := exec.LookPath("slang")
				return err == nil, nil
			},
			locates: true,
			argv: func(t *Test, abs string) []string {
				a := []string{"-q", "--std", "1800-2023"}
				if t.Top != "" {
					a = append(a, "--top", t.Top)
				}
				for _, d := range t.Defines {
					a = append(a, "-D"+d)
				}
				return append(a, abs)
			},
		},
		{
			name: "verilator",
			prepare: func(string) (bool, error) {
				_, err := exec.LookPath("verilator")
				return err == nil, nil
			},
			argv: func(t *Test, abs string) []string {
				// -Wno-fatal keeps style warnings from failing legal files, but
				// it also demotes an elaboration $error (LRM 20.11) to the
				// USERERROR warning: rejected counts that one as an error.
				a := []string{"--lint-only", "--language", "1800-2023", "-Wno-fatal", "-Wno-MULTITOP", "-Wno-DECLFILENAME"}
				if t.Top != "" {
					a = append(a, "--top-module", t.Top)
				}
				for _, d := range t.Defines {
					a = append(a, "-D"+d)
				}
				return append(a, abs)
			},
			rejected: func(out string) bool {
				return strings.Contains(out, "%Warning-USERERROR") || strings.Contains(out, "%Warning-USERFATAL")
			},
		},
		{
			name: "svlint",
			prepare: func(dir string) (bool, error) {
				if _, err := exec.LookPath("svlint"); err != nil {
					return false, nil
				}
				// An empty configuration enables no rules: only the parse counts.
				empty = filepath.Join(dir, "empty.toml")
				return true, os.WriteFile(empty, nil, 0o644)
			},
			argv: func(t *Test, abs string) []string {
				a := []string{"-c", empty}
				for _, d := range t.Defines {
					a = append(a, "-d", d)
				}
				return append(a, abs)
			},
		},
	}
}

// buildGo builds package pkg into dir/name and reports success.
func buildGo(dir, name, pkg string) (bool, error) {
	out := filepath.Join(dir, name)
	cmd := exec.Command("go", "build", "-o", out, pkg)
	if b, err := cmd.CombinedOutput(); err != nil {
		return false, fmt.Errorf("building %s: %v\n%s", name, err, b)
	}
	return true, nil
}

// An outcome is one tool's answer for one test.
type outcome struct {
	test    *Test
	verdict string
	note    string
}

func (t *tool) run(test *Test) outcome {
	abs, _ := filepath.Abs(test.Path)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	argv := t.argv(test, abs)
	bin := t.bin
	cmd := exec.CommandContext(ctx, bin, argv...)
	cmd.Dir = filepath.Dir(abs)
	// A tool may start helpers (verilator is a wrapper around verilator_bin):
	// run them as one group so a timeout ends them all.
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }
	cmd.WaitDelay = 2 * time.Second
	var buf bytes.Buffer
	cmd.Stdout, cmd.Stderr = &buf, &buf
	err := cmd.Run()
	out := buf.String()
	o := outcome{test: test}
	var exit *exec.ExitError
	switch {
	case ctx.Err() != nil:
		o.verdict, o.note = vCrash, "timeout"
		return o
	case errors.As(err, &exit) && exit.ExitCode() < 0, strings.Contains(out, "panic:"), strings.Contains(out, "SIGSEGV"):
		o.verdict, o.note = vCrash, firstLine(out)
		return o
	case err != nil && !errors.As(err, &exit):
		o.verdict, o.note = vCrash, err.Error()
		return o
	}
	accepted := err == nil && (t.rejected == nil || !t.rejected(out))
	o.note = firstLine(strings.ReplaceAll(out, filepath.Dir(abs)+string(filepath.Separator), ""))
	switch {
	case test.Expect == "error" && !accepted && len(test.ErrorLines) > 0:
		lines := errorLines(out, filepath.Base(abs))
		if len(lines) == 0 && !t.locates || anyIn(lines, test.ErrorLines) {
			o.verdict = vOK
		} else {
			o.verdict = vWrongError
		}
	case test.Expect == "pass" && accepted, test.Expect == "error" && !accepted:
		o.verdict = vOK
	case test.Expect == "pass":
		o.verdict = vFalseReject
	default:
		o.verdict = vFalseAccept
	}
	return o
}

// errorLines are the line numbers of the errors out reports in file name:
// the lines that mention "name:<line>" and say error (or fatal).
func errorLines(out, name string) []int {
	var res []int
	for _, l := range strings.Split(out, "\n") {
		low := strings.ToLower(l)
		if !strings.Contains(low, "error") && !strings.Contains(low, "fatal") {
			continue
		}
		i := strings.Index(l, name+":")
		if i < 0 {
			continue
		}
		rest := l[i+len(name)+1:]
		n := 0
		for n < len(rest) && rest[n] >= '0' && rest[n] <= '9' {
			n++
		}
		if v, err := strconv.Atoi(rest[:n]); err == nil {
			res = append(res, v)
		}
	}
	return res
}

func anyIn(got, want []int) bool {
	for _, g := range got {
		for _, w := range want {
			if g == w {
				return true
			}
		}
	}
	return false
}

// firstLine is the first line of s that says something, trimmed for a table.
func firstLine(s string) string {
	lines := strings.Split(s, "\n")
	for _, l := range lines { // an error line is worth more than a warning that came first
		if strings.Contains(strings.ToLower(l), "error") {
			lines = []string{l}
			break
		}
	}
	for _, l := range lines {
		l = strings.TrimSpace(l)
		if l == "" {
			continue
		}
		l = strings.ReplaceAll(l, "\t", " ")
		if len(l) > 160 {
			l = l[:160]
		}
		return l
	}
	return ""
}

func cmdRun(args []string, check bool) error {
	fs := flag.NewFlagSet("run", flag.ExitOnError)
	only := fs.String("tool", "", "comma separated tool names (default: all that are installed)")
	chapter := fs.String("chapter", "", "only this chapter")
	verbose := fs.Bool("v", false, "list every mismatch")
	prune := fs.Bool("prune", false, "with check: remove baseline lines of tests that now agree")
	fs.Parse(args)

	tests, err := loadTests()
	if err != nil {
		return err
	}
	var sel []*Test
	for _, t := range tests {
		if *chapter == "" || t.Chapter == *chapter {
			sel = append(sel, t)
		}
	}
	dir, err := os.MkdirTemp("", "lrmsuite")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	want := map[string]bool{}
	for _, n := range strings.Split(*only, ",") {
		if n != "" {
			want[n] = true
		}
	}
	failed := false
	for _, t := range tools() {
		if len(want) > 0 && !want[t.name] {
			continue
		}
		ok, err := t.prepare(dir)
		if err != nil {
			return err
		}
		if !ok {
			fmt.Printf("%-10s not installed, skipped\n", t.name)
			continue
		}
		t.bin = filepath.Join(dir, t.name)
		if t.name == "slang" || t.name == "verilator" || t.name == "svlint" {
			t.bin, _ = exec.LookPath(t.name)
		}
		res := runAll(t, sel)
		counts := map[string]int{}
		for _, o := range res {
			counts[o.verdict]++
		}
		fmt.Printf("%-10s %4d tests: %d ok, %d false-reject, %d false-accept, %d wrong-error, %d crash\n",
			t.name, len(res), counts[vOK], counts[vFalseReject], counts[vFalseAccept], counts[vWrongError], counts[vCrash])
		if *verbose {
			for _, o := range res {
				if o.verdict != vOK {
					fmt.Printf("  %-13s %s  %s\n", o.verdict, o.test.Path, o.note)
				}
			}
		}
		if check {
			if *prune {
				if err := pruneBaseline(t.name, res); err != nil {
					return err
				}
			}
			if mismatch(t.name, res) {
				failed = true
			}
		} else if *chapter == "" {
			if err := writeResults(t.name, res); err != nil {
				return err
			}
		}
	}
	if failed {
		return errors.New("a tool differs from its baseline")
	}
	return nil
}

func runAll(t *tool, tests []*Test) []outcome {
	res := make([]outcome, len(tests))
	var wg sync.WaitGroup
	sem := make(chan struct{}, runtime.NumCPU())
	for i, test := range tests {
		wg.Add(1)
		sem <- struct{}{}
		go func() {
			defer wg.Done()
			defer func() { <-sem }()
			res[i] = t.run(test)
		}()
	}
	wg.Wait()
	return res
}

func writeResults(name string, res []outcome) error {
	if err := os.MkdirAll("results", 0o755); err != nil {
		return err
	}
	var b strings.Builder
	for _, o := range res {
		fmt.Fprintf(&b, "%s\t%s\t%s\n", o.test.Path, o.verdict, o.note)
	}
	return os.WriteFile(filepath.Join("results", name+".tsv"), []byte(b.String()), 0o644)
}

// mismatch compares res with baseline/<tool>.txt, whose lines are
// "path<TAB>verdict<TAB>reason". A tool with no baseline file is not checked:
// the others are reported on, not held to the standard.
func mismatch(name string, res []outcome) bool {
	f, err := os.Open(filepath.Join("baseline", name+".txt"))
	if err != nil {
		return false
	}
	defer f.Close()
	base := map[string]string{}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		l := sc.Text()
		if l == "" || strings.HasPrefix(l, "#") {
			continue
		}
		f := strings.Split(l, "\t")
		if len(f) < 3 || strings.TrimSpace(f[2]) == "" {
			fmt.Printf("  %s: baseline line has no reason: %s\n", name, l)
			return true
		}
		base[f[0]] = f[1]
	}
	bad := false
	seen := map[string]bool{}
	for _, o := range res {
		seen[o.test.Path] = true
		want, listed := base[o.test.Path]
		switch {
		case o.verdict == vOK && listed:
			fmt.Printf("  %s: %s now agrees with the LRM, remove it from the baseline\n", name, o.test.Path)
			bad = true
		case o.verdict != vOK && (!listed || want != o.verdict):
			fmt.Printf("  %s: %s is %s (baseline: %q)\n", name, o.test.Path, o.verdict, want)
			bad = true
		}
	}
	var stale []string
	for p := range base {
		if !seen[p] {
			if _, err := os.Stat(p); err != nil {
				stale = append(stale, p)
			}
		}
	}
	sort.Strings(stale)
	for _, p := range stale {
		fmt.Printf("  %s: baseline names %s, which no longer exists\n", name, p)
		bad = true
	}
	return bad
}

// pruneBaseline removes the lines of baseline/<tool>.txt whose tests now
// agree with the LRM. It only ever removes: a fix may shorten the baseline,
// nothing else may change it.
func pruneBaseline(name string, res []outcome) error {
	path := filepath.Join("baseline", name+".txt")
	data, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	ok := map[string]bool{}
	for _, o := range res {
		if o.verdict == vOK {
			ok[o.test.Path] = true
		}
	}
	var keep []string
	removed := 0
	for _, l := range strings.Split(strings.TrimRight(string(data), "\n"), "\n") {
		if p, _, _ := strings.Cut(l, "\t"); ok[p] && !strings.HasPrefix(l, "#") {
			removed++
			continue
		}
		keep = append(keep, l)
	}
	if removed == 0 {
		return nil
	}
	fmt.Printf("  %s: removed %d fixed lines from the baseline\n", name, removed)
	return os.WriteFile(path, []byte(strings.Join(keep, "\n")+"\n"), 0o644)
}
