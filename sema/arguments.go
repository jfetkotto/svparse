package sema

import (
	"strings"

	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/diag"
	"github.com/jfetkotto/svparse/v2/internal/ident"
)

// checkArguments reports a call of a declared function or task whose actual
// arguments do not fit its formals (LRM 13.5.1, 13.5.4): more positional
// arguments than formals, a name that is not a formal, a formal given twice,
// a positional argument after a named one, or a formal with no default left
// without a value. An omitted slot, "f(a, , c)", and an empty named
// connection, ".b()", leave the formal to its default (LRM 13.5.3). by is how
// the call reaches sym. With nil by, check just the argument list of
// a skipped call, including an empty extern prototype (LRM 13.4.3).
// The result reports whether the arguments match by name and position.
func (b *binder) checkArguments(e *ast.Call, sym *Symbol, by *calledBy) bool {
	var formals []ast.Arg
	switch fn := sym.Decl.(type) {
	case *ast.Function:
		formals = fn.Args
		if by != nil && fn.Prototype && len(formals) == 0 {
			return true
		}
	case *ast.Task:
		formals = fn.Args
		if by != nil && fn.Prototype && len(formals) == 0 {
			return true
		}
	default:
		return true
	}
	reported := false
	// An empty named connection claims its name even though it relies
	// on the default value (LRM 13.5.3, 13.5.4).
	given := make([]struct{ seen, value bool }, len(formals))
	fail := func(clause string, at ast.Position, format string, args ...any) {
		reported = true
		b.errorf(diag.CodeArgumentCount, clause, at, format, args...)
	}
	named, tooMany := false, false
	for i, a := range e.Args {
		switch a := a.(type) {
		case *ast.NamedArg:
			named = true
			k := formalIndex(formals, a.Name)
			switch {
			case k < 0:
				fail("13.5.4", a.Pos(), "%q has no argument %q", sym.Name, a.Name)
			case given[k].seen:
				fail("13.5.4", a.Pos(), "argument %q of %q is given more than once", a.Name, sym.Name)
			default:
				given[k].seen, given[k].value = true, a.Value != nil
			}
		case *ast.Empty:
			if named {
				fail("13.5.4", a.Pos(), "a positional argument of %q follows a named one", sym.Name)
			} else if i >= len(formals) && !tooMany {
				tooMany = true
				fail("13.5", a.Pos(), "%q takes %d arguments, %d given", sym.Name, len(formals), len(e.Args))
			}
		default:
			switch {
			case named:
				fail("13.5.4", a.Pos(), "a positional argument of %q follows a named one", sym.Name)
			case i >= len(formals):
				if !tooMany {
					tooMany = true
					fail("13.5", a.Pos(), "%q takes %d arguments, %d given", sym.Name, len(formals), len(e.Args))
				}
			default:
				given[i].seen, given[i].value = true, true
			}
		}
	}
	var missing []string
	for k, f := range formals {
		if !given[k].value && f.DefaultExpr == nil {
			missing = append(missing, f.Name)
		}
	}
	if len(missing) > 0 && !reported {
		b.errorf(diag.CodeArgumentCount, "13.5.3", e.Pos(), "call of %q leaves argument %s without a value", sym.Name, strings.Join(missing, ", "))
	}
	if !reported && by != nil {
		b.checkActuals(e, sym, by)
	}
	return !reported && len(missing) == 0
}

// checkActuals checks the actual arguments against the directions of the
// formals: an output, inout or ref formal takes a variable, a ref formal not a
// net, and a ref formal of the same type (LRM 13.5.1, 13.5.2).
func (b *binder) checkActuals(e *ast.Call, sym *Symbol, by *calledBy) {
	formals := formalArgs(sym)
	for i, a := range e.Args {
		var f *ast.Arg
		fi := i
		value := a
		switch v := a.(type) {
		case *ast.NamedArg:
			if k := formalIndex(formals, v.Name); k >= 0 {
				f, fi = &formals[k], k
			}
			value = v.Value
		case *ast.Empty:
			continue
		default:
			if i < len(formals) {
				f = &formals[i]
			}
		}
		if f == nil || value == nil {
			continue
		}
		switch f.Direction {
		case ast.DirOutput, ast.DirInout, ast.DirRef:
		default:
			continue
		}
		if !isLvalueExpr(value) {
			b.errorf(diag.CodeInvalidExpression, "13.5", value.Pos(), "the %s argument %q of %q takes a variable", f.Direction, f.Name, sym.Name)
			continue
		}
		if f.Direction != ast.DirRef {
			continue
		}
		if id, ok := unparen(value).(*ast.Ident); ok {
			if s := b.scope.Lookup(id.Name).Symbol; s != nil && isNetSymbol(s) {
				b.errorf(diag.CodeInvalidExpression, "13.5.2", value.Pos(), "the ref argument %q of %q takes a variable, but %q is a net", f.Name, sym.Name, id.Name)
				continue
			}
		}
		b.checkRefType(sym, fi, value, by)
	}
}

// calledBy is how a call at at reaches a subroutine, which decides the types of its
// ref formals (see formalType): through the class in, if its values matter (see
// memberClass); by the hierarchical name path, if it was written as one, indexed
// if that selects from an array; or through recv, which stands for an interface
// of type vi. Every call has one and few have a ref formal, so it is only noted.
type calledBy struct {
	in      *Class
	path    []string
	at      ast.Position
	indexed bool
	recv    BoundExpr
	vi      *VirtualInterface
}

// checkRefType reports the variable value, given to the ref formal i of sym, if
// it is of another type (LRM 13.5.2).
func (b *binder) checkRefType(sym *Symbol, i int, value ast.Expr, by *calledBy) {
	f := &formalArgs(sym)[i]
	if f.Type.Name == "" || len(f.UnpackedDims) > 0 || sym.Scope == nil || sym.Child == nil {
		return
	}
	x := b.bindSelf(value)
	if x == nil || IsInvalid(x.Type()) || !IsIntegral(x.Type()) || unknownType(x.Type()) || isTypeParam(Resolve(x.Type())) {
		return
	}
	ft, sure := b.formalType(sym, i, by)
	if ft == nil || IsInvalid(ft) || unknownType(ft) || isTypeParam(Resolve(ft)) || !refMismatch(ft, x.Type()) {
		return
	}
	if !(sure && b.valuesOf(b.scope)) && !b.differsAlways(f, sym, value, x) {
		return // the types differ with the defaults, maybe not with others
	}
	b.errorf(diag.CodeIncompatibleTypes, "13.5.2", value.Pos(), "the ref argument %q of %q is %s, but %s was given", f.Name, sym.Name, ft, x.Type())
}

// checkRefTypes is checkRefType for each argument of the call e of sym.
func (b *binder) checkRefTypes(e *ast.Call, sym *Symbol, by *calledBy) {
	formals := formalArgs(sym)
	for i, a := range e.Args {
		value := a
		if v, ok := a.(*ast.NamedArg); ok {
			i, value = formalIndex(formals, v.Name), v.Value
		}
		if i >= 0 && i < len(formals) && formals[i].Direction == ast.DirRef && value != nil && isLvalueExpr(value) {
			b.checkRefType(sym, i, value, by)
		}
	}
}

// formalType is the type of the ref formal i of sym, reached as by says: that
// which the specialization (LRM 8.25) or instance (LRM 23.10) reached gives it.
// sure is false if it is that of the defaults only for want of the values of what
// sym is in.
func (b *binder) formalType(sym *Symbol, i int, by *calledBy) (t Type, sure bool) {
	if b.undecided() {
		return b.refFormal(sym, i), true
	}
	if by.vi != nil {
		return b.formalOfInterface(sym, i, by)
	}
	if by.indexed {
		return b.formalAt(sym, i, nil, by.path, by.at)
	}
	own, ok := sym.Child.Own(formalArgs(sym)[i].Name)
	if !ok {
		return nil, false
	}
	if by.in != nil {
		return b.typeIn(by.in, own, by.at, func() Type { return b.refFormal(sym, i) }), true
	}
	if inGenericClass(sym.Scope) {
		sure := sym.Scope.around(b.scope) && b.holds(own) || b.m.dependsOn(own, false).fixed()
		return b.refFormal(sym, i), sure
	}
	if sym.Scope.element() == nil {
		return b.refFormal(sym, i), true
	}
	if len(by.path) > 1 {
		if first := b.scope.Lookup(by.path[0]).Symbol; first == nil || b.scope.elsewhere(by.path, sym) {
			return b.formalAt(sym, i, first, by.path, by.at)
		}
	}
	// The environment of a specialization is of no instance, but has what
	// the class takes from the one around it (see surroundings).
	if sym.Scope.around(b.scope) && b.holds(own) {
		return b.refFormal(sym, i), true
	}
	at := b.env
	if at != nil && at.Within != nil {
		at = at.Within
	}
	if home := at.home(sym); home.of(sym.Scope) {
		defer b.useEnv(home)()
		return b.refFormal(sym, i), true
	}
	return b.refFormal(sym, i), false
}

// holds reports whether b's environment gives every parameter around sym that
// its declaration depends on, so that its type there is that of what b looks at.
func (b *binder) holds(sym *Symbol) bool {
	d := b.m.dependsOn(sym, false)
	for _, p := range d.params {
		if !b.env.gives(p) {
			return false
		}
	}
	return !d.away
}

// formalAt is the type of the ref formal i of sym in the instance that the
// hierarchical name path reaches from first, if elaboration knows it.
func (b *binder) formalAt(sym *Symbol, i int, first *Symbol, path []string, at ast.Position) (Type, bool) {
	t, sure := b.typeAt(sym, first, path, at, func(b *binder) Type { return b.refFormal(sym, i) })
	return b.ownedType(t, sym, path), sure
}

// calledAt is the type that f finds of part, the function sym or a formal argument
// of it, for a call by the hierarchical name path: in the instance the name reaches
// (LRM 23.6). Where that is not known, and its parameters matter, neither is the
// type. A function of the module the call is in is called with the values at hand.
func (b *binder) calledAt(sym, part *Symbol, path []string, at ast.Position, f func(b *binder) Type) Type {
	if len(path) < 2 || b.env == nil || b.undecided() || b.m.dependsOn(part, false).fixed() {
		return b.ownedType(f(b), sym, path)
	}
	first := b.scope.Lookup(path[0]).Symbol
	if first != nil && !b.scope.elsewhere(path, sym) {
		return f(b)
	}
	if !b.astray {
		if t, sure := b.typeAt(sym, first, path, at, f); sure {
			return b.ownedType(t, sym, path)
		}
	}
	return Invalid
}

// elsewhere reports whether sym, which the hierarchical name path written in s
// stands for, is not of the instance s is in, nor of one around that: its type is
// then for elaboration to say. A nested module's name leads into an instance of it
// as an instance's name does, but from within the module (LRM 23.4, 23.8).
func (s *Scope) elsewhere(path []string, sym *Symbol) bool {
	if definitionScope(sym.Scope) != definitionScope(s) || s.crossesInstance(path) {
		return true
	}
	in := sym.Scope.element()
	return in != nil && !in.around(s)
}

// crossesInstance reports whether the hierarchical name path, written in s, goes
// through an instance or starts at the top: what it names is then of another
// instance than s, though maybe of the same module (LRM 23.6).
func (s *Scope) crossesInstance(path []string) bool {
	sym := s.Lookup(path[0]).Symbol
	for _, name := range path[1:] {
		if sym == nil {
			return sameName(path[0], "$root")
		}
		if sym.Kind == SymInstance {
			return true
		}
		if sym.Child == nil {
			return false
		}
		sym, _ = sym.Child.Own(name)
	}
	return false
}

// typeAt is what f finds, in the instance that the hierarchical name path reaches
// from first, of the subroutine sym that it names. sure is false if elaboration
// does not know the instance.
func (b *binder) typeAt(sym, first *Symbol, path []string, at ast.Position, f func(b *binder) Type) (t Type, sure bool) {
	b.usedHierarchy()
	b.env.named(b.scope, path)
	_, rest, env, ok := b.env.reached(path)
	if !ok || len(rest) > 0 {
		env = nil
	}
	if env == nil && first != nil {
		env = b.env.connected(first)
	}
	if env == nil {
		return f(b), false
	}
	nb := &binder{m: b.m, scope: b.scope, env: env, tc: env.types(), quiet: true, building: b.building, hierarchical: b.hierarchical, outer: b.around()}
	done, ok := b.toInstance(nb, sym, at)
	if !ok {
		return nil, false
	}
	defer done()
	return f(nb), true
}

// formalOfInterface is formalType for a subroutine of the interface that by.recv
// stands for (LRM 25.7, 25.9).
func (b *binder) formalOfInterface(sym *Symbol, i int, by *calledBy) (t Type, sure bool) {
	if chain := interfaceChain(by.recv); chain != nil {
		b.inInterfaces(chain, func() { t = b.refFormal(sym, i) })
		return t, b.env.connected(chain[0].sym) != nil
	}
	return b.inVirtualInterface(by.vi, sym, by.at, func() Type { return b.refFormal(sym, i) }), !by.vi.partial
}

// refFormal is the type of the ref formal i of sym in b's environment. This may
// run under a claim (a call in a typedef's dimension), which is not reentrant, so
// a sub-binder that copies building and quiet resolves it without claiming
// again; its diagnostics belong to the declaration. A type whose size calls the
// subroutine itself has none while it is being resolved.
func (b *binder) refFormal(sym *Symbol, i int) Type {
	sub := &binder{m: b.m, scope: sym.Scope, env: b.env, tc: b.tc, quiet: b.quiet, building: b.building, asked: b.asked, outer: b.around()}
	f := &formalArgs(sym)[i]
	return sub.signatureType(refFormalKey{sym, i}, func(b *binder) Type { return b.resolveType(&f.Type) })
}

// around reports whether in is s or in it.
func (s *Scope) around(in *Scope) bool {
	for ; in != nil && in != s; in = in.Parent {
	}
	return in != nil
}

// checkIndexedRefs is checkRefTypes for a call e of a subroutine in an element
// of an array of instances or an iteration of a generate loop, "u[1].f(v)"
// (LRM 23.6).
func (b *binder) checkIndexedRefs(e *ast.Call, f *ast.MemberSelect) {
	if b.env == nil || len(e.Args) == 0 || !ast.SelectsElement(f.X) {
		return
	}
	path, ok := b.indexedPath(f)
	if !ok {
		return
	}
	b.usedHierarchy()
	b.env.named(b.scope, path)
	if sym, rest, _, ok := b.env.reached(path); ok && len(rest) == 0 && (sym.Kind == SymFunction || sym.Kind == SymTask) {
		b.checkRefTypes(e, sym, &calledBy{path: path, at: e.Pos(), indexed: true})
	}
}

// valuesOf reports whether b's environment has the values that what is written
// in s takes from the class and design element around it.
func (b *binder) valuesOf(s *Scope) bool {
	for in := s; in != nil; in = in.Parent {
		if cl, ok := in.nodeClass(); ok && len(cl.Params) > 0 {
			for i := range cl.Params {
				if p, ok := in.Own(cl.Params[i].Name); ok && !ParamIsLocal(p) && !b.env.gives(p) {
					return false
				}
			}
			return true
		}
	}
	return s.element() == nil || b.env.of(s)
}

// refMismatch reports whether a variable of type t is not of the type ft of a
// ref formal: one is not the other's equivalent (LRM 13.5.2).
func refMismatch(ft, t Type) bool {
	return IsIntegral(ft) && IsIntegral(t) && !Equivalent(ft, t)
}

// differsAlways reports whether the actual value, bound as x, given to the ref
// formal f of sym is of another type whatever the parameters are.
func (b *binder) differsAlways(f *ast.Arg, sym *Symbol, value ast.Expr, x BoundExpr) bool {
	env := &Env{open: true}
	any := &binder{m: b.m, scope: b.scope, env: env, tc: env.types(), quiet: true, building: b.building}
	t := x.Type()
	if !b.valuesOf(b.scope) {
		if x = any.bindSelf(value); x == nil {
			return false
		}
		t = x.Type()
	}
	any.scope = sym.Scope
	ft := any.resolveType(&f.Type)
	return !IsInvalid(ft) && !IsInvalid(t) && !unknownType(ft) && !unknownType(t) && refMismatch(ft, t)
}

// refFormalKey marks the declared type of a ref formal, without its unpacked
// dimensions, which checkActuals compares with the actual (LRM 13.5.2).
type refFormalKey struct {
	sym *Symbol
	i   int
}

func formalIndex(formals []ast.Arg, name string) int {
	for k := range formals {
		if ident.Same(formals[k].Name, name) {
			return k
		}
	}
	return -1
}
