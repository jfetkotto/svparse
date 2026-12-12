package sema

import (
	"strings"

	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/diag"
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
	fail := func(at ast.Position, format string, args ...any) {
		reported = true
		b.errorf(diag.CodeArgumentCount, at, format, args...)
	}
	named, tooMany := false, false
	for i, a := range e.Args {
		switch a := a.(type) {
		case *ast.NamedArg:
			named = true
			k := formalIndex(formals, a.Name)
			switch {
			case k < 0:
				fail(a.Pos(), "%q has no argument %q", sym.Name, a.Name)
			case given[k]:
				fail(a.Pos(), "argument %q of %q is given more than once", a.Name, sym.Name)
			default:
				given[k] = a.Value != nil
			}
		case *ast.Empty:
			if named {
				fail(a.Pos(), "a positional argument of %q follows a named one", sym.Name)
			} else if i >= len(formals) && !tooMany {
				tooMany = true
				fail(a.Pos(), "%q takes %d arguments, %d given", sym.Name, len(formals), len(e.Args))
			}
		default:
			switch {
			case named:
				fail(a.Pos(), "a positional argument of %q follows a named one", sym.Name)
			case i >= len(formals):
				if !tooMany {
					tooMany = true
					fail(a.Pos(), "%q takes %d arguments, %d given", sym.Name, len(formals), len(e.Args))
				}
			default:
				given[i] = true
			}
		}
	}
	var missing []string
	for k, f := range formals {
		// The tokens say a default is written even when its expression did
		// not parse.
		//lint:ignore SA1019 Default is the only record of an unparsed default
		if !given[k] && f.DefaultExpr == nil && len(f.Default) == 0 {
			missing = append(missing, f.Name)
		}
	}
	if len(missing) > 0 && !reported {
		b.errorf(diag.CodeArgumentCount, e.Pos(), "call of %q leaves argument %s without a value", sym.Name, strings.Join(missing, ", "))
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
		value := a
		switch v := a.(type) {
		case *ast.NamedArg:
			if k := formalIndex(formals, v.Name); k >= 0 {
				f = &formals[k]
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
			b.errorf(diag.CodeInvalidExpression, value.Pos(), "the %s argument %q of %q takes a variable (LRM 13.5)", f.Direction, f.Name, sym.Name)
			continue
		}
		if f.Direction != ast.DirRef {
			continue
		}
		if id, ok := unparen(value).(*ast.Ident); ok {
			if s := b.scope.Lookup(id.Name).Symbol; s != nil && isNetSymbol(s) {
				b.errorf(diag.CodeInvalidExpression, value.Pos(), "the ref argument %q of %q takes a variable, but %q is a net (LRM 13.5.2)", f.Name, sym.Name, id.Name)
				continue
			}
		}
		if f.Type.Name == "" || sym.Scope == nil {
			continue
		}
		ft, _ := b.m.ResolveType(sym.Scope, &f.Type)
		x := b.bindSelf(value)
		if ft == nil || x == nil || IsInvalid(ft) || IsInvalid(x.Type()) || unknownType(ft) || unknownType(x.Type()) || isTypeParam(Resolve(ft)) || isTypeParam(Resolve(x.Type())) {
			continue
		}
		if len(f.UnpackedDims) == 0 && IsIntegral(ft) && IsIntegral(x.Type()) && !Equivalent(ft, x.Type()) {
			b.errorf(diag.CodeIncompatibleTypes, value.Pos(), "the ref argument %q of %q is %s, but %s was given (LRM 13.5.2)", f.Name, sym.Name, ft, x.Type())
		}
	}
}

func formalIndex(formals []ast.Arg, name string) int {
	for k := range formals {
		if formals[k].Name == name {
			return k
		}
	}
	return -1
}
