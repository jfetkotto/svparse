package elab

import (
	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/diag"
	"github.com/jfetkotto/svparse/v2/sema"
)

// unresolved keeps the instances of an instantiation whose module is defined
// nowhere as black boxes: one KindUnresolved node per element, carrying the
// overrides and connections as written.
func (e *elaborator) unresolved(n *Node, sc *sema.Scope, inst *ast.Instantiation) {
	var ovs []Override
	for i := range inst.ParamOverrides {
		po := &inst.ParamOverrides[i]
		ovs = append(ovs, Override{Name: po.Name, Expr: po.ValueExpr})
	}
	for i := range inst.Instances {
		if e.cancelled() {
			return
		}
		in := &inst.Instances[i]
		ports := e.unresolvedPorts(n, sc, in)
		els, _ := e.elements(n, sc, in)
		for _, el := range els {
			if !e.reserve(in.Pos()) {
				return
			}
			n.Children = append(n.Children, &Node{
				Kind:       KindUnresolved,
				Name:       el.name,
				Parent:     n,
				Decl:       in,
				ModuleName: inst.ModuleType,
				Overrides:  ovs,
				Ports:      append([]PortBinding(nil), ports...),
			})
		}
	}
}

// unresolvedPorts lists the connections of an instance of an unknown module in
// the order written. There is no port to type them by, so nothing is bound;
// a bare undeclared name is still an implicit net of the parent (LRM 6.10).
func (e *elaborator) unresolvedPorts(n *Node, sc *sema.Scope, in *ast.Instance) []PortBinding {
	var out []PortBinding
	for i := range in.Connections {
		c := &in.Connections[i]
		if c.Wildcard {
			continue
		}
		b := PortBinding{Name: c.Name, ExprType: sema.Invalid}
		switch {
		case c.Implicit:
			id := &ast.Ident{Name: c.Name}
			id.SetPos(c.Pos())
			b.Kind, b.Expr = ConnImplicit, id
		case c.ConnExpr == nil:
			b.Omitted = c.Name == ""
		case c.Name == "":
			b.Kind, b.Expr = ConnPositional, c.ConnExpr
		default:
			b.Kind, b.Expr = ConnNamed, c.ConnExpr
		}
		if id, ok := b.Expr.(*ast.Ident); ok && sc.Lookup(id.Name).Symbol == nil &&
			e.siblingInterface(n, id.Name) == nil && findInterfaceArray(n, id.Name) == nil {
			if e.noImplicitNets(n) {
				e.errorf(diag.CodeUndeclared, "6.10, 22.8", id.Pos(), "%q is not declared (`default_nettype none)", id.Name)
			} else {
				n.ImplicitNets = append(n.ImplicitNets, ImplicitNet{Name: id.Name, At: id.Pos(), Width: 1})
			}
		}
		out = append(out, b)
	}
	return out
}
