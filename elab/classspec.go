package elab

import (
	"cmp"
	"reflect"

	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/diag"
	"github.com/jfetkotto/svparse/v2/internal/ident"
	"github.com/jfetkotto/svparse/v2/sema"
)

// A parameterized class is a type per specialization (LRM 8.25): what its
// body assigns may be right for one set of parameter values and wrong for
// another. The assignment check notes each specialization the design names,
// with the values of its parameters worked out where it is named, and checks
// the class body once for each distinct one (checkSpecializations).

// maxSpecializations bounds how many specializations are checked, against a
// class that names itself with ever larger parameters. One that is checked for
// each instance (see classSpec.within) counts once, however many there are, so
// that a large design loses nothing by it. The bodies of specializations may
// lead to as many more of those, and maxCopies for each one that the design
// names.
const (
	maxSpecializations = 10000
	maxCopies          = 8
)

// maxRecursion bounds the work on specializations whose bodies follow a member
// through others of the same class (sema.Instance.Recursion), some 10 us each:
// a constant function that recurses i deep in a class that also names
// "C#(i+1)" takes more for each one than for the last. It is as much as one
// question may follow (sema's maxSpecWork), and is counted for each
// specialization the design names and those its body leads to, so that a large
// design does not use it up.
const maxRecursion = 1 << 16

// classSpec is one specialization: the class, its scope and the environment
// that gives its parameters, and those around it that it needs, their values.
type classSpec struct {
	decl  *ast.Class
	scope *sema.Scope
	env   *sema.Env
	typ   *sema.Class
	fp    uint64 // sema.Fingerprint of typ
	// within is Env.Within of env. What a body names by a hierarchical name is
	// not part of typ, so one that does is checked for each instance.
	within *sema.Env
	copied bool   // whether another is the same but for within
	body   uint64 // a hash of decl and fp
	hash   uint64 // a hash of body and within, to find the candidates
	next   int32  // 1 + the index in specs.list of the next of the same hash, or 0
	root   int32  // the index in specs.list of the one the design names that led to it
	gen    int32  // how many bodies lead from that one to it
}

// specs is the specializations found so far, each once.
type specs struct {
	seen map[uint64]int32 // by hash, 1 + the index in list of the last added
	list []classSpec
	// within holds the body of each that has a within, and copies is how many
	// in list are copied: those are in list beside the others, up to copyLimit
	// if that is set.
	within            map[uint64]bool
	copies, copyLimit int
	// outside is the methods and constraints met that are defined outside a
	// class with parameters (LRM 8.24), which its specializations check.
	outside []outsideBody
}

// outsideBody is one, d, written in scope s, of the class per.
type outsideBody struct {
	s   *sema.Scope
	d   ast.Node
	per *ast.Class
}

// has reports whether sp holds a specialization whose body is the same to check
// as that of cs (LRM 8.25). Not by its text: two typedefs "t_t" of different
// modules print alike and are different types. That the types match is not
// enough either, as "vif.d" may be of another width in each (see
// sema.Identical): two specializations told apart wrongly are only checked
// twice.
func (sp *specs) has(cs *classSpec) bool {
	for i := sp.seen[cs.hash]; i != 0; i = sp.list[i-1].next {
		if o := &sp.list[i-1]; o.decl == cs.decl && o.fp == cs.fp && o.within == cs.within && sema.Identical(o.typ, cs.typ) {
			return true
		}
	}
	return false
}

// full reports whether sp takes nothing more, copies of what it holds included.
func (sp *specs) full() bool { return sp.within == nil && len(sp.list) >= maxSpecializations }

// add appends cs, which sp does not hold, if there is room for it.
func (sp *specs) add(cs classSpec) {
	cs.copied = cs.within != nil && sp.within[cs.body]
	if cs.copied {
		if sp.copyLimit > 0 && sp.copies >= sp.copyLimit {
			return
		}
		sp.copies++
	} else if len(sp.list)-sp.copies >= maxSpecializations {
		return
	} else if cs.within != nil {
		if sp.within == nil {
			sp.within = map[uint64]bool{}
		}
		sp.within[cs.body] = true
	}
	if sp.seen == nil {
		sp.seen = map[uint64]int32{}
	}
	cs.next = sp.seen[cs.hash]
	sp.list = append(sp.list, cs)
	sp.seen[cs.hash] = int32(len(sp.list))
}

// cut drops the specializations added since sp held n.
func (sp *specs) cut(n int) {
	for i := len(sp.list) - 1; i >= n; i-- {
		cs := &sp.list[i]
		if cs.copied {
			sp.copies--
		} else if cs.within != nil {
			delete(sp.within, cs.body)
		}
		if cs.next == 0 {
			delete(sp.seen, cs.hash)
		} else {
			sp.seen[cs.hash] = cs.next
		}
	}
	clear(sp.list[n:])
	sp.list = sp.list[:n]
}

// merge adds the specializations of o that sp has not seen, in o's order, up
// to the bound: as if they had been noted into sp in that order.
func (sp *specs) merge(o *specs) {
	sp.outside = append(sp.outside, o.outside...)
	for i := range o.list {
		if !sp.has(&o.list[i]) {
			sp.add(o.list[i])
		}
	}
}

// home is the scope that x, written in s, is a part of: that of its class for a
// method or constraint defined outside it (LRM 8.24, 18.5.1), if it has no scope
// of its own. skip is set for one of a parameterized class other than spec, the
// class whose body is walked: it is walked with that of each specialization.
// sp, if not nil, notes it.
func (e *elaborator) home(s *sema.Scope, x ast.Node, spec *ast.Class, sp *specs) (in *sema.Scope, skip bool) {
	switch x.(type) {
	case *ast.Function, *ast.Task, *ast.Constraint:
	default:
		return s, false // at once, as this is asked of every node
	}
	class, per := e.model.OutOfBlock(s, x)
	if per != nil && per != spec {
		if sp != nil {
			sp.outside = append(sp.outside, outsideBody{s, x, per})
		}
		return s, true
	}
	if class != nil {
		if _, own := e.model.ScopeOf(x); !own {
			return class, false
		}
	}
	return s, false
}

// noteTypes notes the specializations named by the types within root.
func (c *assignChecker) noteTypes(s *sema.Scope, root ast.Node) {
	s, skip := c.e.home(s, root, c.spec, c.specs)
	if skip {
		return
	}
	ast.Inspect(root, func(x ast.Node) bool {
		if x != root {
			if in, skip := c.e.home(s, x, c.spec, c.specs); skip {
				return false
			} else if in != s {
				c.noteTypes(in, x)
				return false
			}
			if inner, ok := c.e.model.ScopeOf(x); ok && inner != s {
				switch x.(type) {
				case *ast.GenerateIf, *ast.GenerateFor, *ast.GenerateCase, *ast.GenerateBlock:
					return false
				}
				c.noteTypes(inner, x)
				return false
			}
		}
		switch x := x.(type) {
		case *ast.GenerateIf, *ast.GenerateFor, *ast.GenerateCase, *ast.GenerateBlock:
			return false
		case *ast.Class:
			return len(x.Params) == 0 || x == c.spec
		}
		c.noteType(s, x)
		return true
	})
}

// noteType notes the specialization x names, if its type is a parameterized
// class.
func (c *assignChecker) noteType(s *sema.Scope, x ast.Node) {
	switch x := x.(type) {
	case *ast.ParameterizedName:
		// A static method can be called through C#(4)::f without any
		// object declaration to name that specialization (LRM 8.10, 8.25).
		// Keep the same bound on following qualifiers as in noteClass.
		if c.specs != nil && c.spec == nil && !c.specs.full() {
			if typ, ds := c.inst.ResolveTypeExpr(s, x); len(ds) == 0 {
				c.e.noteSpecialization(c.specs, c.inst, typ)
			}
		}
	case *ast.Variable:
		c.noteClass(s, &x.Type, false)
	case *ast.Arg:
		c.noteClass(s, &x.Type, false)
	case *ast.TypeAlias:
		c.noteClass(s, &x.Type, false)
	case *ast.TypeExpr:
		c.noteClass(s, &x.Type, true)
	case *ast.Class:
		for i := range x.ExtendsTypes {
			c.noteClass(s, &x.ExtendsTypes[i], false)
		}
	}
}

// noteClass adds the specialization t names, written in scope s. One whose
// parameter values cannot be worked out is left alone. inExpr is set for a
// type in an expression, which may never be evaluated: what is wrong with it is
// reported where the expression is bound.
func (c *assignChecker) noteClass(s *sema.Scope, t *ast.Type, inExpr bool) {
	if c.specs == nil || t.Name == "" || c.specs.full() {
		return
	}
	if c.spec == nil && (t.QualifierOverrides != nil || t.ScopeOverrides != nil) {
		// "C #(3)::t x;" names the specialization too. Not followed inside a
		// specialization: types that lead from class to class are resolved
		// anew at each step, which costs too much along a long chain.
		if typ := c.inst.QualifierClass(s, t); typ != nil {
			c.e.noteSpecialization(c.specs, c.inst, typ)
		}
	}
	if t.PackageQualifier == "" {
		// A built-in type's keyword names no class, even one declared
		// escaped with its characters (LRM 5.6.1).
		if !t.Plain && ident.Keyword(t.Name) {
			return
		}
		if sym := s.Lookup(t.Name).Symbol; sym == nil || sym.Kind != sema.SymClass {
			return
		}
	}
	te := &ast.TypeExpr{Type: *t}
	te.SetPos(t.Position)
	typ, ds := c.inst.ResolveTypeExpr(s, te)
	if len(ds) != 0 {
		// Most of it is reported where the declaration is read. What only
		// this instance's values show is not. (What was found for a node whose
		// findings are replayed is among them.)
		if c.out != nil && !inExpr {
			for _, d := range ds {
				if d.Range == t.Position && (d.Code == diag.CodeConstantLimit || d.Code == diag.CodeInvalidType && d.Clause == "6.18") {
					c.report(d)
				}
			}
		}
		return
	}
	c.e.noteSpecialization(c.specs, c.inst, typ)
}

// noteSpecialization adds typ to sp, if it is a specialization of a class that
// sp does not hold.
func (e *elaborator) noteSpecialization(sp *specs, inst *sema.Instance, typ sema.Type) {
	cs := inst.ClassScope(typ)
	if cs == nil {
		return
	}
	decl, ok := cs.Node.(*ast.Class)
	if !ok || len(decl.Params) == 0 {
		return
	}
	cl, ok := sema.Resolve(typ).(*sema.Class)
	if !ok {
		return
	}
	params, types, lacks := cl.Specialization()
	if len(params)+len(types) == 0 {
		return
	}
	// The hash finds candidates; has decides.
	spec := classSpec{decl: decl, scope: cs, typ: cl, fp: sema.Fingerprint(cl)}
	within := inst.Within(cs)
	spec.within = within
	spec.body = (uint64(reflect.ValueOf(decl).Pointer())^spec.fp)*0x100000001b3 + 1
	spec.hash = (spec.body ^ uint64(reflect.ValueOf(within).Pointer())) * 0x100000001b3
	if sp.has(&spec) {
		return
	}
	spec.env = e.newEnv(params, nil, types)
	spec.env.Unset, spec.env.Within = lacks, within
	sp.add(spec)
}

// bodyFindings is what was found in the bodies of specializations. A line that
// is wrong is so for each one that shows it, of which there may be thousands,
// and is reported once, as one of them has it: of those the fewest bodies away
// from one that the design names, the one with the shortest message, and of
// those the first in the alphabet. That does not depend on the order the
// specializations were met in.
type bodyFindings map[bodyPlace]*bodyFinding

// bodyPlace is what makes two findings the same but for the values in them. One
// with no Form is the same only as another with its message.
type bodyPlace struct {
	at                 ast.Position
	code, clause, form string
	severity           diag.Severity
}

type bodyFinding struct {
	gen int32
	diag.Diagnostic
}

// add notes what was found in the body of one specialization, gen bodies away
// from one that the design names.
func (f *bodyFindings) add(gen int32, ds []diag.Diagnostic) {
	for _, d := range ds {
		k := bodyPlace{d.Range, d.Code, d.Clause, d.Form, d.Severity}
		if k.form == "" {
			k.form = d.Message
		}
		o := (*f)[k]
		if o != nil && cmp.Or(cmp.Compare(o.gen, gen), cmp.Compare(len(o.Message), len(d.Message)), cmp.Compare(o.Message, d.Message)) <= 0 {
			continue
		}
		if *f == nil {
			*f = bodyFindings{}
		}
		(*f)[k] = &bodyFinding{gen, d}
	}
}

// emit reports each finding.
func (f bodyFindings) emit(e *elaborator) {
	ds := make([]diag.Diagnostic, 0, len(f))
	for _, o := range f {
		ds = append(ds, o.Diagnostic)
	}
	diag.Sort(ds)
	for _, d := range ds {
		e.emit(d)
	}
}

// checkSpecializations checks the body of each specialization found, noting
// the ones its body names in turn. Those are not checked if the body needed
// more specializations than are followed: "class C #(int i); C#(i-1) h;" names
// ever new ones, and each would run into the limit again. Nor are they past
// maxRecursion, if the body recurses.
func (e *elaborator) checkSpecializations(sp *specs) {
	var found bodyFindings
	defer func() { found.emit(e) }()
	e.eachSpecialization(sp, &found, func(spec *classSpec, ds *[]diag.Diagnostic) *sema.Instance {
		c := &assignChecker{e: e, inst: e.model.NewInstance(spec.env), specs: sp, spec: spec.decl, body: ds}
		c.walk(spec.scope, spec.decl)
		for _, d := range e.model.OutOfBlockBodies(spec.scope) {
			c.walk(spec.scope, d)
		}
		c.checkSizes()
		return c.inst
	})
}

// checkUnspecialized checks what is defined outside the classes with parameters
// that nothing specializes, for what is wrong whatever the parameters are: found
// with the defaults and with parameters that have no value.
func (e *elaborator) checkUnspecialized(sp *specs) {
	if len(sp.outside) == 0 {
		return
	}
	done := map[ast.Node]bool{}
	for i := range sp.list {
		done[sp.list[i].decl] = true
	}
	for _, o := range sp.outside {
		if done[o.per] || done[o.d] {
			continue
		}
		done[o.d] = true
		walk := func(inst *sema.Instance) (ds []diag.Diagnostic) {
			c := &assignChecker{e: e, inst: inst, spec: o.per, body: &ds}
			c.walk(o.s, o.d)
			c.checkSizes()
			return ds
		}
		if ds := walk(e.model.NewInstance(e.newEnv(nil, nil, nil))); len(ds) > 0 {
			for _, d := range e.model.Always(ds, walk) {
				e.emit(d)
			}
		}
	}
}

// eachSpecialization runs check on each specialization found, and on those it
// notes in turn, as checkSpecializations says. check adds what it finds to ds,
// which goes to found, and returns the instance it asked.
func (e *elaborator) eachSpecialization(sp *specs, found *bodyFindings, check func(spec *classSpec, ds *[]diag.Diagnostic) *sema.Instance) {
	for i := range sp.list {
		sp.list[i].root = int32(i)
	}
	recursion := make([]int, len(sp.list))
	sp.copyLimit = sp.copies + maxSpecializations + maxCopies*len(sp.list)
	var ds []diag.Diagnostic
	for i := 0; i < len(sp.list) && !e.cancelled(); i++ {
		spec, n := sp.list[i], len(sp.list)
		ds = ds[:0]
		inst := check(&spec, &ds)
		found.add(spec.gen, ds)
		r, limited := inst.Recursion()
		recursion[spec.root] += r
		if limited || r > 0 && recursion[spec.root] > maxRecursion {
			sp.cut(n)
		}
		for j := n; j < len(sp.list); j++ {
			sp.list[j].root, sp.list[j].gen = spec.root, spec.gen+1
		}
	}
}
