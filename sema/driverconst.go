package sema

import (
	"slices"
	"strings"

	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/internal/ident"
)

// Which expressions are constant ones (LRM 11.2.1), so that a select by them is part of
// the longest static prefix (LRM 11.5.3) and a loop they control has values that can be
// worked out. It is read from the names in them: one that is constant and that constant
// evaluation has no value for is not known, which is not to say that it varies.

// constancy is what is known of that, in order: that of an expression is the last of
// those of its parts.
type constancy uint8

const (
	// isConstant: it is one.
	isConstant constancy = iota
	// maybeConst: it names something that only an instance knows.
	maybeConst
	// notFound: it names something that is not found, which is reported, or is a member of
	// that. No instance knows more.
	notFound
	// isVarying: it has a value only as the design runs.
	isVarying
)

// staticIndex reports whether e, an index written in s, is or may be a constant
// expression. A missing one is, as there is nothing more to report. The variables of
// for and foreach loops count as constant here (see driverloops.go).
func (c *checker) staticIndex(s *Scope, e ast.Expr) bool {
	return e == nil || c.constancyOf(s, e, nil) != isVarying
}

// constWalk is what constancyOf keeps on the way.
type constWalk struct {
	// free are the names that stand for what is judged by itself: the formals of a let,
	// the iterator of a with clause.
	free []string
	// seen holds the functions and lets that were looked at. What was found of one is in
	// the result by then, and those that call others twice are not followed twice as often
	// at each step.
	seen map[*Symbol]bool
}

func (w *constWalk) isFree(name string) bool {
	return w != nil && slices.ContainsFunc(w.free, func(f string) bool { return ident.Same(f, name) })
}

// inside is w in the body of sym, or nil if it was there already.
func (w *constWalk) inside(sym *Symbol, free []string) *constWalk {
	in := &constWalk{free: free}
	if w != nil && w.seen != nil {
		in.seen = w.seen
	} else {
		in.seen = map[*Symbol]bool{}
	}
	if in.seen[sym] {
		return nil
	}
	in.seen[sym] = true
	return in
}

// constancyOf is that of e, written in s.
func (c *checker) constancyOf(s *Scope, e ast.Expr, w *constWalk) constancy {
	k := isConstant
	ast.Inspect(e, func(n ast.Node) bool {
		if k == isVarying {
			return false
		}
		switch n := n.(type) {
		case *ast.Ident:
			k = max(k, c.constantName(s, n, w))
			return false
		case *ast.ScopedName:
			k = max(k, c.constantScoped(s, n))
			return false
		case *ast.MemberSelect:
			k = max(k, c.constantMember(s, n, w))
			return false
		case *ast.Call:
			k = max(k, c.constantCall(s, n, w))
			return false
		case *ast.TypeRef, *ast.TypeExpr:
			return false // "type(v)" does not evaluate v (LRM 6.23)
		case *ast.PatternItem:
			// The key names a member or an element (LRM 10.9).
			if n.Value != nil {
				k = max(k, c.constancyOf(s, n.Value, w))
			}
			return false
		case *ast.This, *ast.Super, *ast.New, *ast.NewArray, *ast.AssignExpr, *ast.IncDec:
			k = isVarying
		case *ast.BadExpr:
			k = max(k, notFound)
		}
		return true
	})
	return k
}

func (c *checker) constantName(s *Scope, id *ast.Ident, w *constWalk) constancy {
	if w.isFree(id.Name) {
		return isConstant
	}
	if strings.HasPrefix(id.Name, "$") {
		return c.constantSystem(s, id.Name, nil, w) // "$time"
	}
	sym := s.Lookup(id.Name).Symbol
	if sym == nil {
		return isConstant // not declared, an error of its own
	}
	switch sym.Kind {
	case SymParameter, SymEnumMember, SymGenvar, SymTypeParam, SymTypedef, SymLoopVar:
		return isConstant
	case SymLet:
		return c.constantLet(sym, w)
	}
	if loopVariable(sym) {
		return isConstant
	}
	return isVarying
}

func (c *checker) constantScoped(s *Scope, n *ast.ScopedName) constancy {
	path, ok := scopedPath(n)
	if !ok {
		return maybeConst
	}
	sym := s.LookupQualifiedAt(path, n.Pos()).Symbol
	switch {
	case sym == nil:
		return notFound
	case sym.Kind == SymLet:
		return c.constantLet(sym, nil)
	case neverConstant(sym):
		return isVarying
	}
	return isConstant
}

// constantMember is that of "x.m", a member, a method called without parentheses, or a
// name in an instance or behind an interface port.
func (c *checker) constantMember(s *Scope, n *ast.MemberSelect, w *constWalk) constancy {
	path, isPath := dottedPath(n)
	if isPath && !w.isFree(path[0]) {
		if port := s.Lookup(path[0]).Symbol; port != nil && port.Kind == SymPort && port.Port != nil && c.m.interfacePort(port.Port) {
			sym, _ := c.calledThrough(s, path)
			switch {
			case port.Port.Type.Name == "interface":
				return maybeConst // what it is connected to says (LRM 25.3.3)
			case sym == nil:
				// Not found, or a member of something in it.
				return c.constantMethod(s, n.X, n.Member)
			}
			return c.constantElsewhere(sym)
		}
		if sym, ok := c.calledThrough(s, path); ok && sym != nil {
			return c.constantElsewhere(sym)
		}
	}
	if k := c.constancyOf(s, n.X, w); k != isVarying {
		if isPath && !w.isFree(path[0]) && s.Lookup(path[0]).Symbol == nil {
			return maybeConst // it may be found upward (LRM 23.8)
		}
		return k
	}
	if _, isName := unparen(n.X).(*ast.Ident); isName {
		// A parameter is the same one through a handle that varies.
		be, _ := c.ask().Query(s, n.X)
		if be != nil {
			switch t := Resolve(be.Type()).(type) {
			case *VirtualInterface:
				if sym := c.memberOfElement(t.Interface, n.Member); sym != nil {
					return c.constantElsewhere(sym)
				}
			case *Class:
				if m, _ := c.ask().Query(s, n); m != nil {
					if m, ok := m.(*BMember); ok && m.Sym != nil {
						return c.constantElsewhere(m.Sym)
					}
				}
			}
		}
	}
	return c.constantMethod(s, n.X, n.Member)
}

// constantElsewhere is that of sym, something of an instance or interface.
func (c *checker) constantElsewhere(sym *Symbol) constancy {
	if sym.Kind == SymParameter || sym.Kind == SymEnumMember {
		return isConstant
	}
	return isVarying
}

// constantMethod is that of "x.m" with an x that varies. A built-in method whose value
// does not depend on that of what it is called on is constant all the same (LRM 11.2.1).
// Of an x that is not found, or of a type or an interface that is not, m may be a parameter:
// that x is not found is reported, and more is not known.
func (c *checker) constantMethod(s *Scope, x ast.Expr, method string) constancy {
	be, _ := c.ask().Query(s, x)
	if be == nil || IsInvalid(be.Type()) {
		return notFound
	}
	if v, ok := Resolve(be.Type()).(*VirtualInterface); ok {
		if _, ok := c.m.comp.Lookup(v.Interface); !ok {
			return notFound
		}
	}
	switch method {
	case "num", "first", "last", "size":
	default:
		return isVarying
	}
	switch Resolve(be.Type()).(type) {
	case *Enum:
		if method != "size" {
			return isConstant // LRM 6.19.5
		}
	case *UnpackedArray:
		if method == "size" {
			// The LRM gives it to those that are dynamic alone (LRM 7.5.2, 7.9.1, 7.10.2.1).
			// Where it is taken for others it is what $size gives.
			return isConstant
		}
	case *TypeParam:
		return maybeConst
	}
	return isVarying
}

func (c *checker) constantCall(s *Scope, n *ast.Call, w *constWalk) constancy {
	if n.Constraints != nil {
		return isVarying // randomize
	}
	k := isConstant
	switch f := n.Func.(type) {
	case *ast.Ident:
		if strings.HasPrefix(f.Name, "$") {
			return c.constantSystem(s, f.Name, n.Args, w)
		}
		k = c.constantSubroutine(s.Lookup(f.Name).Symbol, w)
	case *ast.ScopedName:
		path, ok := scopedPath(f)
		if !ok {
			return maybeConst
		}
		k = c.constantSubroutine(s.LookupQualifiedAt(path, f.Pos()).Symbol, w)
	case *ast.MemberSelect:
		k = c.constantMember(s, f, w)
		if n.With != nil {
			// The iterator has the name of the argument, or "item" (LRM 7.12).
			in := constWalk{free: []string{"item"}}
			if w != nil {
				in.free, in.seen = append(in.free, w.free...), w.seen
			}
			for _, a := range n.Args {
				if id, ok := a.(*ast.Ident); ok {
					in.free = append(in.free, id.Name)
				}
			}
			return max(k, c.constancyOf(s, n.With, &in))
		}
	default:
		return isVarying
	}
	for _, a := range n.Args {
		if k == isVarying {
			break
		}
		if a != nil {
			k = max(k, c.constancyOf(s, a, w))
		}
	}
	return k
}

// constantSystem is that of a call of the system function name. Those that are none of
// the constant ones vary, a user-defined one among them.
func (c *checker) constantSystem(s *Scope, name string, args []ast.Expr, w *constWalk) constancy {
	if typeQueries[name] {
		return c.constantQuery(s, name, args, w)
	}
	if name == "$timeunit" || name == "$timeprecision" {
		return isConstant // the argument is a name (LRM 20.4.1)
	}
	if !constantFunctions[name] {
		return isVarying
	}
	k := isConstant
	for _, a := range args {
		if a != nil {
			k = max(k, c.constancyOf(s, a, w))
		}
	}
	return k
}

// constantFunctions are the system functions that are constant with constant arguments
// (LRM 11.2.1), besides those that take a type or a name: of conversion (LRM 20.5, and
// $signed and $unsigned, LRM 11.7), mathematical (LRM 20.8) and of bit vectors (LRM
// 20.9), and $sformatf (LRM 21.3.3).
var constantFunctions = map[string]bool{
	"$signed": true, "$unsigned": true, "$rtoi": true, "$itor": true, "$realtobits": true, "$bitstoreal": true,
	"$shortrealtobits": true, "$bitstoshortreal": true,
	"$clog2": true, "$ln": true, "$log10": true, "$exp": true, "$sqrt": true, "$pow": true, "$floor": true, "$ceil": true,
	"$sin": true, "$cos": true, "$tan": true, "$asin": true, "$acos": true, "$atan": true, "$atan2": true, "$hypot": true,
	"$sinh": true, "$cosh": true, "$tanh": true, "$asinh": true, "$acosh": true, "$atanh": true,
	"$countbits": true, "$countones": true, "$onehot": true, "$onehot0": true, "$isunknown": true,
	"$sformatf": true, "$psprintf": true,
}

// constantQuery is that of a call of a function that asks for the type of its first
// argument, which may be a variable: the size of one that is dynamic varies (LRM 20.6.2,
// 20.7).
func (c *checker) constantQuery(s *Scope, name string, args []ast.Expr, w *constWalk) constancy {
	k := isConstant
	for i, a := range args {
		if i > 0 && a != nil {
			k = max(k, c.constancyOf(s, a, w))
		}
	}
	switch name {
	case "$typename", "$isunbounded", "$dimensions", "$unpacked_dimensions":
		return k
	}
	if k == isVarying || len(args) == 0 || args[0] == nil {
		return k
	}
	first := c.constancyOf(s, args[0], w)
	if first != isVarying {
		return max(k, first)
	}
	be, _ := c.ask().Query(s, args[0])
	if be == nil {
		return maybeConst
	}
	t := be.Type()
	if name == "$bits" {
		if variesInSize(t, 0, &typeMemo[Type, bool]{}) {
			return isVarying
		}
		return k
	}
	dims, _, fixed, _ := dimensionsOf(t)
	if fixed || IsInvalid(t) {
		return k
	}
	dim := int64(1)
	if len(args) > 1 && args[1] != nil {
		var ok bool
		if dim, ok = c.evalIndex(s, args[1], nil); !ok {
			return maybeConst
		}
	}
	if dim > int64(len(dims)) {
		return isVarying
	}
	return k
}

// variesInSize reports whether values of type t may have different numbers of bits (LRM
// 6.24.3).
func variesInSize(t Type, depth int, memo *typeMemo[Type, bool]) bool {
	if depth > maxDepth {
		return false
	}
	switch u := Resolve(t).(type) {
	case *DynamicArray, *Queue, *AssocArray:
		return true
	case *UnpackedArray:
		return variesInSize(u.Elem, depth+1, memo)
	case *Struct:
		if varies, ok := memo.get(u); ok {
			return varies
		}
		return memo.put(u, slices.ContainsFunc(u.Members, func(m Member) bool { return variesInSize(m.Type, depth+1, memo) }))
	default:
		return u == String
	}
}

// constantSubroutine is that of a call of sym with constant arguments.
func (c *checker) constantSubroutine(sym *Symbol, w *constWalk) constancy {
	switch {
	case sym == nil:
		return isConstant // as in constantName
	case sym.Kind == SymLet:
		return c.constantLet(sym, w)
	case sym.Kind != SymFunction || c.readsOutside(sym, w):
		return isVarying
	}
	return isConstant
}

// constantLet is that of a use of the let sym with constant arguments, which its body
// stands for (LRM 11.12).
func (c *checker) constantLet(sym *Symbol, w *constWalk) constancy {
	l, ok := sym.Decl.(*ast.Let)
	if !ok || l.Body == nil || sym.Scope == nil {
		return maybeConst
	}
	free := make([]string, len(l.Ports))
	for i := range l.Ports {
		free[i] = l.Ports[i].Name
	}
	in := w.inside(sym, free)
	if in == nil {
		return isConstant
	}
	k := c.constancyOf(sym.Scope, l.Body, in)
	for i := range l.Ports {
		if d := l.Ports[i].DefaultExpr; d != nil {
			k = max(k, c.constancyOf(sym.Scope, d, &constWalk{seen: in.seen}))
		}
	}
	return k
}

// readsOutside reports whether a call of the function fn is never constant (LRM
// 13.4.3): it is imported, names a variable or net declared outside it, or calls a
// function of that kind or a system function that varies.
func (c *checker) readsOutside(fn *Symbol, w *constWalk) bool {
	decl, ok := fn.Decl.(*ast.Function)
	if !ok || fn.Child == nil {
		return false
	}
	if decl.DPIImport {
		return true
	}
	if is, ok := c.m.reading.Load(fn); ok {
		return is.(bool)
	}
	first := w == nil || w.seen == nil
	in := w.inside(fn, nil)
	if in == nil {
		return false
	}
	reads := c.namesOutside(fn, decl, in)
	switch {
	case reads:
		c.m.reading.Store(fn, true)
	case first:
		for f := range in.seen { // none of those it comes to does either
			c.m.reading.Store(f, false)
		}
	}
	return reads
}

// namesOutside is readsOutside of what is written in fn.
func (c *checker) namesOutside(fn *Symbol, decl *ast.Function, in *constWalk) bool {
	reads := false
	for _, st := range decl.Stmts {
		walkScoped(c, fn.Child, st, func(s *Scope, n ast.Node) {
			if reads {
				return
			}
			switch n := n.(type) {
			case *ast.Ident:
				sym := s.Lookup(n.Name).Symbol
				reads = varyingFunctions[n.Name] || sym != nil && (sym.Kind == SymVariable || sym.Kind == SymNet || sym.Kind == SymPort) && !inScope(sym.Scope, fn.Child)
			case *ast.ScopedName:
				sym := scopedSymbol(s, n)
				reads = sym != nil && (sym.Kind == SymVariable || sym.Kind == SymNet)
			case *ast.Call:
				if sym := calledByName(s, n); sym != nil {
					reads = c.readsOutside(sym, in)
				}
			}
		})
	}
	return reads
}

// scopedSymbol is what n, written in s, names, or nil.
func scopedSymbol(s *Scope, n *ast.ScopedName) *Symbol {
	path, ok := scopedPath(n)
	if !ok {
		return nil
	}
	return s.LookupQualifiedAt(path, n.Pos()).Symbol
}

// calledByName is the function that n, written in s, calls by a simple name or by that
// of a package or class, or nil.
func calledByName(s *Scope, n *ast.Call) *Symbol {
	var sym *Symbol
	switch f := n.Func.(type) {
	case *ast.Ident:
		sym = s.Lookup(f.Name).Symbol
	case *ast.ScopedName:
		sym = scopedSymbol(s, f)
	}
	if sym != nil && sym.Kind != SymFunction {
		return nil
	}
	return sym
}

// readsStatic reports whether one of es, written in s, names a static variable of a class
// or calls a function that does. Constant evaluation has a value for one, that which a
// constant function would find (see staticValue), and there it is another as the design
// runs.
func (c *checker) readsStatic(s *Scope, es ...ast.Expr) bool {
	reads := false
	for _, e := range es {
		if e == nil {
			continue
		}
		ast.Inspect(e, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.ScopedName:
				sym := scopedSymbol(s, n)
				reads = reads || sym != nil && sym.Kind == SymVariable
			case *ast.MemberSelect:
				if _, isName := n.X.(*ast.Ident); !isName {
					return true
				}
				be, _ := c.ask().Query(s, n)
				m, ok := be.(*BMember)
				reads = reads || ok && m.Sym != nil && isProperty(m.Sym) && isStaticProperty(m.Sym)
			case *ast.Call:
				if sym := calledByName(s, n); sym != nil {
					reads = reads || c.readsOutside(sym, nil)
				}
			}
			return !reads
		})
	}
	return reads
}
