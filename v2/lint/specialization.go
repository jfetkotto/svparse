package lint

import (
	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/elab"
	"github.com/jfetkotto/svparse/v2/sema"
)

// specializationKey identifies what an elaborated node looks like to an
// analysis that binds its body (see elab.Node.SpecializationKey): a module
// instantiated fifty times with the same parameters is analysed once.
func specializationKey(n *elab.Node) string { return n.SpecializationKey() }

// specNode is one elaborated node of an instance to analyse: the instance
// itself or a generate block inside it (LRM 27), with the declarations of its
// body and an Instance that binds them with the node's parameters and genvars.
type specNode struct {
	node *elab.Node
	body []ast.Decl
	// params are the parameters and ports of a module's header, which are
	// bound with the instance's values as the body is.
	params []ast.Decl
	inst   *sema.Instance
}

// eachSpecialization calls f for the instances of the design, each with the
// generate blocks inside it (not those of the instances below it), parents
// first. An instance whose specialization key was already analysed is skipped,
// with its blocks: its body binds to the same types and values (LRM 23.10), and
// findings are reported by source position, so it would find the same things.
// This is how slang analyses each canonical instance body once. An instance is
// analysed again when binding the last one with its key read a hierarchical
// name (sema.Instance.UsedHierarchy), which can differ from place to place.
//
// Nodes with no scope or environment, or whose body is in a file not covered,
// are left out of nodes; f is still called for the instance. A rule binds with
// specNode.inst using Query and EvalBound, never Bind, so that what it finds
// does not depend on what was asked before.
func (c *Context) eachSpecialization(f func(owner *elab.Node, nodes []specNode)) {
	c.mustSpecialize()
	if c.Design == nil {
		return
	}
	analysed := map[string]bool{}
	var visit func(owner *elab.Node)
	visit = func(owner *elab.Node) {
		if c.Cancelled() {
			return
		}
		blocks := []*elab.Node{owner}
		var instances []*elab.Node
		var gather func(n *elab.Node)
		gather = func(n *elab.Node) {
			for _, ch := range n.Children {
				if ch.Def != nil {
					instances = append(instances, ch)
				} else {
					blocks = append(blocks, ch)
					gather(ch)
				}
			}
		}
		gather(owner)
		key := specializationKey(owner)
		if key == "" || !analysed[key] {
			var nodes []specNode
			for _, n := range blocks {
				nodes = c.specNodes(nodes, n)
			}
			f(owner, nodes)
			hierarchical := false
			for _, n := range nodes {
				hierarchical = hierarchical || n.inst.UsedHierarchy()
			}
			if key != "" && !hierarchical {
				analysed[key] = true
			}
		}
		for _, in := range instances {
			visit(in)
		}
	}
	for _, top := range c.Design.Tops {
		visit(top)
	}
}

// specNodes appends n to nodes if its body is to be analysed.
func (c *Context) specNodes(nodes []specNode, n *elab.Node) []specNode {
	if n.Scope == nil || n.Env == nil || !c.bodyWanted(n) {
		return nodes
	}
	var body, params []ast.Decl
	if d, ok := n.Decl.(*ast.GenerateBlock); ok {
		body = d.Body
	} else if n.Def != nil {
		if cont, ok := n.Def.Decl.(*ast.Container); ok {
			body = cont.Body
			for i := range cont.Params {
				params = append(params, &cont.Params[i])
			}
			for i := range cont.Ports {
				params = append(params, &cont.Ports[i])
			}
		}
	}
	return append(nodes, specNode{node: n, body: body, params: params, inst: c.instanceFor(n)})
}
