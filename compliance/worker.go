// Cases are analysed in worker processes: the analysis runs on several
// goroutines, so only a process boundary is sure to catch a panic, name the
// case that caused it and carry on.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/diag"
	"github.com/jfetkotto/svparse/v2/internal/driver"
)

// A Job is what a worker does for one case.
type Job struct {
	// Files are analysed as "svparse check" does, then linted.
	Files      []string
	IncDirs    []string
	Defines    map[string]string
	Tops       []string
	SingleUnit bool
	Elaborate  bool
	// Grammar is a file of "//= name" cases to parse and dump instead.
	Grammar string
	// Root and Rel name one file of a corpus for the parser properties.
	Root, Rel   string
	ParseErrors bool // count what lexing and parsing report
	Tokens      bool // look for tokens dropped from the tree or skipped
}

// A Diag is one reported error. Line counts from 1.
type Diag struct {
	File                  string
	Line                  int
	Code, Clause, Message string
	Text                  string
}

// A Result is what a worker found.
type Result struct {
	Diags             []Diag // errors only: a warning rejects nothing
	BadSpans          []string
	ParseErrors       int
	Dropped, Accepted []string
	Tree              string
	Crash             string `json:",omitempty"`
}

// caseTimeout is what one case may take, race detector and all.
const caseTimeout = 2 * time.Minute

// maxInstances is the most instances and generate blocks a case may elaborate,
// a tenth of what svparse allows by default. Some cases in the slang suite
// are designed to run into the limit, and at a million they cost 2 GB each time
// they are elaborated (twice, with the lint pass), which a CI runner running
// several workers does not have. No suite has a legal design near this size.
const maxInstances = 100_000

func serve(in io.Reader, out io.Writer) {
	dec, enc := json.NewDecoder(in), json.NewEncoder(out)
	os.Stdout = os.Stderr // nothing else may write between the results
	for {
		var j Job
		if dec.Decode(&j) != nil {
			return
		}
		if enc.Encode(perform(&j)) != nil {
			return
		}
	}
}

func perform(j *Job) *Result {
	r := &Result{}
	if j.Grammar != "" {
		parseGrammar(j.Grammar, r)
		return r
	}
	if len(j.Files) > 0 {
		opts := driver.Options{Files: j.Files, IncludeDirs: j.IncDirs, Defines: j.Defines, Tops: j.Tops, SingleUnit: j.SingleUnit, Elaborate: j.Elaborate, MaxInstances: maxInstances}
		res, err := driver.Analyze(context.Background(), opts)
		if err != nil {
			r.Diags = []Diag{{File: j.Files[0], Message: err.Error(), Text: err.Error()}}
		} else {
			for _, d := range res.Diagnostics {
				if d.Severity == diag.Error {
					r.Diags = append(r.Diags, Diag{File: d.Range.File, Line: d.Range.Line + 1, Code: d.Code, Clause: d.Clause, Message: d.Message, Text: d.String()})
				}
			}
			for _, f := range res.Files {
				checkSpans(f.Decls, &r.BadSpans)
			}
			// Lint only so that the rules see this source too.
			opts.Lint = true
			driver.Analyze(context.Background(), opts)
		}
	}
	if j.ParseErrors {
		r.ParseErrors = countParseErrors(j.Root, j.Rel)
	}
	if j.Tokens {
		r.Dropped, r.Accepted = tokenInvariants(j.Root, j.Rel)
	}
	return r
}

// checkSpans requires every declaration to end at or after its start.
func checkSpans(decls []ast.Decl, bad *[]string) {
	for _, d := range decls {
		p := d.Pos()
		if p.EndLine < p.Line || (p.EndLine == p.Line && p.EndCharacter < p.Character) {
			*bad = append(*bad, strings.TrimPrefix(ast.Dump(d), "\n"))
		}
		switch n := d.(type) {
		case *ast.Container:
			checkSpans(n.Body, bad)
		case *ast.Class:
			checkSpans(n.Body, bad)
		case *ast.Package:
			checkSpans(n.Body, bad)
		}
	}
}

// runJobs performs the jobs on one worker per processor.
func runJobs(cases []*Case) []*Result {
	res := make([]*Result, len(cases))
	next := make(chan int)
	var wg sync.WaitGroup
	for range min(runtime.NumCPU(), len(cases)) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			var w *worker
			for i := range next {
				if w == nil {
					w = startWorker()
				}
				if res[i] = w.do(&cases[i].Job); res[i].Crash != "" {
					w.stop()
					w = nil
				}
			}
			if w != nil {
				w.stop()
			}
		}()
	}
	for i := range cases {
		next <- i
	}
	close(next)
	wg.Wait()
	return res
}

type worker struct {
	cmd    *exec.Cmd
	in     io.WriteCloser
	enc    *json.Encoder
	dec    *json.Decoder
	stderr *bytes.Buffer
	err    error
}

func startWorker() *worker {
	w := &worker{stderr: &bytes.Buffer{}}
	exe, err := os.Executable()
	if err != nil {
		w.err = err
		return w
	}
	w.cmd = exec.Command(exe, "worker")
	w.cmd.Stderr = w.stderr
	in, err1 := w.cmd.StdinPipe()
	out, err2 := w.cmd.StdoutPipe()
	if w.err = w.cmd.Start(); w.err == nil && err1 == nil && err2 == nil {
		w.in, w.enc, w.dec = in, json.NewEncoder(in), json.NewDecoder(out)
	}
	return w
}

func (w *worker) do(j *Job) *Result {
	if w.enc == nil {
		return &Result{Crash: "no worker: " + errString(w.err)}
	}
	timer := time.AfterFunc(caseTimeout, func() { w.cmd.Process.Kill() })
	defer timer.Stop()
	r := &Result{}
	err := w.enc.Encode(j)
	if err == nil {
		err = w.dec.Decode(r)
	}
	if err != nil {
		if !timer.Stop() {
			return &Result{Crash: "timed out after " + caseTimeout.String()}
		}
		w.cmd.Wait() // so that all it wrote to stderr is in
		trace := w.stderr.String()
		if len(trace) > 2000 {
			trace = trace[:2000]
		}
		return &Result{Crash: err.Error() + "\n" + trace}
	}
	return r
}

func (w *worker) stop() {
	if w.in != nil {
		w.in.Close()
		w.cmd.Wait()
	}
}

func errString(err error) string {
	if err == nil {
		return "no error"
	}
	return err.Error()
}
