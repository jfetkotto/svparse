// The sv-tests suite: chipsalliance/sv-tests, vendored unmodified (see
// suites/sv-tests/NOTICE.md). Each file says in its header what should happen:
// sv-tests tags every test with ":key: value" lines giving the pipeline stages
// it exercises, whether a tool must reject it, the top module and the defines.
package main

import (
	"encoding/json"
	"flag"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

const svtestsDir = "suites/sv-tests"

// declarationGradeChapters are the chapters whose files must also report no
// error from lexing and parsing beyond what the baseline records: a negative
// test about meaning must not be rejected by the parser too.
var declarationGradeChapters = map[string]bool{
	"chapter-5": true, "chapter-6": true, "chapter-7": true, "chapter-8": true,
	"chapter-13": true, "chapter-22": true, "chapter-23": true, "chapter-24": true,
	"chapter-25": true, "chapter-26": true,
}

func init() {
	suites = append(suites, Suite{"sv-tests", loadSVTests})
}

// Stage is a pipeline stage an sv-tests file can exercise, in pipeline
// order: a later stage implies running every earlier one.
type Stage int

const (
	StagePreprocessing Stage = iota + 1
	StageParsing
	StageElaboration
	StageSimulation
)

// maxImplemented is the latest stage svparse has. A test that exercises a
// later one is judged on what can be checked without it.
const maxImplemented = StageElaboration

var stageNames = map[string]Stage{
	"preprocessing": StagePreprocessing,
	"parsing":       StageParsing,
	"elaboration":   StageElaboration,
	"simulation":    StageSimulation,
	// Built for simulation but not run (the generated core tests): for a
	// tool that does not simulate, that is elaboration.
	"simulation_without_run": StageElaboration,
}

// Metadata is one sv-tests file's parsed header.
type Metadata struct {
	Tags []string
	// Files and IncDirs are the :files: / :incdirs: entries; empty means
	// the upstream default (the test file itself, and its own directory).
	Files, IncDirs []string
	TopModule      string
	// Types is the set of stages the test exercises. Upstream defaults an
	// unset :type: to "parsing elaboration".
	Types []Stage
	// UnknownTypes lists :type: words that are not a known stage, so a load
	// can fail loudly if upstream grows a new one.
	UnknownTypes []string
	// ShouldFail is true when the tool is expected to reject the file:
	// :should_fail_because: present, or :should_fail: 1.
	ShouldFail        bool
	ShouldFailBecause string
	Defines           map[string]string
}

// metaLine is upstream's own header-line pattern (tools/runner). Matching at
// the start of a line is what lets the header live inside a /* ... */ comment.
var metaLine = regexp.MustCompile(`^:([a-zA-Z_-]+):\s*(.+)`)

// ParseMetadata reads src's sv-tests header. It never fails: an unknown key
// is ignored and a missing one takes upstream's default, as the reference
// runner does.
func ParseMetadata(src string) Metadata {
	var (
		m          Metadata
		typeValue  = "parsing elaboration"
		shouldFail string
	)
	for _, line := range strings.Split(src, "\n") {
		g := metaLine.FindStringSubmatch(strings.TrimRight(line, "\r"))
		if g == nil {
			continue
		}
		value := strings.TrimSpace(g[2])
		switch strings.ToLower(g[1]) {
		case "tags":
			m.Tags = strings.Fields(value)
		case "files":
			m.Files = strings.Fields(value)
		case "incdirs":
			m.IncDirs = strings.Fields(value)
		case "top_module":
			m.TopModule = value
		case "type":
			typeValue = value
		case "should_fail":
			shouldFail = value
		case "should_fail_because":
			m.ShouldFailBecause = value
		case "defines":
			m.Defines = defineMap(strings.Fields(value))
		}
	}
	for _, word := range strings.Fields(typeValue) {
		if st, ok := stageNames[strings.ToLower(word)]; ok {
			m.Types = append(m.Types, st)
		} else {
			m.UnknownTypes = append(m.UnknownTypes, word)
		}
	}
	// Upstream: a :should_fail_because: forces should_fail on, even over an
	// explicit ":should_fail: 0".
	m.ShouldFail = m.ShouldFailBecause != "" || shouldFail == "1"
	return m
}

// stages are the earliest and latest stages the test names, 0 if none.
func (m Metadata) stages() (lo, hi Stage) {
	for _, s := range m.Types {
		if lo == 0 || s < lo {
			lo = s
		}
		hi = max(hi, s)
	}
	return lo, hi
}

// A lib is a library the sv-tests runner adds to every test carrying its tag:
// its files go before the test's own, its directories join the include path
// (conf/runners/libs.json upstream, where "uvm" is the UVM library).
type lib struct {
	Files   []string `json:"files"`
	IncDirs []string `json:"incdirs"`
}

// svCase is the case of the test at path (absolute), run the way the svparse
// command would, with the files, include directories, defines and top module
// its header names. A test that names :files: is those files.
func svCase(id, path string, meta Metadata, libs map[string]lib) *Case {
	lo, hi := meta.stages()
	ran := min(hi, maxImplemented)
	c := &Case{ID: id, Expect: "no errors"}
	if meta.ShouldFail {
		c.Expect = "an error (" + meta.ShouldFailBecause + ")"
	}
	if ran == 0 {
		c.Judge = func(*Result) []string { return nil }
		return c
	}
	dir := filepath.Dir(path)
	abs := func(p string) string {
		if filepath.IsAbs(p) {
			return p
		}
		return filepath.Join(dir, p)
	}
	// One compilation unit, as upstream's runners give a test's files on one
	// command line: bsg_defines.sv's macros reach the files after it.
	j := Job{Defines: meta.Defines, Elaborate: ran >= StageElaboration, SingleUnit: true}
	for _, tag := range meta.Tags {
		if l, ok := libs[tag]; ok {
			j.Files = append(j.Files, l.Files...)
			j.IncDirs = append(j.IncDirs, l.IncDirs...)
		}
	}
	if len(meta.Files) == 0 {
		j.Files = append(j.Files, path)
	}
	for _, f := range meta.Files {
		j.Files = append(j.Files, abs(f))
	}
	for _, d := range meta.IncDirs {
		j.IncDirs = append(j.IncDirs, abs(d))
	}
	if meta.TopModule != "" {
		j.Tops = []string{meta.TopModule}
	}
	c.Job = j
	// A test that must fail only in a stage svparse does not have (nothing
	// earlier than simulation) is a run-time outcome, which no static check
	// can reproduce: it is not judged unless it is rejected anyway.
	deferred := meta.ShouldFail && lo > maxImplemented
	c.Judge = func(r *Result) []string {
		var diags []Diag
		for _, d := range r.Diags {
			// A test of an early stage is judged on what that stage reports.
			// d.Code is empty when a file could not be read.
			if ran >= StageElaboration || d.Code == "preprocessor-error" || ran >= StageParsing && d.Code == "syntax-error" || d.Code == "" {
				diags = append(diags, d)
			}
		}
		switch {
		case meta.ShouldFail && len(diags) == 0 && !deferred:
			return []string{vFalseAccept}
		case !meta.ShouldFail && len(diags) > 0:
			return []string{vFalseReject}
		}
		return nil
	}
	return c
}

func loadSVTests() ([]*Case, error) {
	root, err := filepath.Abs(svtestsDir)
	if err != nil {
		return nil, err
	}
	var out []*Case
	err = walkSVTests(root, nil, func(rel, path string, meta Metadata) {
		c := svCase("sv-tests/"+rel, path, meta, nil)
		c.Job.Root, c.Job.Rel = root, rel
		c.Job.Tokens = true
		chapter, _, _ := strings.Cut(rel, "/")
		c.Job.ParseErrors = declarationGradeChapters[chapter]
		// The vendored files also say which lines are at fault, and hold the
		// parser to the two properties above.
		judge := c.Judge
		c.Judge = func(r *Result) []string {
			v := judge(r)
			if len(v) == 1 && v[0] == vFalseReject {
				v[0] += " extra=" + strings.Join(errorLines(r, c.Job.Files), ",")
			}
			if r.ParseErrors > 0 {
				v = append(v, vParseErrors+" "+itoa(r.ParseErrors))
			}
			if len(r.Dropped)+len(r.Accepted) > 0 {
				v = append(v, vDroppedToken+" dropped="+itoa(len(r.Dropped))+" accepted="+itoa(len(r.Accepted)))
			}
			return v
		}
		out = append(out, c)
	})
	return out, err
}

// walkSVTests calls f for each test under root that skip does not leave out.
func walkSVTests(root string, skip func(dir string) bool, f func(rel, path string, meta Metadata)) error {
	return filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if d.IsDir() {
			if skip != nil && rel != "." && skip(rel) {
				return filepath.SkipDir
			}
			return nil
		}
		if filepath.Ext(path) != ".sv" {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		meta := ParseMetadata(string(data))
		if len(meta.UnknownTypes) > 0 {
			return errorf("%s: unknown :type: words %v: teach stageNames about them", rel, meta.UnknownTypes)
		}
		f(rel, path, meta)
		return nil
	})
}

// The full checkout: the chapter and generic tests with the UVM library their
// uvm tags need, and everything the generators produced (real cores,
// templates). It is there only when -full or the environment names one.
func init() {
	verifyFlags = append(verifyFlags, func(fs *flag.FlagSet) {
		dir := fs.String("full", os.Getenv("SVPARSE_SVTESTS_EXTERNAL"), "a full sv-tests checkout (see fetch)")
		onParse = append(onParse, func() {
			if *dir != "" {
				suites = append(suites, Suite{"sv-tests-full", func() ([]*Case, error) { return loadFull(*dir) }})
			}
		})
	})
}

func loadFull(dir string) ([]*Case, error) {
	dir, err := filepath.Abs(dir)
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(filepath.Join(dir, "conf", "runners", "libs.json"))
	if err != nil {
		return nil, err
	}
	var libs map[string]lib
	if err := json.Unmarshal(data, &libs); err != nil {
		return nil, err
	}
	// Upstream writes a library's paths relative to third_party.
	third := filepath.Join(dir, "third_party")
	for _, l := range libs {
		for i, f := range l.Files {
			l.Files[i] = filepath.Join(third, f)
		}
		for i, d := range l.IncDirs {
			l.IncDirs[i] = filepath.Join(third, d)
		}
	}
	var out []*Case
	err = walkSVTests(filepath.Join(dir, "tests"), func(rel string) bool {
		return !strings.Contains(rel, "/") && !strings.HasPrefix(rel, "chapter-") && rel != "generic" && rel != "generated"
	}, func(rel, path string, meta Metadata) {
		out = append(out, svCase("sv-tests-full/"+rel, path, meta, libs))
	})
	return out, err
}
