package elab

import (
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
// class that names itself with ever larger parameters.
const maxSpecializations = 10000

// maxRecursion bounds the work on specializations whose bodies follow a member
// through others of the same class (sema.Instance.Recursion), some 10 us each:
// a constant function that recurses i deep in a class that also names
// "C#(i+1)" takes more for each one than for the last. It is as much as one
// question may follow (sema's maxSpecWork), and is counted for each
// specialization the design names and those its body leads to, so that a large
// design does not use it up.
const maxRecursion = 1 << 16

// classSpec is one specialization: the class, its scope and the environment
// that gives its parameters their values.
type classSpec struct {
	decl  *ast.Class
	scope *sema.Scope
	env   *sema.Env
	args  []specArg // what tells specializations apart (see sameArgs)
	hash  uint64    // a hash of decl and args, to find the candidates
	next  int32     // 1 + the index in specs.list of the next of the same hash, or 0
	root  int32     // the index in specs.list of the one the design names that led to it
}

// specArg is one parameter value a specialization is written with: a type for
// a type parameter, else a value.
type specArg struct {
	sym *sema.Symbol
	typ sema.Type
	fp  uint64 // sema.Fingerprint of typ
	val sema.Const
}

// sameArgs reports whether two specializations of one class are written with
// the same parameters (LRM 8.25): matching types (LRM 6.22.1) and identical
// values. Not their text: two typedefs "t_t" of different modules print alike
// and are different types. The fingerprints must agree too, so that a class
// that is not a specialization, which matches any, is not taken for one: two
// specializations told apart wrongly are only checked twice.
func sameArgs(a, b []specArg) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		x, y := &a[i], &b[i]
		if x.sym != y.sym || (x.typ == nil) != (y.typ == nil) {
			return false
		}
		if x.typ != nil && (x.fp != y.fp || !sema.Matches(x.typ, y.typ)) || x.typ == nil && !x.val.Identical(y.val) {
			return false
		}
	}
	return true
}

// specs is the specializations found so far, each once.
type specs struct {
	seen map[uint64]int32 // by hash, 1 + the index in list of the last added
	list []classSpec
}

// has reports whether sp holds a specialization of decl with args.
func (sp *specs) has(decl *ast.Class, args []specArg, h uint64) bool {
	for i := sp.seen[h]; i != 0; i = sp.list[i-1].next {
		if cs := &sp.list[i-1]; cs.decl == decl && sameArgs(cs.args, args) {
			return true
		}
	}
	return false
}

// add appends cs, which sp does not hold.
func (sp *specs) add(cs classSpec) {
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
		if cs := &sp.list[i]; cs.next == 0 {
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
	for _, cs := range o.list {
		if len(sp.list) >= maxSpecializations {
			return
		}
		if !sp.has(cs.decl, cs.args, cs.hash) {
			sp.add(cs)
		}
	}
}

// noteTypes notes the specializations named by the types within root.
func (c *assignChecker) noteTypes(s *sema.Scope, root ast.Node) {
	ast.Inspect(root, func(x ast.Node) bool {
		if x != root {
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
	if c.specs == nil || t.Name == "" || len(c.specs.list) >= maxSpecializations {
		return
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
	cs := c.inst.ClassScope(typ)
	if cs == nil {
		return
	}
	decl, ok := cs.Node.(*ast.Class)
	if !ok || len(decl.Params) == 0 {
		return
	}
	var (
		params  map[*sema.Symbol]sema.Const
		types   map[*sema.Symbol]sema.Type
		args    []specArg
		earlier *sema.Env
	)
	// The hash finds candidates; sameArgs decides. A type is hashed by what
	// it is (sema.Fingerprint), a value by its bits (sema.Const.Hash).
	h := uint64(reflect.ValueOf(decl).Pointer())
	mix := func(x uint64) { h = (h^x)*0x100000001b3 + 1 }
	for i, po := range t.ParamOverrides {
		name := po.Name
		if name == "" {
			if i >= len(decl.Params) {
				return
			}
			name = decl.Params[i].Name
		}
		var p *ast.Parameter
		for j := range decl.Params {
			if ident.Same(decl.Params[j].Name, name) {
				p = &decl.Params[j]
			}
		}
		sym := cs.Lookup(name).Symbol
		if p == nil || sym == nil || sym.Scope != cs || po.ValueExpr == nil {
			return
		}
		if p.Type.Name == "type" {
			v, ds := c.inst.ResolveTypeExpr(s, po.ValueExpr)
			if len(ds) != 0 || sema.IsInvalid(v) {
				return
			}
			if types == nil {
				types = map[*sema.Symbol]sema.Type{}
			}
			types[sym] = v
			fp := sema.Fingerprint(v)
			args = append(args, specArg{sym: sym, typ: v, fp: fp})
			mix(uint64(reflect.ValueOf(sym).Pointer()))
			mix(fp)
			continue
		}
		// As sema makes the specialization's own values: in the context of
		// the parameter's type (LRM 10.8), or giving an untyped one the
		// type of its value (LRM 6.20.2).
		if earlier == nil {
			// One environment for the parameters before each: the maps it
			// holds are filled in as the loop goes.
			if params == nil {
				params = map[*sema.Symbol]sema.Const{}
			}
			if types == nil {
				types = map[*sema.Symbol]sema.Type{}
			}
			earlier = c.e.newEnv(params, nil, types)
		}
		v, vt, ok, ds := c.inst.ClassParamValue(s, sym, po.ValueExpr, earlier)
		if !ok || len(ds) != 0 {
			return
		}
		if params == nil {
			params = map[*sema.Symbol]sema.Const{}
		}
		params[sym] = v
		if vt != nil {
			if types == nil {
				types = map[*sema.Symbol]sema.Type{}
			}
			types[sym] = vt
		}
		args = append(args, specArg{sym: sym, val: v})
		mix(uint64(reflect.ValueOf(sym).Pointer()))
		mix(v.Hash())
	}
	// A type parameter given no value takes its default (LRM 6.20.3), so what
	// the body holds is checked against that type as well.
	for i := range decl.Params {
		p := &decl.Params[i]
		sym := cs.Lookup(p.Name).Symbol
		if p.Type.Name != "type" || p.DefaultExpr == nil || sym == nil || sym.Scope != cs || types[sym] != nil {
			continue
		}
		// A default may name an earlier parameter, which has the value this
		// specialization gives it.
		in := c.e.model.NewInstance(c.e.newEnv(params, nil, types))
		if v, ds := in.ResolveTypeExpr(cs, p.DefaultExpr); len(ds) == 0 && !sema.IsInvalid(v) {
			if types == nil {
				types = map[*sema.Symbol]sema.Type{}
			}
			types[sym] = v
		}
	}
	if c.specs.has(decl, args, h) {
		return
	}
	c.specs.add(classSpec{decl: decl, scope: cs, env: c.e.newEnv(params, nil, types), args: args, hash: h})
}

// checkSpecializations checks the body of each specialization found, noting
// the ones its body names in turn. Those are not checked if the body needed
// more specializations than are followed: "class C #(int i); C#(i-1) h;" names
// ever new ones, and each would run into the limit again. Nor are they past
// maxRecursion, if the body recurses.
func (e *elaborator) checkSpecializations(sp *specs) {
	for i := range sp.list {
		sp.list[i].root = int32(i)
	}
	recursion := make([]int, len(sp.list))
	for i := 0; i < len(sp.list) && !e.cancelled(); i++ {
		spec, n := sp.list[i], len(sp.list)
		c := &assignChecker{e: e, inst: e.model.NewInstance(spec.env), specs: sp, spec: spec.decl}
		c.walk(spec.scope, spec.decl)
		c.checkSizes()
		r, limited := c.inst.Recursion()
		recursion[spec.root] += r
		if limited || r > 0 && recursion[spec.root] > maxRecursion {
			sp.cut(n)
		}
		for j := n; j < len(sp.list); j++ {
			sp.list[j].root = spec.root
		}
	}
}
