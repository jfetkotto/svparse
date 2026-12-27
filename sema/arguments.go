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
// connection, ".b()", leave the formal to its default (LRM 13.5.3).
func (b *binder) checkArguments(e *ast.Call, sym *Symbol) {
	var formals []ast.Arg
	switch fn := sym.Decl.(type) {
	case *ast.Function:
		formals = fn.Args
		if fn.Prototype && len(formals) == 0 {
			return
		}
	case *ast.Task:
		formals = fn.Args
		if fn.Prototype && len(formals) == 0 {
			return
		}
	default:
		return
	}
	reported := false
	given := make([]bool, len(formals))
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
			case given[k]:
				fail("13.5.4", a.Pos(), "argument %q of %q is given more than once", a.Name, sym.Name)
			default:
				given[k] = a.Value != nil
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
				given[i] = true
			}
		}
	}
	var missing []string
	for k, f := range formals {
		if !given[k] && f.DefaultExpr == nil {
			missing = append(missing, f.Name)
		}
	}
	if len(missing) > 0 && !reported {
		b.errorf(diag.CodeArgumentCount, "13.5.3", e.Pos(), "call of %q leaves argument %s without a value", sym.Name, strings.Join(missing, ", "))
	}
	if !reported {
		b.checkActuals(e, sym)
	}
}

// checkActuals checks the actual arguments against the directions of the
// formals: an output, inout or ref formal takes a variable, a ref formal not a
// net, and a ref formal of the same type (LRM 13.5.1, 13.5.2).
func (b *binder) checkActuals(e *ast.Call, sym *Symbol) {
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
		if f.Type.Name == "" || sym.Scope == nil {
			continue
		}
		// The formal's type is the subroutine's, resolved where it is
		// declared in the model's cache. This may run under a claim (a call
		// in a typedef's dimension), which is not reentrant, so a sub-binder
		// that copies building and quiet resolves it without claiming again;
		// its diagnostics belong to the declaration. A type whose size calls
		// the subroutine itself has none while it is being resolved.
		// In an instance, a subroutine of the instance has the types the
		// instance's parameters give it (LRM 23.10).
		sub := &binder{m: b.m, scope: sym.Scope, quiet: b.quiet, building: b.building, outer: b.around()}
		own := b.undecided() || b.env.of(sym.Scope) && !inGenericClass(sym.Scope)
		if own {
			sub.env, sub.tc = b.env, b.tc
		}
		ft := sub.signatureType(refFormalKey{sym, fi}, func(b *binder) Type { return b.resolveType(&f.Type) })
		x := b.bindSelf(value)
		if ft == nil || x == nil || IsInvalid(ft) || IsInvalid(x.Type()) || unknownType(ft) || unknownType(x.Type()) || isTypeParam(Resolve(ft)) || isTypeParam(Resolve(x.Type())) {
			continue
		}
		if refMismatch(f, ft, x.Type()) {
			if !own && !b.differsAlways(f, sym, value, x) {
				continue // the types differ with the defaults, maybe not with others
			}
			b.errorf(diag.CodeIncompatibleTypes, "13.5.2", value.Pos(), "the ref argument %q of %q is %s, but %s was given", f.Name, sym.Name, ft, x.Type())
		}
	}
}

// refMismatch reports whether a variable of type t is not of the type ft of the
// ref formal f: one is not the other's equivalent (LRM 13.5.2).
func refMismatch(f *ast.Arg, ft, t Type) bool {
	return len(f.UnpackedDims) == 0 && IsIntegral(ft) && IsIntegral(t) && !Equivalent(ft, t)
}

// differsAlways reports whether the actual value, bound as x, given to the ref
// formal f of sym is of another type whatever the parameters are.
func (b *binder) differsAlways(f *ast.Arg, sym *Symbol, value ast.Expr, x BoundExpr) bool {
	env := &Env{open: true}
	any := &binder{m: b.m, scope: b.scope, env: env, tc: env.types(), quiet: true, building: b.building}
	t := x.Type()
	if !b.env.of(b.scope) {
		if x = any.bindSelf(value); x == nil {
			return false
		}
		t = x.Type()
	}
	any.scope = sym.Scope
	ft := any.resolveType(&f.Type)
	return !IsInvalid(ft) && !IsInvalid(t) && !unknownType(ft) && !unknownType(t) && refMismatch(f, ft, t)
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
