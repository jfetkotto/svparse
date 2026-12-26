package sema

import (
	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/svint"
)

// Values in the name check's probe (see specProbe). It is after what holds
// whatever values the parameters are given, and a class's defaults are only
// some values, perhaps ones it is never used with. So nothing is decided by a
// value that may differ: of an expression, what is always evaluated is
// followed, and unless its value is the same for all parameters, another of
// its type stands in for it.

// probeKey is a parameter as one environment has it.
type probeKey struct {
	env *Env
	sym *Symbol
}

// probeValue is eval for the probe. varies is set if the value is a stand-in.
func (b *binder) probeValue(be BoundExpr) (c Const, varies, ok bool) {
	p := b.probing()
	if varies, ok = b.probeOperands(be); !ok {
		return Const{}, varies, false
	}
	if varies {
		return standIn(be.Type()), true, true
	}
	p.plain = true
	defer func() { p.plain = false }()
	c, ok = b.evalText(be)
	return c, false, ok
}

// standIn is some value of type t. One that is no number or string has no
// value that a type could need.
func standIn(t Type) Const {
	switch r := Resolve(t); {
	case IsReal(r):
		return realConst(1)
	case r == String:
		return strConst("1")
	case IsIntegral(r):
		return intConst(svint.FromInt64(widthOf(r), 1))
	}
	return Const{Kind: ConstUnbounded}
}

// probeOperands follows what evaluating be always needs. Only "&&", "||", "->"
// and "?:" leave an operand out (LRM 11.3.5), and a type query such as $bits
// does not evaluate its argument (LRM 20.6.2). What the body of a function
// needs depends on its arguments, so it is not followed. varies is set if the
// value of be may depend on a parameter, and ok is not if something it needs
// has no value.
func (b *binder) probeOperands(be BoundExpr) (varies, ok bool) {
	ok = true
	all := func(list ...BoundExpr) {
		for _, e := range list {
			if e != nil {
				v, k := b.probeOperands(e)
				varies, ok = varies || v, ok && k
			}
		}
	}
	switch n := be.(type) {
	case *BLiteral:
	case *BName:
		_, ok = b.evalName(n)
		varies = n.Sym == nil || n.Sym.Kind != SymParameter || n.Spec != nil || n.Via != nil || b.probing().varies[probeKey{b.environment(), n.Sym}]
	case *BUnary:
		all(n.X)
	case *BBinary:
		all(n.X)
		switch n.Op {
		case "&&", "||", "->":
			varies = true
		default:
			all(n.Y)
		}
	case *BCond:
		all(n.Cond)
		varies = true
	case *BConcat:
		all(n.Elems...)
	case *BStream:
		all(n.Elems...)
	case *BArrayConcat:
		all(n.Elems...)
	case *BReplicate:
		all(n.Count)
		all(n.Elems...)
	case *BIndex:
		all(n.X, n.Index)
	case *BPartSelect:
		all(n.X, n.Left, n.Right)
	case *BMember:
		all(n.X)
	case *BAssignPattern:
		all(n.Items...)
	case *BCast:
		all(n.X)
	case *BInside:
		all(n.X)
		all(n.Ranges...)
	case *BRange:
		all(n.Lo, n.Hi)
	case *BCall:
		varies = n.Sym != nil || n.Method != "" || typeQueries[n.Name]
		if n.Method == "" && !typeQueries[n.Name] {
			all(n.Args...)
		}
	case *BTypeRef:
	case *BBad:
		return true, false
	default:
		varies = true
	}
	return varies, ok
}

// probeParamValue is paramValue for the probe, for a parameter without a value
// in env yet. The model keeps none of what it finds.
func (b *binder) probeParamValue(p *specProbe, env *Env, sym *Symbol) (c Const, ok bool) {
	decl, ok := sym.Decl.(*ast.Parameter)
	if !ok || env.active[sym] || p.failed[probeKey{env, sym}] {
		return Const{}, false
	}
	env.active[sym] = true
	defer func() {
		delete(env.active, sym)
		if !ok {
			p.failed[probeKey{env, sym}] = true
		}
	}()
	varies := true
	if ov, ok := env.Params[sym]; ok {
		c = ov
		if decl.Type.Name != "" || len(decl.Type.PackedDims) > 0 || decl.Type.Signed || decl.Type.Unsigned {
			c = b.conv(ov, b.typeOfSymbol(sym))
		}
	} else if p.leaves(env, sym) {
		c = standIn(b.typeOfSymbol(sym))
	} else {
		if decl.DefaultExpr == nil {
			return Const{}, false
		}
		if !ParamIsLocal(sym) {
			if !p.follow(probeRef{sym: sym, from: p.sites[env], value: true}, true) {
				return Const{}, false
			}
			defer p.done()
		}
		info := b.paramBound(sym, decl)
		if info.bound == nil {
			return Const{}, false
		}
		if c, varies, ok = b.probeValue(info.bound); !ok {
			return Const{}, false
		}
		c = b.convAssign(c, info.typ)
	}
	env.cache[sym] = c
	if varies || !ParamIsLocal(sym) {
		p.varies[probeKey{env, sym}] = true
	}
	return c, true
}

// probeScope is a class as one environment has it.
type probeScope struct {
	env *Env
	cs  *Scope
}

// gives says that env is made from a "#(...)" of the class with scope cs, so
// that a parameter it has no value for is left at its default.
func (p *specProbe) gives(env *Env, cs *Scope) {
	if p != nil {
		p.given[probeScope{env, cs}] = true
	}
}

// leaves reports whether nothing says what sym is in env, a parameter that can
// be given a value: its default need not be the one used, and is not looked
// at. That is noted, as a reference that leaves sym out does need it.
func (p *specProbe) leaves(env *Env, sym *Symbol) bool {
	if p == nil || ParamIsLocal(sym) || p.given[probeScope{env, sym.Scope}] {
		return false
	}
	p.left[sym] = true
	return true
}
