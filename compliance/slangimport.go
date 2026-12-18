// The importer of slang's unit test sources.
package main

import (
	"context"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

func init() { updates["slang"] = updateSlang }

var (
	rawOpen = regexp.MustCompile(`R"([A-Za-z_]*)\(`)
	// What comes just before a raw string that is source text, not expected output.
	takes = regexp.MustCompile(`(fromText\(|parseCompilationUnit\(|SensitivityHarness \w+\(|` +
		`\b(?:text|code|src|source|testSource)\d?\s*=)\s*$`)
	otherOptions = regexp.MustCompile(`CompilationFlags::(\w+)|AnalysisFlags::\w+|LanguageVersion::v1800_2017|` +
		`LexerOptions|PreprocessorOptions|ParserOptions|AnalysisOptions|\b(?:options|coptions)\.\w+\s*=`)
	// Tests that hand a piece of a file to the parser, which no tool can compile.
	fragment = regexp.MustCompile(`\b(?:parseStatement|parseExpression|parseMember|parseName|parseGuess|` +
		`lexToken|lexRawToken)\s*\(`)
	testCase    = regexp.MustCompile(`(?m)^TEST_CASE\(`)
	testName    = regexp.MustCompile(`^TEST_CASE\(\s*"((?:[^"\\]|\\.)*)"`)
	compilation = regexp.MustCompile(`\bCompilation \w+[;(]`)
	notSlug     = regexp.MustCompile(`[^a-z0-9]+`)
	slangError  = regexp.MustCompile(`^(.+?)\.sv:(\d+):\d+: (?:fatal )?error: `)
)

// A unit is what one compilation of a slang test takes.
type unit struct {
	name    string
	sources []string
	why     string // why it is not compared, or ""
	clean   bool   // the test expects no errors
}

// A rawString is a C++ raw string literal: its text and where it starts.
type rawString struct {
	at, end int
	text    string
}

func rawStrings(s string) []rawString {
	var out []rawString
	for from := 0; ; {
		m := rawOpen.FindStringSubmatchIndex(s[from:])
		if m == nil {
			return out
		}
		at, body := from+m[0], from+m[1]
		closing := ")" + s[from+m[2]:from+m[3]] + `"`
		n := strings.Index(s[body:], closing)
		if n < 0 {
			from = body
			continue
		}
		out = append(out, rawString{at, body + n + len(closing), s[body : body+n]})
		from = body + n + len(closing)
	}
}

// slug names a case after its test.
func slug(name string) string {
	s := strings.Trim(notSlug.ReplaceAllString(strings.ToLower(name), "-"), "-")
	s = strings.TrimRight(s[:min(len(s), 60)], "-")
	if s == "" {
		return "case"
	}
	return s
}

// slangSources finds the units of the .cpp files under dir, in file order.
func slangSources(dir string) ([]unit, error) {
	var files []string
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() && filepath.Ext(p) == ".cpp" {
			files = append(files, p)
		}
		return err
	})
	if err != nil {
		return nil, err
	}
	sort.Strings(files)
	seen := map[string]int{}
	var out []unit
	for _, file := range files {
		data, err := os.ReadFile(file)
		if err != nil {
			return nil, err
		}
		text := string(data)
		group := strings.ToLower(strings.TrimSuffix(strings.TrimSuffix(filepath.Base(file), ".cpp"), "Tests"))
		starts := testCase.FindAllStringIndex(text, -1)
		for i, s := range starts {
			end := len(text)
			if i+1 < len(starts) {
				end = starts[i+1][0]
			}
			body := text[s[0]:end]
			test := "case " + strconv.Itoa(i)
			if m := testName.FindStringSubmatch(body); m != nil {
				test = m[1]
			}
			var sources []string
			var bare strings.Builder // the test without its raw strings
			last := 0
			for _, r := range rawStrings(body) {
				if takes.MatchString(body[max(0, r.at-80):r.at]) {
					sources = append(sources, r.text)
				}
				bare.WriteString(body[last:r.at] + `""`)
				last = r.end
			}
			bare.WriteString(body[last:])
			if len(sources) == 0 {
				continue
			}
			code := bare.String()
			why := ""
			switch {
			case fragment.MatchString(code):
				why = "fragment"
			case slices.ContainsFunc(otherOptions.FindAllStringSubmatch(code, -1), func(m []string) bool { return m[1] != "None" }):
				why = "options"
			}
			clean := strings.Contains(code, "NO_COMPILATION_ERRORS") && !strings.Contains(code, "diag::")
			// Several trees added to one compilation are one program.
			together := strings.Count(code, "addSyntaxTree") >= 2 && len(compilation.FindAllString(code, -1)) == 1
			groups := [][]string{sources}
			if !together {
				groups = nil
				for _, s := range sources {
					groups = append(groups, []string{s})
				}
			}
			for _, g := range groups {
				name := group + "/" + slug(test)
				seen[name]++
				if seen[name] > 1 {
					name += "-" + strconv.Itoa(seen[name])
				}
				out = append(out, unit{name, g, why, clean})
			}
		}
	}
	return out, nil
}

// write puts the unit under dir and returns its files.
func (u unit) write(dir string) ([]string, error) {
	path := filepath.Join(dir, filepath.FromSlash(u.name))
	files := []string{path + ".sv"}
	if len(u.sources) > 1 {
		files = nil
		for i := range u.sources {
			files = append(files, filepath.Join(path, "t"+strconv.Itoa(i)+".sv"))
		}
	}
	for i, f := range files {
		if err := os.MkdirAll(filepath.Dir(f), 0o755); err != nil {
			return nil, err
		}
		if err := os.WriteFile(f, []byte(u.sources[i]), 0o644); err != nil {
			return nil, err
		}
	}
	return files, nil
}

// judgedBy is the unit's line of expected.txt.
func (u unit) judgedBy(slang string, files []string) (string, error) {
	if u.why != "" {
		return u.name + "\tskip:" + u.why, nil
	}
	cwd, err := os.MkdirTemp("", "slang")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(cwd)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, slang, append([]string{"--std", "1800-2023", "--error-limit=0"}, files...)...)
	cmd.Dir = cwd
	out, err := cmd.CombinedOutput()
	if ctx.Err() != nil {
		return u.name + "\tskip:slang-timeout", nil
	}
	if cmd.ProcessState == nil {
		return "", err
	}
	if cmd.ProcessState.ExitCode() < 0 {
		return u.name + "\tskip:slang-crash", nil
	}
	type at struct {
		file string
		line int
	}
	var lines []at
	for _, line := range strings.Split(string(out), "\n") {
		if m := slangError.FindStringSubmatch(line); m != nil {
			n, _ := strconv.Atoi(m[2])
			x := at{line: n}
			if len(u.sources) > 1 {
				x.file = filepath.Base(m[1])
			}
			lines = append(lines, x)
		}
	}
	// A test that expects no errors, where slang's command line reports some,
	// needs something the command line was not given.
	if u.clean && len(lines) > 0 {
		return u.name + "\tskip:slang-cli-differs", nil
	}
	slices.SortFunc(lines, func(a, b at) int {
		if c := strings.Compare(a.file, b.file); c != 0 {
			return c
		}
		return a.line - b.line
	})
	var said []string
	for _, x := range slices.Compact(lines) {
		s := strconv.Itoa(x.line)
		if x.file != "" {
			s = x.file + ":" + s
		}
		said = append(said, s)
	}
	if len(said) == 0 {
		return u.name + "\tclean", nil
	}
	return u.name + "\t" + strings.Join(said, ","), nil
}

// updateSlang rewrites the suite and expected.txt from a slang checkout, and
// never the baseline, which changes only on purpose.
func updateSlang(args []string) error {
	fs := flag.NewFlagSet("update slang", flag.ContinueOnError)
	slang := fs.String("slang", "slang", "the slang that judges the units")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 1 {
		return errorf("usage: update slang [-slang path] <checkout>")
	}
	checkout := fs.Arg(0)
	// Everything that can fail is read before anything is removed.
	units, err := slangSources(filepath.Join(checkout, "tests/unittests"))
	if err != nil {
		return err
	}
	if len(units) == 0 {
		return errorf("no slang unit tests under %s", checkout)
	}
	license, err := os.ReadFile(filepath.Join(checkout, "LICENSE"))
	if err != nil {
		return err
	}
	commit, err := exec.Command("git", "-C", checkout, "rev-parse", "--short", "HEAD").Output()
	if err != nil {
		return err
	}
	version, err := exec.Command(*slang, "--version").Output()
	if err != nil {
		return err
	}
	old, err := os.ReadDir(slangDir)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	for _, d := range old {
		if d.IsDir() {
			if err := os.RemoveAll(filepath.Join(slangDir, d.Name())); err != nil {
				return err
			}
		}
	}
	dir, err := filepath.Abs(slangDir)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, "LICENSE"), license, 0o644); err != nil {
		return err
	}
	files := make([][]string, len(units))
	for i, u := range units {
		if files[i], err = u.write(dir); err != nil {
			return err
		}
	}
	rows, errs := make([]string, len(units)), make([]error, len(units))
	var wg sync.WaitGroup
	sem := make(chan struct{}, 8)
	for i, u := range units {
		wg.Add(1)
		sem <- struct{}{}
		go func() {
			defer wg.Done()
			defer func() { <-sem }()
			rows[i], errs[i] = u.judgedBy(*slang, files[i])
		}()
	}
	wg.Wait()
	skipped := 0
	for i := range rows {
		if errs[i] != nil {
			return errs[i]
		}
		if strings.Contains(rows[i], "\tskip:") {
			skipped++
		}
	}
	sort.Strings(rows)
	head := fmt.Sprintf("# slang's unit test sources at %s, judged by %s.\n# path<TAB>lines slang reports an error on, or clean, or skip:why.\n",
		strings.TrimSpace(string(commit)), strings.TrimSpace(string(version)))
	if err := os.WriteFile(filepath.Join(dir, "expected.txt"), []byte(head+strings.Join(rows, "\n")+"\n"), 0o644); err != nil {
		return err
	}
	fmt.Println(len(rows), "units,", skipped, "not compared")
	return nil
}
