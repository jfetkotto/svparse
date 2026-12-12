// Package lint runs style and correctness rules over an elaborated design and
// reports what they find as diag.Diagnostics.
//
// A rule is a function over the compiled and elaborated design that reports
// problems the language allows but a careful engineer would not write. Rules
// register themselves by name; the name is the diagnostic's code, so it is also
// what a configuration file turns off and what a suppression comment names:
//
//	logic x;  // svparse: disable=unused-signal
//
// The framework supplies the rest: configuration (severity per rule, files to
// skip), suppression comments, a stable order, and isolation of a failing rule
// from the others.
package lint

import (
	"context"
	"fmt"
	"runtime"
	"sort"
	"sync"
	"time"

	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/diag"
	"github.com/jfetkotto/svparse/v2/elab"
	"github.com/jfetkotto/svparse/v2/preprocessor"
	"github.com/jfetkotto/svparse/v2/sema"
)

// Rule is one lint check.
type Rule struct {
	// Name is the kebab-case code of its diagnostics.
	Name string
	// Doc is a one-line description.
	Doc string
	// Clause is the IEEE 1800-2023 clause its findings cite: the one that
	// states the rule, or, for a matter of style, the one that defines the
	// construct it is about.
	Clause string
	// Severity is the default severity; configuration can change it.
	Severity diag.Severity
	// Check inspects the design and reports through c.
	Check func(c *Context)
	// GroupExpansions makes the findings that one macro use produced into one,
	// the first, which counts the others. A macro that declares a bundle of
	// parameters or signals for every module to pick from would otherwise
	// give a finding at each use for every one a module leaves alone.
	GroupExpansions bool
}

var (
	mu    sync.Mutex
	rules = map[string]Rule{}
)

// Register adds a rule. It is meant to be called from a package's init, and
// panics on a malformed or duplicate rule, which is a programming error rather
// than bad input. The rule's name becomes a registered diagnostic code.
func Register(r Rule) {
	mu.Lock()
	defer mu.Unlock()
	if !diag.ValidCode(r.Name) {
		panic(fmt.Sprintf("lint: rule name %q is not kebab-case", r.Name))
	}
	if r.Doc == "" || r.Check == nil {
		panic(fmt.Sprintf("lint: rule %q needs a Doc and a Check", r.Name))
	}
	if _, dup := rules[r.Name]; dup {
		panic(fmt.Sprintf("lint: rule %q is registered twice", r.Name))
	}
	if _, taken := diag.Known[r.Name]; taken {
		panic(fmt.Sprintf("lint: rule name %q collides with an existing diagnostic code", r.Name))
	}
	rules[r.Name] = r
	diag.Known[r.Name] = r.Doc
}

// Rules returns the registered rules sorted by name.
func Rules() []Rule {
	mu.Lock()
	defer mu.Unlock()
	out := make([]Rule, 0, len(rules))
	for _, r := range rules {
		out = append(out, r)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

// Lookup returns the rule with the given name.
func Lookup(name string) (Rule, bool) {
	mu.Lock()
	defer mu.Unlock()
	r, ok := rules[name]
	return r, ok
}

// Input is what the rules look at.
type Input struct {
	// Comp is the compiled design (required).
	Comp *sema.Compilation
	// Design is its elaboration; nil if the caller did not elaborate. A rule
	// that needs the instance tree does nothing without it.
	Design *elab.Design
	// Comments are the comments of every source read, for suppression
	// directives (preprocessor.Options.KeepComments).
	Comments []preprocessor.Comment
	// Files, if not nil, limits the run to findings in the files whose path is
	// a key: an editor that has changed one file of a design of thousands
	// needs that file's findings, not everyone's. The rules still see the
	// whole design (an instance's parameters come from its parent), but skip
	// the work of looking for findings elsewhere, and any finding outside the
	// files is dropped. Findings in other files that the change affects are not
	// refreshed; a run without Files does that.
	Files map[string]bool
	// RuleTime, if set, is called for each rule that ran with its name and
	// how long it took, for finding where time goes, once all have run and
	// from Run's goroutine. A fact several rules share (such as Usage) is
	// worked out by the first rule that asks for it, and counts in that
	// rule's time. Rules run side by side (see modelOnly), so the times add
	// up to more than the run took.
	RuleTime func(rule string, took time.Duration)
}

// Context is what a rule's Check gets: the design, and the way to report.
type Context struct {
	Comp   *sema.Compilation
	Model  *sema.Model
	Design *elab.Design

	ctx   context.Context
	scope map[string]bool // Input.Files
	rule  *Rule
	out   *[]diag.Diagnostic
	sh    *shared
	lane  *lane // nil for a rule that only asks the Model
	// groups gathers, for a rule with GroupExpansions, the findings of each
	// macro use.
	groups map[ast.Position]*expansionGroup
}

// expansionGroup is the findings of one rule at one macro use.
type expansionGroup struct {
	first    int // index in out
	macro    string
	messages map[string]bool
}

// shared holds analyses several rules need, computed once per run. Rules run
// on several goroutines (see modelOnly and lanes), so what any rule may ask
// for has a lock each: usageMu, packageMu and checkedMu. The rest belongs to
// the rules of one lane, which run one after another on one goroutine.
type shared struct {
	in        Input
	usageMu   sync.Mutex
	packageMu sync.Mutex
	checkedMu sync.Mutex
	usage     *Usage
	widths    *widthFacts
	// conversions is a pointer so that none found is told from not yet looked.
	conversions *[]convFact
	// packageUsage is usage over every file, in what is elaborated.
	packageUsage *Usage
	// checked is checkedDefinitions, once worked out.
	checked     map[string]bool
	checkedDone bool
	// operands holds each operand rule's findings, once worked out, and off
	// the rules the configuration turns off, which are not worked out.
	operands map[string][]operandFinding
	off      map[string]bool
}

// lane is what the rules of one lane share: they run one after another on
// one goroutine, beside the other lanes. instances holds one sema.Instance
// per elaborated node, and defaults one for default parameter values: an
// Instance remembers what it was asked, so a body is bound once for all the
// lane's rules that look at it, as slang binds each expression once for all
// its analyses. Each binds under the lane's fork of the node's environment,
// which reads what elaboration worked out but writes only its own, so the
// lanes never share one (sema.EnvForks). They last as long as the run.
type lane struct {
	forks     *sema.EnvForks
	instances map[*elab.Node]*sema.Instance
	defaults  *sema.Instance
}

func newLane() *lane {
	return &lane{forks: sema.NewEnvForks(), instances: map[*elab.Node]*sema.Instance{}}
}

// lanes groups the rules that bind with the design's environments by what
// they share: the operand rules one walk, the conversion and width rules the
// assignments they bind, the case rules their walk, and the driver and latch
// rules little but their cost. A rule in neither this nor modelOnly (one
// registered from outside the package) runs once the others are done.
var lanes = [][]string{
	{"arith-op-mismatch", "bitwise-op-mismatch", "sign-compare", "sign-mixing"},
	{"implicit-conv", "packed-array-conv", "width-extension", "width-truncation"},
	{"case-type", "case-redundant-default"},
	{"overlapping-drivers", "latch-inferred"},
}

// instanceFor is the lane's Instance for n, which binds with n's parameter
// values.
func (c *Context) instanceFor(n *elab.Node) *sema.Instance {
	c.mustSpecialize()
	if in, ok := c.lane.instances[n]; ok {
		return in
	}
	in := c.Model.NewInstance(c.lane.forks.Env(n.Env))
	c.lane.instances[n] = in
	return in
}

// defaultInstance is the lane's Instance for default parameter values.
func (c *Context) defaultInstance() *sema.Instance {
	c.mustSpecialize()
	if c.lane.defaults == nil {
		c.lane.defaults = c.Model.NewInstance(nil)
	}
	return c.lane.defaults
}

// modelOnly names the rules that only ask the Model, whose answers may be
// read from several goroutines (sema/concurrent.go), and never bind with an
// elaborated node's environment, which may not: an Env, and an Instance, are
// for one goroutine. Each runs on a goroutine of its own beside the lanes, as
// slang's AnalysisManager runs its analyses on a pool of threads;
// mustSpecialize stops one that reaches for an environment.
var modelOnly = map[string]bool{
	"implicit-net": true, "unconnected-input": true, "unconnected-input-explicit": true,
	"unconnected-input-default": true, "unconnected-output": true,
	"unreachable-code": true, "shadowed-declaration": true,
	"blocking-in-sequential": true, "nonblocking-in-combinational": true,
	"case-no-default": true, "incomplete-sensitivity": true,
	"unused-signal": true, "undriven-signal": true, "unused-port": true,
	"undriven-port": true, "unused-parameter": true,
	"unused-def": true, "unused-typedef": true, "unused-package-parameter": true,
	"unused-wildcard-import": true,
}

// mustSpecialize panics if the running rule has no lane, as one of modelOnly
// has not: it would bind with an environment that another goroutine is using.
func (c *Context) mustSpecialize() {
	if c.lane == nil {
		name := ""
		if c.rule != nil {
			name = c.rule.Name
		}
		panic(fmt.Sprintf("rule %s is listed as asking only the Model, but binds with an elaborated node's environment", name))
	}
}

// Usage returns which signals, ports and parameters of the design are read and
// written (computed on first use).
func (c *Context) Usage() *Usage {
	c.sh.usageMu.Lock()
	defer c.sh.usageMu.Unlock()
	if c.sh.usage == nil {
		c.sh.usage = buildUsage(c.Comp, c.Model, c.Design, c.scope)
	}
	return c.sh.usage
}

// InScope reports whether findings in the file are wanted: always, unless the
// run was limited to some files (Input.Files).
func (c *Context) InScope(file string) bool {
	return c.scope == nil || file == "" || c.scope[file]
}

// Files returns the files of the compilation that the run covers.
func (c *Context) Files() []*ast.File {
	all := c.Comp.Files()
	if c.scope == nil {
		return all
	}
	out := all[:0:0]
	for _, f := range all {
		if c.scope[f.Path] {
			out = append(out, f)
		}
	}
	return out
}

// bodyWanted reports whether the body of an elaborated node, the source of the
// findings a rule makes about its contents, is in a covered file.
func (c *Context) bodyWanted(n *elab.Node) bool {
	if c.scope == nil {
		return true
	}
	if _, ok := n.Decl.(*ast.GenerateBlock); ok {
		return c.InScope(n.Decl.Pos().File)
	}
	if n.Def != nil && n.Def.Decl != nil {
		return c.InScope(n.Def.Decl.Pos().File)
	}
	return true
}

// siteWanted reports whether the place an elaborated node is written, its
// instantiation, is in a covered file: where findings about how it is
// connected go.
func (c *Context) siteWanted(n *elab.Node) bool {
	if c.scope == nil || n.Decl == nil {
		return true
	}
	return c.InScope(n.Decl.Pos().File)
}

// Cancelled reports whether the run was cancelled; a long rule should stop.
func (c *Context) Cancelled() bool { return c.ctx != nil && c.ctx.Err() != nil }

// Report records a finding at the given place.
func (c *Context) Report(at ast.Position, format string, args ...any) {
	c.ReportRelated(at, nil, format, args...)
}

// ReportRelated records a finding with other places that explain it.
//
// A finding in the body of a macro is reported where the macro was used,
// following nested uses out to the source as written, with the place in each
// body as related information: as slang does, so that each use is told apart
// and the finding is where the code that has it was written (LRM 22.5.1).
func (c *Context) ReportRelated(at ast.Position, related []diag.Related, format string, args ...any) {
	var macro string
	if at.Expansion != nil {
		macro = at.Expansion.Macro
		related = append(expandedFrom(at), related...)
		at = at.Outermost()
	}
	if !c.InScope(at.File) {
		return
	}
	message := fmt.Sprintf(format, args...)
	if macro != "" && c.rule.GroupExpansions {
		if g := c.groups[at]; g != nil {
			g.messages[message] = true
			return
		}
		if c.groups == nil {
			c.groups = map[ast.Position]*expansionGroup{}
		}
		c.groups[at] = &expansionGroup{first: len(*c.out), macro: macro, messages: map[string]bool{message: true}}
	}
	*c.out = append(*c.out, diag.Diagnostic{
		Code:     c.rule.Name,
		Severity: c.rule.Severity,
		Range:    at,
		Message:  message,
		Related:  related,
		Clause:   c.rule.Clause,
	})
}

// closeGroups counts in each grouped finding the others of its macro use.
func (c *Context) closeGroups() {
	for _, g := range c.groups {
		if n := len(g.messages) - 1; n > 0 {
			d := &(*c.out)[g.first]
			d.Message += fmt.Sprintf(" (and %d more from this use of `%s)", n, g.macro)
		}
	}
}

// expandedFrom is, for a position in a macro body, the place in each body
// from the innermost out, each naming the macro it is in.
func expandedFrom(at ast.Position) []diag.Related {
	var out []diag.Related
	for n := 0; at.Expansion != nil && n < 64; n++ {
		e := at.Expansion
		at.Expansion = nil
		out = append(out, diag.Related{Range: at, Message: "expanded from macro `" + e.Macro})
		at = e.Use
	}
	return out
}

// Run applies the enabled rules to the design and returns their findings,
// filtered by cfg and by suppression comments, sorted by position. A rule that
// panics is reported as an internal-error diagnostic and does not stop the
// others. If ctx is cancelled the findings so far are returned.
func Run(ctx context.Context, in Input, cfg Config) []diag.Diagnostic {
	if in.Comp == nil {
		return nil
	}
	sup := ParseSuppressions(in.Comments)
	ignore := cfg.ignoreMatcher()
	model := in.Comp.Model()

	sh := &shared{in: in, off: map[string]bool{}}
	all := Rules()
	type result struct {
		ran   bool
		found []diag.Diagnostic
		took  time.Duration
	}
	results := make([]result, len(all))
	run := func(i int, ln *lane) {
		if ctx != nil && ctx.Err() != nil {
			return
		}
		r := all[i]
		var found []diag.Diagnostic
		c := &Context{Comp: in.Comp, Model: model, Design: in.Design, ctx: ctx, scope: in.Files, rule: &r, out: &found, sh: sh, lane: ln}
		start := time.Now()
		runRule(&r, c, &found)
		c.closeGroups()
		results[i] = result{true, found, time.Since(start)}
	}
	// Each lane is a task, its rules run in order; each rule that only asks
	// the Model is a task of its own; the rest run once those are done.
	laneOf := map[string]int{}
	for l, names := range lanes {
		for _, name := range names {
			laneOf[name] = l
		}
	}
	inLane := make([][]int, len(lanes))
	var models, rest []int
	for i, r := range all {
		level, off := cfg.level(r)
		if off {
			sh.off[r.Name] = true
			continue
		}
		all[i].Severity = level
		if l, ok := laneOf[r.Name]; ok {
			inLane[l] = append(inLane[l], i)
		} else if modelOnly[r.Name] {
			models = append(models, i)
		} else {
			rest = append(rest, i)
		}
	}
	var tasks []func()
	for _, rules := range inLane {
		if len(rules) > 0 {
			tasks = append(tasks, func() {
				ln := newLane()
				for _, i := range rules {
					run(i, ln)
				}
			})
		}
	}
	for _, i := range models {
		tasks = append(tasks, func() { run(i, nil) })
	}
	runTasks(tasks)
	if len(rest) > 0 {
		ln := newLane()
		for _, i := range rest {
			run(i, ln)
		}
	}

	var set diag.Set
	for i, res := range results {
		if !res.ran {
			continue
		}
		if in.RuleTime != nil {
			in.RuleTime(all[i].Name, res.took)
		}
		for _, d := range res.found {
			if ignore(d.Range.File) || sup.Suppressed(d.Code, d.Range.File, d.Range.Line) {
				continue
			}
			set.Add(d)
		}
	}
	return set.Sorted()
}

// runTasks runs tasks on up to GOMAXPROCS goroutines, the first first, and
// returns when all are done.
func runTasks(tasks []func()) {
	workers := min(runtime.GOMAXPROCS(0), len(tasks))
	if workers <= 1 {
		for _, t := range tasks {
			t()
		}
		return
	}
	next := make(chan func())
	var wg sync.WaitGroup
	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for t := range next {
				t()
			}
		}()
	}
	for _, t := range tasks {
		next <- t
	}
	close(next)
	wg.Wait()
}

// runRule runs one rule, turning a panic into a diagnostic.
func runRule(r *Rule, c *Context, found *[]diag.Diagnostic) {
	defer func() {
		if p := recover(); p != nil {
			*found = append(*found, diag.Diagnostic{
				Code:     diag.CodeInternalError,
				Severity: diag.Error,
				Message:  fmt.Sprintf("lint rule %q failed: %v", r.Name, p),
			})
		}
	}()
	r.Check(c)
}
