package elab

import (
	"fmt"

	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/diag"
	"github.com/jfetkotto/svparse/v2/internal/ident"
	"github.com/jfetkotto/svparse/v2/sema"
)

// ifcParams is the value of each overridable parameter of an interface, for a
// virtual interface type or an instance.
type ifcParams struct {
	order  []*sema.Symbol
	values map[*sema.Symbol]sema.Const
	types  map[*sema.Symbol]sema.Type
}

// virtualInterfaceParams checks that what is assigned to a virtual interface
// has its parameter values: a virtual interface "virtual ifc #(...)" holds
// only an instance of ifc with those values, and one of another
// specialization is not assignable to it (LRM 25.9). rhs is another virtual
// interface of the same interface, of type rt, or an instance of it; what is
// not worked out on either side is not compared.
func (c *assignChecker) virtualInterfaceParams(s *sema.Scope, rhs ast.Expr, lt, rt sema.Type) {
	lv, ok := sema.Resolve(lt).(*sema.VirtualInterface)
	if !ok || lv.Interface == "" {
		return
	}
	var have ifcParams
	var what string
	if inst, isInst := c.instanceNode(s, rhs); isInst {
		if inst == nil || !ident.Same(inst.Def.Name, lv.Interface) {
			return
		}
		have, what = instanceParams(inst), "interface "+inst.Def.Name
	} else {
		// Only a variable or argument declared with its type: an interface
		// port's type does not carry what is connected to it (LRM 25.3).
		id, ok := unparen(rhs).(*ast.Ident)
		if !ok {
			return
		}
		if sym := s.Lookup(id.Name).Symbol; sym == nil || sym.Kind != sema.SymVariable && sym.Kind != sema.SymArg {
			return
		}
		rv, ok := sema.Resolve(rt).(*sema.VirtualInterface)
		if !ok || !ident.Same(rv.Interface, lv.Interface) {
			return
		}
		if have, ok = c.typeParams(rv); !ok {
			return
		}
		what = rv.String()
	}
	want, ok := c.typeParams(lv)
	if !ok {
		return
	}
	for _, sym := range want.order {
		if msg, differ := paramDiffers(sym, want, have); differ {
			c.errorf(diag.CodeIncompatibleTypes, "25.9", rhs.Pos(), "cannot assign %s to %s: %s", what, lv, msg)
			return
		}
	}
}

// paramDiffers reports whether parameter sym has different values in a and b,
// with what differs; a value missing from either is not compared.
func paramDiffers(sym *sema.Symbol, a, b ifcParams) (string, bool) {
	if sym.Kind == sema.SymTypeParam {
		ta, oka := a.types[sym]
		tb, okb := b.types[sym]
		if !oka || !okb || sema.IsInvalid(ta) || sema.IsInvalid(tb) || sema.Matches(ta, tb) {
			return "", false
		}
		return fmt.Sprintf("its %s is %s, not %s", sym.Name, tb, ta), true
	}
	va, oka := a.values[sym]
	vb, okb := b.values[sym]
	if !oka || !okb || sameValue(va, vb) {
		return "", false
	}
	return fmt.Sprintf("its %s is %s, not %s", sym.Name, showValue(vb), showValue(va)), true
}

// showValue writes a parameter value as it would be written in the source.
func showValue(v sema.Const) string {
	if v.Kind == sema.ConstInt {
		if x, ok := v.Int64(); ok {
			return fmt.Sprint(x)
		}
	}
	return v.String()
}

// sameValue compares two parameter values; integers by value, as an override
// and a default need not have the same width.
func sameValue(a, b sema.Const) bool {
	if a.Kind == sema.ConstInt && b.Kind == sema.ConstInt {
		x, okx := a.Int64()
		y, oky := b.Int64()
		if okx && oky {
			return x == y
		}
	}
	return a.Identical(b)
}

// typeParams is the parameter values of virtual interface type vi: its
// overrides, and the defaults worked out with them, as an instance's are
// (evalParams).
func (c *assignChecker) typeParams(vi *sema.VirtualInterface) (ifcParams, bool) {
	params, types, ok := vi.Overrides()
	if !ok {
		return ifcParams{}, false
	}
	def, ok := c.e.comp.Lookup(vi.Interface)
	if !ok || def.Kind != sema.DefInterface {
		return ifcParams{}, false
	}
	scope, ok := c.e.model.DefinitionScope(def)
	if !ok {
		return ifcParams{}, false
	}
	env := c.e.newEnv(params, nil, types)
	out := ifcParams{values: map[*sema.Symbol]sema.Const{}, types: map[*sema.Symbol]sema.Type{}}
	for _, sym := range paramSymbols(scope) {
		if sema.ParamIsLocal(sym) {
			continue
		}
		out.order = append(out.order, sym)
		if sym.Kind == sema.SymTypeParam {
			t, ok := types[sym]
			if !ok {
				decl, isParam := sym.Decl.(*ast.Parameter)
				if !isParam || decl.DefaultExpr == nil {
					continue
				}
				var ds []diag.Diagnostic
				t, ds = c.e.model.NewInstance(env).ResolveTypeExpr(sym.Scope, decl.DefaultExpr)
				if len(ds) != 0 {
					continue
				}
			}
			if env.Types == nil {
				env.Types = map[*sema.Symbol]sema.Type{}
			}
			env.Types[sym] = t
			out.types[sym] = t
			continue
		}
		if v, ds := c.e.model.ParamValue(sym, env); len(ds) == 0 && !v.Invalid() {
			out.values[sym] = v
		}
	}
	return out, true
}

// instanceNode is the node of the instance rhs names, below the one being
// checked. isInst is false if rhs does not name an instance; the node is nil
// if it does but the node is not found, or not only one.
func (c *assignChecker) instanceNode(s *sema.Scope, rhs ast.Expr) (node *Node, isInst bool) {
	id, ok := unparen(rhs).(*ast.Ident)
	if !ok {
		return nil, false
	}
	sym := s.Lookup(id.Name).Symbol
	if sym == nil || sym.Kind != sema.SymInstance {
		return nil, false
	}
	if c.node == nil {
		return nil, true
	}
	var found *Node
	count := 0
	var look func(n *Node)
	look = func(n *Node) {
		for _, ch := range n.Children {
			switch {
			case ch.Kind == KindInstance && ch.Decl == sym.Decl && ident.SamePath(ch.Name, id.Name):
				found, count = ch, count+1
			case ch.Kind == KindBlock:
				look(ch)
			}
		}
	}
	look(c.node)
	if count != 1 || found.Def == nil {
		return nil, true
	}
	return found, true
}

// instanceParams is the parameter values of instance node n.
func instanceParams(n *Node) ifcParams {
	out := ifcParams{values: map[*sema.Symbol]sema.Const{}, types: map[*sema.Symbol]sema.Type{}}
	for _, p := range n.Params {
		if p.Local || !p.Valid {
			continue
		}
		out.order = append(out.order, p.Sym)
		if p.IsType {
			out.types[p.Sym] = p.TypeValue
		} else {
			out.values[p.Sym] = p.Value
		}
	}
	return out
}
