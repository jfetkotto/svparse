// Package driver runs the whole front end on files from disk: preprocess,
// parse, semantic checks, elaboration and (optionally) lint. It is what the
// svparse command does, kept apart from the command's flags and output so it
// can be tested and reused.
package driver

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"time"

	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/diag"
	"github.com/jfetkotto/svparse/v2/elab"
	"github.com/jfetkotto/svparse/v2/lint"
	"github.com/jfetkotto/svparse/v2/parser"
	"github.com/jfetkotto/svparse/v2/preprocessor"
	"github.com/jfetkotto/svparse/v2/sema"
)

// Options say what to analyse and how.
type Options struct {
	// Files are the source files, in compilation order.
	Files []string
	// IncludeDirs are searched, after the including file's own directory, for
	// `include files.
	IncludeDirs []string
	// Defines are the -D macros.
	Defines map[string]string
	// lexed shares the lexing of included files between the files of one run.
	lexed *preprocessor.LexCache
	// Tops names the modules to elaborate; empty means every uninstantiated one.
	Tops []string
	// DefaultNettype is elab.Options.DefaultNettype.
	DefaultNettype string
	// KeepUnresolved is elab.Options.KeepUnresolved.
	KeepUnresolved bool
	// SingleUnit makes the files one compilation unit (-mfcu, LRM 3.12.1):
	// they share one $unit scope, and macros defined in one file are defined
	// in the files after it.
	SingleUnit bool
	// MaxInstances is elab.Options.MaxInstances: 0 keeps its default, a
	// million. A caller that analyses many sources, such as the compliance
	// runner, lowers it so that one runaway design costs hundreds of
	// megabytes, not two gigabytes.
	MaxInstances int
	// Elaborate runs elaboration (needed by lint and by the elab command).
	Elaborate bool
	// Lint runs the lint rules with LintConfig; it implies Elaborate.
	Lint       bool
	LintConfig lint.Config
	// Stage, if set, is called as each stage of Analyze finishes with its name
	// and how long it took (parse, compile, statements, names, elaborate,
	// lint). It is for finding where time goes and does not change the result.
	// Statements, names and elaborate run at the same time, so each reports
	// its own time and they overlap. Stage is called from Analyze's goroutine.
	Stage func(name string, took time.Duration)
	// RuleTime, if set, is called with each lint rule's own time, within the
	// lint stage (see lint.Input.RuleTime).
	RuleTime func(rule string, took time.Duration)
}

// Result is everything one analysis produced.
type Result struct {
	// Files are the parsed files, in Options.Files order.
	Files []*ast.File
	// Comp is the compilation of the files.
	Comp *sema.Compilation
	// Design is the elaboration, or nil if neither Elaborate nor Lint was set.
	Design *elab.Design
	// Comments are all comments read, for suppression directives.
	Comments []preprocessor.Comment
	// Diagnostics are every finding of every stage, sorted and de-duplicated.
	Diagnostics []diag.Diagnostic
}

// HasErrors reports whether any diagnostic is an error.
func (r *Result) HasErrors() bool {
	for _, d := range r.Diagnostics {
		if d.Severity == diag.Error {
			return true
		}
	}
	return false
}

// Analyze reads and analyses the files. It returns an error only if a file
// cannot be read; problems in the source are diagnostics in the Result.
func Analyze(ctx context.Context, opts Options) (*Result, error) {
	res := &Result{}
	var set diag.Set
	lastStage := time.Now()
	stage := func(name string) {
		if opts.Stage != nil {
			now := time.Now()
			opts.Stage(name, now.Sub(lastStage))
			lastStage = now
		}
	}
	res.Comp = sema.NewCompilation(sema.Options{SingleUnit: opts.SingleUnit})

	// Unless they make one compilation unit, each file is read, preprocessed
	// and parsed on its own (macros do not carry from one file to the next),
	// so the files are handled by a pool of workers. The results are taken in
	// the order the files were given, which is the order the compilation sees
	// them in.
	parsed := parseFiles(opts)
	stage("parse")
	for i, p := range parsed {
		if p.err != nil {
			return nil, p.err
		}
		set.AddAll(p.diags)
		res.Comments = append(res.Comments, p.comments...)
		res.Files = append(res.Files, p.file)
		res.Comp.AddFile(p.file)
		parsed[i] = parsedFile{} // let the rest of the file's data go
	}

	set.AddAll(res.Comp.Diagnostics())
	model := res.Comp.Model()
	set.AddAll(model.Diagnostics())
	stage("compile")

	// The statement and name checks and elaboration only read the model,
	// which is safe from several goroutines once Model has returned
	// (sema/concurrent.go), so they run at once. Each finds what it reports
	// itself, except that elaboration checks the upward names the other two
	// bind, so it waits for them before that check (elab.Options.Bound).
	type finished struct {
		name string
		ds   []diag.Diagnostic
		took time.Duration
	}
	checks := []struct {
		name string
		run  func() []diag.Diagnostic
	}{
		{"statements", model.CheckStatements},
		{"names", model.CheckNames},
	}
	bound := make(chan struct{})
	var binding sync.WaitGroup
	binding.Add(len(checks))
	go func() {
		binding.Wait()
		close(bound)
	}()
	binders := len(checks)
	if opts.Elaborate || opts.Lint {
		checks = append(checks, struct {
			name string
			run  func() []diag.Diagnostic
		}{"elaborate", func() []diag.Diagnostic {
			design, ds := elab.Elaborate(ctx, res.Comp, elab.Options{Tops: opts.Tops, MaxInstances: opts.MaxInstances, DefaultNettype: opts.DefaultNettype, KeepUnresolved: opts.KeepUnresolved, CheckAssignments: true, Bound: bound})
			res.Design = design
			return ds
		}})
	}
	done := make([]finished, len(checks))
	var wg sync.WaitGroup
	for i, ch := range checks {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if i < binders {
				defer binding.Done()
			}
			start := time.Now()
			ds := ch.run()
			done[i] = finished{ch.name, ds, time.Since(start)}
		}()
	}
	wg.Wait()
	for _, f := range done {
		set.AddAll(f.ds)
		if opts.Stage != nil {
			opts.Stage(f.name, f.took)
		}
	}
	lastStage = time.Now()
	if opts.Lint {
		set.AddAll(lint.Run(ctx, lint.Input{Comp: res.Comp, Design: res.Design, Comments: res.Comments, RuleTime: opts.RuleTime}, opts.LintConfig))
		stage("lint")
	}
	res.Diagnostics = set.Sorted()
	return res, nil
}

// includeResolver finds `include files on disk: next to the including file,
// then in each include directory.
type includeResolver struct{ dirs []string }

func (r includeResolver) Resolve(includedPath, fromFile string) (text, resolvedPath string, err error) {
	candidates := []string{filepath.Join(filepath.Dir(fromFile), includedPath)}
	if filepath.IsAbs(includedPath) {
		candidates = []string{includedPath}
	}
	for _, d := range r.dirs {
		candidates = append(candidates, filepath.Join(d, includedPath))
	}
	var first error
	for _, c := range candidates {
		data, err := os.ReadFile(c)
		if err == nil {
			return string(data), filepath.Clean(c), nil
		}
		if first == nil {
			first = err
		}
	}
	if first == nil {
		first = fmt.Errorf("no candidates for %q", includedPath)
	}
	return "", "", first
}

// parsedFile is what handling one source file produces.
type parsedFile struct {
	file     *ast.File
	diags    []diag.Diagnostic
	comments []preprocessor.Comment
	err      error
}

// parseFiles reads, preprocesses and parses opts.Files in parallel, returning
// one result per file in the same order.
func parseFiles(opts Options) []parsedFile {
	opts.lexed = &preprocessor.LexCache{}
	out := make([]parsedFile, len(opts.Files))
	workers := min(runtime.GOMAXPROCS(0), len(opts.Files))
	if opts.SingleUnit {
		// Preprocessed in order, each file starting from the macros the one
		// before left (LRM 3.12.1); each is parsed on a goroutine of its own
		// meanwhile, as parsing needs only the file's tokens.
		var macros *preprocessor.Macros
		var wg sync.WaitGroup
		slots := make(chan struct{}, max(workers-1, 1))
		for i, path := range opts.Files {
			var pre *preprocessor.Result
			pre, macros, out[i].err = preprocessFile(opts, path, macros)
			if out[i].err != nil {
				break
			}
			wg.Add(1)
			slots <- struct{}{}
			go func() {
				defer wg.Done()
				out[i] = parsePreprocessed(path, pre)
				<-slots
			}()
		}
		wg.Wait()
		return out
	}
	var wg sync.WaitGroup
	next := make(chan int)
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range next {
				out[i], _ = parseFile(opts, opts.Files[i], nil)
			}
		}()
	}
	for i := range opts.Files {
		next <- i
	}
	close(next)
	wg.Wait()
	return out
}

// parseFile handles one file, starting from macros (nil for a file that starts
// a compilation unit), and returns the macros in force at its end.
func parseFile(opts Options, path string, macros *preprocessor.Macros) (parsedFile, *preprocessor.Macros) {
	pre, macros, err := preprocessFile(opts, path, macros)
	if err != nil {
		return parsedFile{err: err}, macros
	}
	return parsePreprocessed(path, pre), macros
}

// preprocessFile reads and preprocesses one file, starting from macros, and
// returns the result and the macros in force at its end.
func preprocessFile(opts Options, path string, macros *preprocessor.Macros) (*preprocessor.Result, *preprocessor.Macros, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, macros, err
	}
	pre := preprocessor.PreprocessDetailed(path, string(data),
		includeResolver{dirs: opts.IncludeDirs},
		preprocessor.Options{InitialMacros: opts.Defines, Macros: macros, KeepComments: true, Lexed: opts.lexed})
	return &pre, pre.Macros, nil
}

// parsePreprocessed parses what preprocessFile made of path.
func parsePreprocessed(path string, pre *preprocessor.Result) parsedFile {
	file, perrs := parser.Parse(path, pre.Tokens)
	var set diag.Set
	set.AddAll(diag.FromPreprocessor(pre.Errors))
	set.AddAll(diag.FromParser(perrs))
	return parsedFile{file: file, diags: set.Sorted(), comments: pre.Comments}
}
