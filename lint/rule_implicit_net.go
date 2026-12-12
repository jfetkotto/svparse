package lint

import (
	"github.com/jfetkotto/svparse/v2/diag"
	"github.com/jfetkotto/svparse/v2/elab"
)

func init() {
	Register(Rule{
		Name:     "implicit-net",
		Clause:   "6.10",
		Doc:      "a net is declared by use: a misspelt name in a port connection or assign silently becomes a wire",
		Severity: diag.Warning,
		Check:    checkImplicitNets,
	})
}

func checkImplicitNets(c *Context) {
	if c.Design == nil {
		return
	}
	c.Design.Walk(func(n *elab.Node) bool {
		if c.Cancelled() {
			return false
		}
		if !c.bodyWanted(n) {
			return true
		}
		for _, net := range n.ImplicitNets {
			c.Report(net.At, "net %q is implicitly declared as a %d-bit wire; declare it, or use `default_nettype none", net.Name, net.Width)
		}
		return true
	})
}
