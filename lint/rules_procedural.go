package lint

import (
	"sort"

	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/diag"
	"github.com/jfetkotto/svparse/v2/elab"
	"github.com/jfetkotto/svparse/v2/internal/ident"
	"github.com/jfetkotto/svparse/v2/sema"
	"github.com/jfetkotto/svparse/v2/svint"
)

func init() {
	Register(Rule{
		Name:     "blocking-in-sequential",
		Clause:   "9.2.2.4, 10.4",
		Doc:      "a blocking assignment to a signal in a clocked always block: use <= so all flip-flops update together",
		Severity: diag.Warning,
		Check:    checkBlockingInSequential,
	})
	Register(Rule{
		Name:     "nonblocking-in-combinational",
		Clause:   "9.2.2.2, 10.4",
		Doc:      "a nonblocking assignment in always_comb or always @*: use = so the block settles in order",
		Severity: diag.Warning,
		Check:    checkNonblockingInCombinational,
	})
	Register(Rule{
		Name:     "case-no-default",
		Clause:   "12.5",
		Doc:      "a case statement with no default item and no unique or priority qualifier leaves some values unhandled",
		Severity: diag.Warning,
		Check:    checkCaseDefault,
	})
	Register(Rule{
		Name:     "latch-inferred",
		Clause:   "9.2.2.2, 9.2.2.3",
		Doc:      "a signal is not assigned on every path of a combinational block, so synthesis infers a latch",
		Severity: diag.Warning,
		Check:    checkLatches,
	})
	Register(Rule{
		Name:     "incomplete-sensitivity",
		Clause:   "9.4.2",
		Doc:      "a signal read by an always @(list) block is missing from its sensitivity list, so simulation and synthesis disagree",
		Severity: diag.Warning,
		Check:    checkSensitivity,
	})
}

// assignments calls f for every assignment inside a statement whose target is
// state of the module: targets that are only block locals or loop variables
// are skipped.
func assignments(body ast.Stmt, f func(a *ast.Assign, root string)) {
	locals := localNames(body)
	ast.Inspect(body, func(n ast.Node) bool {
		a, ok := n.(*ast.Assign)
		if !ok {
			return true
		}
		for _, root := range lvalueRoots(a.LHS) {
			if !locals[ident.Canon(root)] {
				f(a, root)
				break // one report per assignment
			}
		}
		return true
	})
}

func checkBlockingInSequential(c *Context) {
	eachProcess(c, func(p *process) {
		if p.kind != procSequential {
			return
		}
		assignments(p.body, func(a *ast.Assign, root string) {
			if !a.Nonblocking() {
				c.Report(a.Pos(), "blocking assignment to %q in a clocked block; use <=", root)
			}
		})
	})
}

func checkNonblockingInCombinational(c *Context) {
	eachProcess(c, func(p *process) {
		if p.kind != procCombinational {
			return
		}
		assignments(p.body, func(a *ast.Assign, root string) {
			if a.Nonblocking() {
				c.Report(a.Pos(), "nonblocking assignment to %q in a combinational block; use =", root)
			}
		})
	})
}

func checkCaseDefault(c *Context) {
	for _, f := range c.Files() {
		ast.Inspect(f, func(n ast.Node) bool {
			cs, ok := n.(*ast.Case)
			if !ok || cs.Qualifier != "" {
				return true
			}
			for i := range cs.Items {
				if cs.Items[i].Default {
					return true
				}
			}
			c.Report(cs.Pos(), "%s statement has no default item", caseKeyword(cs))
			return true
		})
	}
}

func caseKeyword(cs *ast.Case) string {
	if cs.Kind == "" {
		return "case"
	}
	return cs.Kind
}

// flow is what a statement assigns: the signals it assigns on every path, and
// those it assigns on some path (with where first). Both are keyed by
// canonical name, so "\\q " and q are one signal (LRM 5.6.1).
type flow struct {
	definite map[string]bool
	possible map[string]site
}

// site is where a signal is first assigned, and its name as written there.
type site struct {
	at   ast.Position
	name string
}

func newFlow() flow { return flow{definite: map[string]bool{}, possible: map[string]site{}} }

func (f flow) addPossible(name string, at ast.Position) {
	if _, ok := f.possible[ident.Canon(name)]; !ok {
		f.possible[ident.Canon(name)] = site{at, name}
	}
}

// addDefinite notes that name is assigned on every path.
func (f flow) addDefinite(name string) { f.definite[ident.Canon(name)] = true }

// seq appends the flow of a statement run after f.
func (f flow) seq(g flow) {
	for k := range g.definite {
		f.definite[k] = true
	}
	for _, at := range g.possible {
		f.addPossible(at.name, at.at)
	}
}

// branch joins alternative flows: assigned on every path only if every branch
// assigns it.
func branch(alts []flow) flow {
	out := newFlow()
	if len(alts) == 0 {
		return out
	}
	for k := range alts[0].definite {
		all := true
		for _, a := range alts[1:] {
			if !a.definite[k] {
				all = false
			}
		}
		if all {
			out.definite[k] = true
		}
	}
	for _, a := range alts {
		for _, at := range a.possible {
			out.addPossible(at.name, at.at)
		}
	}
	return out
}

// onlyPossible keeps what a flow assigns on some path but claims nothing about
// every path.
func onlyPossible(f flow) flow {
	out := newFlow()
	out.possible = f.possible
	return out
}

// assignedBy computes the flow of a statement. It works per signal, not per
// bit: a part-select write counts as assigning the signal, so a loop that fills
// a vector bit by bit is not reported. A "for" body is assumed to run; "while"
// and "forever" bodies are not; a case with no default assigns on every path
// only if it is unique or priority.
func assignedBy(s ast.Stmt) flow { return folder{}.assigned(s) }

// folder evaluates conditions for assigned: with an Instance, a condition that
// the instance's parameters make constant decides which branch runs, so a
// branch that cannot run assigns nothing and does not make the others partial
// (slang's flow analysis does the same). Without one, every branch may run.
type folder struct {
	inst  *sema.Instance
	scope *sema.Scope
}

// value evaluates e as a constant of the instance, or fails.
func (f folder) value(e ast.Expr) (sema.Const, bool) {
	if f.inst == nil || e == nil {
		return sema.Const{}, false
	}
	be, ds := f.inst.Query(f.scope, e)
	if len(ds) != 0 {
		return sema.Const{}, false
	}
	c, ds := f.inst.EvalBound(be)
	if len(ds) != 0 || c.Kind != sema.ConstInt || !c.Int.IsKnown() {
		return sema.Const{}, false
	}
	return c, true
}

// truth is the value of an if condition (LRM 12.4): known, and true when any
// bit is 1. A logical operator is known when one side decides it whatever the
// other is (LRM 11.4.7): "run && CVA6Cfg.RVH" is false when RVH is 0, as slang's
// flow analysis takes it.
func (f folder) truth(e ast.Expr) (value, known bool) {
	switch e := e.(type) {
	case *ast.Paren:
		return f.truth(e.X)
	case *ast.Unary:
		if e.Op == "!" {
			v, known := f.truth(e.X)
			return !v, known
		}
	case *ast.Binary:
		if e.Op == "&&" || e.Op == "||" {
			decides := e.Op == "||" // the value of a side that decides the result
			x, xk := f.truth(e.X)
			y, yk := f.truth(e.Y)
			switch {
			case xk && x == decides, yk && y == decides:
				return decides, true
			case xk && yk:
				return !decides, true
			}
			return false, false
		}
	}
	c, ok := f.value(e)
	if !ok {
		return false, false
	}
	return c.Int.OnesCount() > 0, true
}

// caseItem returns the index of the item of a plain case statement that a
// constant selector picks (LRM 12.5: the first whose expression equals it, else
// the default), or ok false when the selector or an item before the match is
// not a constant. -1 means no item and no default.
func (f folder) caseItem(cs *ast.Case) (int, bool) {
	if caseKeyword(cs) != "case" || cs.Inside || cs.Matches {
		return 0, false // wildcards, ranges and patterns are not compared here
	}
	if _, ok := f.value(cs.Subject); !ok {
		return 0, false
	}
	def := -1
	var exprs []ast.Expr
	var items []int // the one each is in
	for i := range cs.Items {
		if cs.Items[i].Default {
			def = i
			continue
		}
		for _, e := range cs.Items[i].Exprs {
			if len(exprs) == 0 {
				if _, ok := f.value(e); !ok {
					return 0, false // as in "case (1'b1)", known without binding the rest
				}
			}
			exprs, items = append(exprs, e), append(items, i)
		}
	}
	i, ok := f.inst.QueryCase(f.scope, cs.Subject, exprs)
	switch {
	case !ok:
		return 0, false
	case i >= 0:
		return items[i], true
	}
	return def, true
}

// complete reports whether the items of a case statement with no default name
// every value of its selector (LRM 12.5): "case (sel)" over a 2-bit sel with
// items 0 to 3 assigns on every path. In a casez item a z or ? bit matches
// either value, and in a casex item an x bit does too (LRM 12.5.1), so
// "casez (sel) 2'b1?: ... 2'b0?: ..." is complete as well. Only selectors of
// up to 16 bits whose items are all constants are counted.
func (f folder) complete(cs *ast.Case) bool {
	kw := caseKeyword(cs)
	if f.inst == nil || kw != "case" && kw != "casez" && kw != "casex" || cs.Inside || cs.Matches {
		return false
	}
	be, ds := f.inst.Query(f.scope, cs.Subject)
	if len(ds) != 0 {
		return false
	}
	w, ok := sema.Bits(be.Type())
	if !ok || w <= 0 || w > 16 {
		return false
	}
	seen := make([]bool, 1<<w)
	left, budget := 1<<w, 1<<20
	for i := range cs.Items {
		for _, e := range cs.Items[i].Exprs {
			v, care, hits, ok := f.wildcard(e, kw, w)
			if !ok {
				return false
			}
			if !hits {
				continue
			}
			// Every value the item matches: v with each subset of the
			// don't-care bits set.
			free := (1<<w - 1) &^ care
			for sub := free; ; sub = (sub - 1) & free {
				if budget--; budget < 0 {
					return false
				}
				if m := v | sub; !seen[m] {
					seen[m] = true
					left--
				}
				if sub == 0 {
					break
				}
			}
		}
	}
	return left == 0
}

// wildcard evaluates case item e for a w-bit selector: its value, and a mask of
// the bits it compares, the others matching anything (see complete). hits is
// false when the item matches no value of the selector, as one with a 1 above
// the selector's width. It fails (ok false) for an item that is not a
// constant, or that has a bit no selector bit can match (an x in a casez
// item, an x or z in a plain case one), and the case is then not complete.
func (f folder) wildcard(e ast.Expr, kw string, w int) (v, care int, hits, ok bool) {
	if f.inst == nil || e == nil {
		return 0, 0, false, false
	}
	be, ds := f.inst.Query(f.scope, e)
	if len(ds) != 0 {
		return 0, 0, false, false
	}
	c, ds := f.inst.EvalBound(be)
	if len(ds) != 0 || c.Kind != sema.ConstInt {
		return 0, 0, false, false
	}
	n := c.Int.Width()
	if n <= 0 {
		return 0, 0, false, false
	}
	dontCare := func(b svint.Bit) bool {
		return kw == "casez" && b == svint.BitZ || kw == "casex" && (b == svint.BitZ || b == svint.BitX)
	}
	for i := 0; i < w; i++ {
		b := svint.Bit0
		switch {
		case i < n:
			b = c.Int.Bit(i)
		case dontCare(c.Int.Bit(n - 1)):
			b = c.Int.Bit(n - 1) // a z or x at the top extends (LRM 5.7.1)
		}
		switch {
		case dontCare(b):
		case b == svint.Bit1:
			v |= 1 << i
			care |= 1 << i
		case b == svint.Bit0:
			care |= 1 << i
		default:
			return 0, 0, false, false
		}
	}
	// Bits above the selector's width must be 0 to match at all.
	for i := w; i < n; i++ {
		if b := c.Int.Bit(i); b != svint.Bit0 && !dontCare(b) {
			return 0, 0, false, true
		}
	}
	return v, care, true, true
}

func (f folder) assigned(s ast.Stmt) flow {
	out := newFlow()
	switch s := s.(type) {
	case *ast.Block:
		for _, st := range s.Stmts {
			out.seq(f.assigned(st))
		}
	case *ast.Labeled:
		return f.assigned(s.Body)
	case *ast.TimedStmt:
		return f.assigned(s.Body)
	case *ast.Assign:
		for _, root := range lvalueRoots(s.LHS) {
			out.addDefinite(root)
			out.addPossible(root, s.Pos())
		}
	case *ast.ProcAssign:
		for _, root := range lvalueRoots(s.LHS) {
			out.addDefinite(root)
			out.addPossible(root, s.Pos())
		}
	case *ast.If:
		if v, known := f.truth(s.Cond); known {
			switch {
			case v:
				return f.assigned(s.Then)
			case s.Else != nil:
				return f.assigned(s.Else)
			}
			return out
		}
		then := f.assigned(s.Then)
		els := newFlow()
		if s.Else != nil {
			els = f.assigned(s.Else)
		}
		return branch([]flow{then, els})
	case *ast.Case:
		if i, ok := f.caseItem(s); ok {
			if i < 0 {
				return out
			}
			return f.assigned(s.Items[i].Body)
		}
		var alts []flow
		hasDefault := false
		for i := range s.Items {
			if s.Items[i].Default {
				hasDefault = true
			}
			alts = append(alts, f.assigned(s.Items[i].Body))
		}
		if !hasDefault && s.Qualifier == "" && !f.complete(s) {
			alts = append(alts, newFlow()) // the values no item matches
		}
		return branch(alts)
	case *ast.For:
		return f.assigned(s.Body)
	case *ast.Foreach:
		return f.assigned(s.Body)
	case *ast.Repeat:
		return f.assigned(s.Body)
	case *ast.DoWhile:
		return f.assigned(s.Body)
	case *ast.While:
		return onlyPossible(f.assigned(s.Body))
	case *ast.Forever:
		return onlyPossible(f.assigned(s.Body))
	}
	return out
}

// checkLatches reports the signals a combinational block leaves unassigned on
// some path (LRM 9.2.2.2.1, 9.2.2.4). A block of the elaborated design is
// analysed once per specialization, with conditions its parameters make
// constant folded (cva6 assigns under "if (CVA6Cfg.RVB)"), and a signal is
// reported if any specialization leaves it partial. A block no instance reached
// (a module never instantiated, a generate branch not taken) is still checked,
// with the default parameter values, since svparse lints every definition.
func checkLatches(c *Context) {
	type finding struct {
		at   ast.Position
		name string
	}
	seen := map[finding]bool{}
	latches := func(p *process, f folder) {
		if p.kind != procCombinational {
			return
		}
		locals := localNames(p.body)
		fl := f.assigned(p.body)
		var names []string
		for k := range fl.possible {
			if !fl.definite[k] && !locals[k] {
				names = append(names, k)
			}
		}
		sort.Strings(names)
		for _, k := range names {
			at, name := fl.possible[k].at, fl.possible[k].name
			if seen[finding{at, name}] {
				continue
			}
			seen[finding{at, name}] = true
			c.Report(at, "%q is not assigned on every path of this combinational block; a latch is inferred", name)
		}
	}
	elaborated := map[*ast.Always]bool{}
	c.eachSpecialization(func(_ *elab.Node, nodes []specNode) {
		for _, n := range nodes {
			for _, d := range n.body {
				ast.Inspect(d, func(x ast.Node) bool {
					switch x := x.(type) {
					case *ast.GenerateIf, *ast.GenerateFor, *ast.GenerateCase, *ast.GenerateBlock:
						return false // elaborated as nodes of their own
					case *ast.Always:
						elaborated[x] = true
						latches(classify(x, n.node.Scope), folder{n.inst, n.node.Scope})
						return false
					}
					return true
				})
			}
		}
	})
	defaults := c.defaultInstance()
	eachProcess(c, func(p *process) {
		if !elaborated[p.node] {
			latches(p, folder{defaults, p.scope})
		}
	})
}

func checkSensitivity(c *Context) {
	eachProcess(c, func(p *process) {
		if p.kind != procCombinational || !p.explicitList {
			return
		}
		listed := map[string]bool{}
		for _, ev := range p.control.Events {
			ast.Inspect(ev.X, func(n ast.Node) bool {
				if id, ok := n.(*ast.Ident); ok {
					listed[ident.Canon(id.Name)] = true
				}
				return true
			})
		}
		locals := localNames(p.body)
		written := map[string]bool{}
		assignedAny := assignedBy(p.body)
		for k := range assignedAny.possible {
			written[k] = true
		}
		missing := map[string]bool{}
		for _, name := range readNames(p.body) {
			k := ident.Canon(name)
			if listed[k] || locals[k] || written[k] || missing[k] {
				continue
			}
			if res := p.scope.Lookup(name); res.Symbol == nil || !isSignal(res.Symbol.Kind) {
				continue // a parameter, enum constant, function, ...
			}
			missing[k] = true
			c.Report(p.node.Pos(), "%q is read but is not in the sensitivity list", name)
		}
	})
}

func isSignal(k sema.SymKind) bool {
	return k == sema.SymVariable || k == sema.SymNet || k == sema.SymPort
}

// readNames lists the identifiers a statement reads, in source order,
// excluding the bare targets of assignments (their index expressions are reads).
func readNames(body ast.Stmt) []string {
	var out []string
	var reads func(e ast.Expr)
	var target func(e ast.Expr)
	reads = func(e ast.Expr) {
		ast.Inspect(e, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.Ident:
				out = append(out, n.Name)
			case *ast.MemberSelect:
				reads(n.X)
				return false
			}
			return true
		})
	}
	target = func(e ast.Expr) {
		switch e := e.(type) {
		case *ast.Paren:
			target(e.X)
		case *ast.Index:
			target(e.X)
			reads(e.Index)
		case *ast.RangeSelect:
			target(e.X)
			reads(e.Left)
			reads(e.Right)
		case *ast.MemberSelect:
			target(e.X)
		case *ast.Concat:
			for _, el := range e.Elems {
				target(el)
			}
		}
	}
	ast.Inspect(body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.Assign:
			target(n.LHS)
			reads(n.RHS)
			return false
		case *ast.ProcAssign:
			target(n.LHS)
			if n.RHS != nil {
				reads(n.RHS)
			}
			return false
		case *ast.Ident:
			out = append(out, n.Name)
		}
		return true
	})
	return out
}
