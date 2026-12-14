// The other parsers we can reach, run on the lrm suite. slang is the
// independent check on the tests and is held to a baseline of rulings; the
// rest are only reported on.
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
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

const resultsDir = "results"

var toolNames = []string{"svparse", "slang", "verilator", "svlint"}

func init() {
	commands["run"] = command{"run [-tool svparse,slang,verilator,svlint] [-v] [lrm/ch9...]", cmdRun}
	commands["matrix"] = command{"matrix", cmdMatrix}
	checks = append(checks, check{"lrm", checkSlang})
}

// A tool is another parser or compiler.
type tool struct {
	name string
	argv func(t *Test, abs, empty string) []string
	// rejected reports, from the output, a rejection the exit status does
	// not show (nil: the exit status alone decides).
	rejected func(out string) bool
	// locates is set for a tool that gives every error a line: one that
	// rejects a file without naming a line is then wrong-line too.
	locates bool
}

var tools = map[string]*tool{
	"slang": {
		name:    "slang",
		locates: true,
		argv: func(t *Test, abs, _ string) []string {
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
	"verilator": {
		name: "verilator",
		argv: func(t *Test, abs, _ string) []string {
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
	"svlint": {
		name: "svlint",
		argv: func(t *Test, abs, empty string) []string {
			// An empty configuration enables no rules: only the parse counts.
			a := []string{"-c", empty}
			for _, d := range t.Defines {
				a = append(a, "-d", d)
			}
			return append(a, abs)
		},
	},
}

// run answers one test: the verdicts and the first line of what was said.
func (t *tool) run(bin, empty string, test *Test) (verdicts []string, note string) {
	abs, _ := filepath.Abs(test.Path)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin, t.argv(test, abs, empty)...)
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
	var exit *exec.ExitError
	switch {
	case ctx.Err() != nil:
		return []string{vCrash}, "timeout"
	case errors.As(err, &exit) && exit.ExitCode() < 0, strings.Contains(out, "panic:"), strings.Contains(out, "SIGSEGV"):
		return []string{vCrash}, firstLine(out)
	case err != nil && !errors.As(err, &exit):
		return []string{vCrash}, err.Error()
	}
	accepted := err == nil && (t.rejected == nil || !t.rejected(out))
	note = firstLine(strings.ReplaceAll(out, filepath.Dir(abs)+string(filepath.Separator), ""))
	lines := outputLines(out, filepath.Base(abs))
	if !t.locates && len(lines) == 0 {
		lines = test.ErrorLines
	}
	return judgeLRM(test, accepted, lines), note
}

// outputLines are the line numbers of the errors out reports in file name:
// the lines that mention "name:<line>" and say error (or fatal).
func outputLines(out, name string) []int {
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
		l = strings.ReplaceAll(strings.TrimSpace(l), "\t", " ")
		if l == "" {
			continue
		}
		return l[:min(len(l), 160)]
	}
	return ""
}

// runTool runs an installed tool on the tests. ok is false if it is not there.
func runTool(t *tool, tests []*Test) (verdicts [][]string, notes []string, ok bool, err error) {
	bin, err := exec.LookPath(t.name)
	if err != nil {
		return nil, nil, false, nil
	}
	dir, err := os.MkdirTemp("", "compliance")
	if err != nil {
		return nil, nil, false, err
	}
	defer os.RemoveAll(dir)
	empty := filepath.Join(dir, "empty.toml")
	if err := os.WriteFile(empty, nil, 0o644); err != nil {
		return nil, nil, false, err
	}
	verdicts, notes = make([][]string, len(tests)), make([]string, len(tests))
	var wg sync.WaitGroup
	sem := make(chan struct{}, runtime.NumCPU())
	for i, test := range tests {
		wg.Add(1)
		sem <- struct{}{}
		go func() {
			defer wg.Done()
			defer func() { <-sem }()
			verdicts[i], notes[i] = t.run(bin, empty, test)
		}()
	}
	wg.Wait()
	return verdicts, notes, true, nil
}

// selectedTests are the lrm tests of the cases.
func selectedTests(cases []*Case) ([]*Test, []*Case, error) {
	all, err := loadTests()
	if err != nil {
		return nil, nil, err
	}
	byID := map[string]*Test{}
	for _, t := range all {
		byID[t.ID] = t
	}
	var tests []*Test
	var sel []*Case
	for _, c := range cases {
		if t := byID[c.ID]; t != nil {
			tests, sel = append(tests, t), append(sel, c)
		}
	}
	return tests, sel, nil
}

func checkSlang(cases []*Case, _ []*Result, args []string, prune bool) (bool, error) {
	tests, sel, err := selectedTests(cases)
	if err != nil {
		return false, err
	}
	verdicts, _, ok, err := runTool(tools["slang"], tests)
	if err != nil {
		return false, err
	}
	if !ok {
		fmt.Println("slang    not installed, skipped")
		return true, nil
	}
	base, err := readBaseline(slangBaseline)
	if err != nil {
		return false, err
	}
	// Only the lrm suite is run through slang.
	var lrmArgs []string
	for _, a := range args {
		if under(a, "lrm") {
			lrmArgs = append(lrmArgs, a)
		}
	}
	fmt.Println("slang against the lrm suite, held to " + slangBaseline + ":")
	return compare("slang", base, sel, verdicts, lrmArgs, prune)
}

func cmdRun(args []string) error {
	fs := flag.NewFlagSet("run", flag.ContinueOnError)
	only := fs.String("tool", strings.Join(toolNames, ","), "comma separated tool names")
	verbose := fs.Bool("v", false, "list every mismatch")
	if err := fs.Parse(args); err != nil {
		return err
	}
	sel := fs.Args()
	if len(sel) == 0 {
		sel = []string{"lrm"}
	}
	for _, a := range sel {
		if !under(a, "lrm") {
			return fmt.Errorf("run compares tools on the lrm suite only, not %q", a)
		}
	}
	cases, err := loadCases(sel)
	if err != nil {
		return err
	}
	tests, cases, err := selectedTests(cases)
	if err != nil {
		return err
	}
	for _, name := range strings.Split(*only, ",") {
		var verdicts [][]string
		var notes []string
		switch {
		case name == "svparse":
			for i, r := range runJobs(cases) {
				verdicts = append(verdicts, judge(cases[i], r))
				note := r.Crash
				if len(r.Diags) > 0 {
					note = r.Diags[0].Text
				}
				notes = append(notes, firstLine(strings.ReplaceAll(note, filepath.Dir(cases[i].Job.Files[0])+string(filepath.Separator), "")))
			}
		case tools[name] != nil:
			var ok bool
			verdicts, notes, ok, err = runTool(tools[name], tests)
			if err != nil {
				return err
			}
			if !ok {
				fmt.Printf("%-10s not installed, skipped\n", name)
				continue
			}
		default:
			return fmt.Errorf("unknown tool %q (of %s)", name, strings.Join(toolNames, ", "))
		}
		counts := map[string]int{}
		var rows strings.Builder
		for i, t := range tests {
			v := "ok"
			if len(verdicts[i]) > 0 {
				v = verdicts[i][0]
				if *verbose {
					fmt.Printf("  %-13s %s  %s\n", v, t.ID, notes[i])
				}
			}
			counts[v]++
			fmt.Fprintf(&rows, "%s\t%s\t%s\n", t.ID, v, notes[i])
		}
		fmt.Printf("%-10s %4d tests: %d ok, %d false-reject, %d false-accept, %d wrong-line, %d crash\n",
			name, len(tests), counts["ok"], counts[vFalseReject], counts[vFalseAccept], counts[vWrongLine], counts[vCrash])
		if slices.Equal(sel, []string{"lrm"}) {
			if err := os.MkdirAll(resultsDir, 0o755); err != nil {
				return err
			}
			if err := os.WriteFile(filepath.Join(resultsDir, name+".tsv"), []byte(rows.String()), 0o644); err != nil {
				return err
			}
		}
	}
	return nil
}

// cmdMatrix writes results/matrix.md: for each chapter, how many tests each
// tool agrees with the LRM on.
func cmdMatrix([]string) error {
	tests, err := loadTests()
	if err != nil {
		return err
	}
	titles, _, err := loadClauses()
	if err != nil {
		return err
	}
	verdicts := map[string]map[string]string{}
	var cols []string
	for _, name := range toolNames {
		f, err := os.Open(filepath.Join(resultsDir, name+".tsv"))
		if err != nil {
			continue
		}
		m := map[string]string{}
		sc := bufio.NewScanner(f)
		for sc.Scan() {
			if p := strings.Split(sc.Text(), "\t"); len(p) >= 2 {
				m[p[0]] = p[1]
			}
		}
		f.Close()
		verdicts[name], cols = m, append(cols, name)
	}
	if len(cols) == 0 {
		return errors.New("no results: go run . run first")
	}
	perChapter := map[string]int{}
	agree := map[string]map[string]int{}
	var chapters []string
	for _, t := range tests {
		if perChapter[t.Chapter] == 0 {
			chapters = append(chapters, t.Chapter)
		}
		perChapter[t.Chapter]++
		for name, m := range verdicts {
			if agree[name] == nil {
				agree[name] = map[string]int{}
			}
			if m[t.ID] == "ok" {
				agree[name][t.Chapter]++
			}
		}
	}
	sort.Slice(chapters, func(i, j int) bool { return chapterLess(chapters[i], chapters[j]) })
	var b strings.Builder
	b.WriteString("# LRM suite results\n\nTests each tool agrees with the LRM on, by chapter. Written by `go run . matrix`.\n\n| Chapter | Tests |")
	for _, n := range cols {
		b.WriteString(" " + n + " |")
	}
	b.WriteString("\n|---|---:|" + strings.Repeat("---:|", len(cols)) + "\n")
	tot := map[string]int{}
	all := 0
	for _, ch := range chapters {
		fmt.Fprintf(&b, "| %s %s | %d |", ch, titles[ch], perChapter[ch])
		all += perChapter[ch]
		for _, n := range cols {
			fmt.Fprintf(&b, " %d |", agree[n][ch])
			tot[n] += agree[n][ch]
		}
		b.WriteString("\n")
	}
	fmt.Fprintf(&b, "| **Total** | **%d** |", all)
	for _, n := range cols {
		fmt.Fprintf(&b, " **%d** |", tot[n])
	}
	b.WriteString("\n")
	return os.WriteFile(filepath.Join(resultsDir, "matrix.md"), []byte(b.String()), 0o644)
}
