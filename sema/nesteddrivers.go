package sema

import (
	"slices"

	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/diag"
)

// NestedDrivers judges what the driver rules of CheckStatements leave open: a
// variable that a nested module, interface or program writes from inside, when
// the source does not say that the element has an instance (LRM 23.4), as when a
// generate construct decides on it (LRM 27.4, 27.5). What it writes is a driver
// (LRM 6.5) if there is one, which elaboration knows. So is an output port of a
// nested element, wherever its instance is.
//
// It is made for one elaboration, and is not safe for concurrent use.
type NestedDrivers struct {
	m *Model
	// in is, for each module or generate block, the variables declared there
	// with such a write; under nil are those declared in no design element, in a
	// package or outside everything.
	in     map[*Scope][]*Symbol
	writes map[*Symbol][]write
	// done holds the writes reported, here or by CheckStatements.
	done map[placedWrite]bool
}

type placedWrite struct {
	sym  *Symbol
	proc ast.Node
	at   ast.Position
}

// NestedDrivers gathers the writes that elaboration has to judge. It is nil if
// there are none, as nearly always, or if stopped came to be true.
func (m *Model) NestedDrivers(stopped func() bool) *NestedDrivers {
	places := &nestedPlaces{m: m}
	roots := map[*Definition]bool{}
	for s := range m.nestedScopes {
		if root := definitionScope(s); root != nil && !roots[root.Def] && (!places.always(s) || m.drives(s.nestedDef)) {
			roots[root.Def] = true
		}
	}
	if len(roots) == 0 {
		return nil
	}
	d := &NestedDrivers{m: m, in: map[*Scope][]*Symbol{}, writes: map[*Symbol][]write{}, done: map[placedWrite]bool{}}
	unplaced := func(w write, home *Scope) bool {
		if w.open {
			return true
		}
		for s := w.scope; s != nil && s != home; s = s.Parent {
			if s.nestedDef != nil && !places.always(s) {
				return true
			}
		}
		return false
	}
	gather := func(in *Instance, all bool) *checker {
		c := &checker{m: m, in: in, quiet: true, writes: map[*Symbol][]write{}}
		for _, def := range m.comp.Definitions() {
			if stopped() {
				break
			}
			if s, ok := m.DefinitionScope(def); ok && (all || roots[def]) {
				c.gather(s, []ast.Decl{def.Decl})
			}
		}
		return c
	}
	open := func(c *checker) (found, outside bool) {
		for _, sym := range c.order {
			home := homeOf(sym)
			for _, w := range c.writes[sym] {
				if unplaced(w, home) {
					found, outside = true, outside || home == nil
					break
				}
			}
		}
		return found, outside
	}
	// With the defaults of the parameters, as CheckStatements has them.
	source := gather(nil, false)
	found, outside := open(source)
	if !found {
		return nil
	}
	if outside {
		source = gather(nil, true) // any module may write a variable of none
	}
	// And with none that an instance may override, which is what it may be here.
	judged := gather(m.undecided(), outside)
	if stopped() {
		return nil
	}
	for _, sym := range judged.order {
		home, some := homeOf(sym), false
		ws := judged.writes[sym]
		for i := range ws {
			ws[i].unplaced = unplaced(ws[i], home)
			some = some || ws[i].unplaced
		}
		if !some || len(ws) < 2 {
			continue
		}
		d.in[home] = append(d.in[home], sym)
		d.writes[sym] = ws
		for _, cf := range m.sourceConflicts(source.writes[sym], places, func() []write { return ws }) {
			d.done[placedWrite{sym, cf.late.proc, cf.late.at}] = true
		}
	}
	return d
}

// drives reports whether def has a port that may drive what is connected to it.
func (m *Model) drives(def *Definition) bool {
	return slices.ContainsFunc(m.Header(def).Ports, func(p ast.Port) bool { return p.Direction != ast.DirInput })
}

// homeOf is the scope of the design element or generate block whose instances
// each have a sym of their own, or nil for one of a package or of $unit.
func homeOf(sym *Symbol) *Scope {
	for s := sym.Scope; s != nil; s = s.Parent {
		if elaborated(s) {
			return s
		}
	}
	return nil
}

// elaborated reports whether s is there only if elaboration makes a node of it.
func elaborated(s *Scope) bool {
	switch s.Kind {
	case ScopeModule, ScopeInterface, ScopeProgram, ScopeGenerate:
		return true
	}
	return false
}

// Has reports whether what is declared in home is to be judged, or, for nil, what
// is declared in no design element.
func (d *NestedDrivers) Has(home *Scope) bool { return len(d.in[home]) > 0 }

// Conflicts are those over the variables of one instance or generate block of
// scope home, or, for nil, those of no design element. present reports whether the
// module or generate block of a scope has an instance in it. A write is reported
// once, however many instances it conflicts in.
func (d *NestedDrivers) Conflicts(home *Scope, present func(*Scope) bool) []diag.Diagnostic {
	var out []diag.Diagnostic
	for _, sym := range d.in[home] {
		var ws []write
	writes:
		for _, w := range d.writes[sym] {
			for s := w.scope; s != nil && s != home; s = s.Parent {
				if elaborated(s) && !present(s) {
					continue writes
				}
			}
			ws = append(ws, w)
		}
		for _, cf := range d.m.driverConflicts(ws, nil) {
			k := placedWrite{sym, cf.late.proc, cf.late.at}
			if !d.done[k] {
				d.done[k] = true
				out = append(out, cf.diagnostic(sym))
			}
		}
	}
	return out
}

// gather records what decl does for the driver rules, and checks nothing.
func (c *checker) gather(s *Scope, decls []ast.Decl) {
	for _, d := range decls {
		switch n := d.(type) {
		case *ast.Container:
			if inner, ok := c.m.ScopeOf(n); ok {
				c.gather(inner, n.Body)
			}
		case *ast.Package:
			c.gather(c.scopeOf(n, s), n.Body)
		case *ast.GenerateRegion:
			c.gather(s, n.Body)
		case *ast.GenerateBlock:
			c.gather(c.scopeOf(n, s), n.Body)
		case *ast.GenerateIf:
			c.gather(s, []ast.Decl{n.Then})
			if n.Else != nil {
				c.gather(s, []ast.Decl{n.Else})
			}
		case *ast.GenerateFor:
			c.gather(s, []ast.Decl{n.Body})
		case *ast.GenerateCase:
			for i := range n.Items {
				c.gather(s, []ast.Decl{n.Items[i].Body})
			}
		case *ast.Initial:
			c.gatherProcess(s, &procInfo{"initial", n}, n.Body)
		case *ast.Final:
			c.gatherProcess(s, &procInfo{"final", n}, n.Body)
		case *ast.Always:
			c.gatherProcess(s, &procInfo{n.Kind, n}, n.Body)
		case *ast.ContinuousAssign:
			for i := range n.Assigns {
				a := &n.Assigns[i]
				c.gatherWrite(s, &procInfo{"continuous", a}, a.LHS)
			}
		case *ast.Instantiation:
			c.portDrivers(s, n)
		}
	}
}

func (c *checker) gatherProcess(s *Scope, p *procInfo, body ast.Stmt) {
	if body == nil {
		return
	}
	walkScoped(c, s, body, func(s *Scope, n ast.Node) {
		switch n := n.(type) {
		case *ast.Assign:
			c.gatherWrite(s, p, n.LHS)
		case *ast.AssignExpr:
			c.gatherWrite(s, p, n.LHS)
		case *ast.IncDec:
			c.gatherWrite(s, p, n.X)
		case *ast.ExprStmt:
			if mem := readMemTarget(n); mem != nil {
				c.gatherWrite(s, p, mem)
			}
		}
	})
	if exclusiveKind(p.kind) {
		c.calledWrites(s, p, body)
	}
}

// gatherWrite records the variables lhs writes, less those that assignTarget
// reports for another reason than a second driver.
func (c *checker) gatherWrite(s *Scope, p *procInfo, lhs ast.Expr) {
	if lhs == nil || s == nil {
		return
	}
	if m, ok := unparen(lhs).(*ast.MemberSelect); ok && m.Member == "triggered" {
		return // of an event (LRM 15.5.3)
	}
	ts, ok := c.lvalues(s, lhs, true)
	if !ok {
		return
	}
	for _, t := range ts {
		if t.hier || !c.ownsDrivers(t.sym) || p.kind != "continuous" && isNetSymbol(t.sym) {
			continue
		}
		if v, ok := t.sym.Decl.(*ast.Variable); ok && (v.Const || p.kind == "continuous" && v.Type.Name == "chandle") {
			continue
		}
		c.recordWrite(t, p, lhs.Pos(), s, false, c.partPath(s, lhs, t))
	}
}
