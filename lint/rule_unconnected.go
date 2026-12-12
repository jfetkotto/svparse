package lint

import (
	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/diag"
	"github.com/jfetkotto/svparse/v2/elab"
)

func init() {
	Register(Rule{
		Name:     "unconnected-input",
		Clause:   "23.3.2",
		Doc:      "an instance leaves an input port with no default value out of its connection list, and no `unconnected_drive pulls it: the input floats",
		Severity: diag.Error,
		Check:    func(c *Context) { checkUnconnected(c, inputOmitted) },
	})
	Register(Rule{
		Name:     "unconnected-input-explicit",
		Clause:   "23.3.2.2, 22.9",
		Doc:      "an instance connects an input port to nothing with .port(): the input floats, or is pulled by `unconnected_drive, and a default value is not used",
		Severity: diag.Warning,
		Check:    func(c *Context) { checkUnconnected(c, inputExplicit) },
	})
	Register(Rule{
		Name:     "unconnected-input-default",
		Clause:   "23.2.2.4, 22.9",
		Doc:      "an instance leaves out an input port that has a default value, which the port then takes, or that `unconnected_drive pulls",
		Severity: diag.Info,
		Check:    func(c *Context) { checkUnconnected(c, inputDefaulted) },
	})
	Register(Rule{
		Name:     "unconnected-output",
		Clause:   "23.3.2",
		Doc:      "an instance leaves an output or inout port out of its connection list; write .port() to leave one open on purpose",
		Severity: diag.Warning,
		Check:    func(c *Context) { checkUnconnected(c, outputOmitted) },
	})
}

// unconnectedKind is the form of unconnected port one rule reports.
type unconnectedKind uint8

const (
	inputOmitted   unconnectedKind = iota // left out, no default or pull: floats
	inputExplicit                         // ".d()": floats or is pulled, even with a default
	inputDefaulted                        // left out, takes its default or is pulled
	outputOmitted                         // left out (".q()" is deliberate)
)

// checkUnconnected reports the ports an instantiation does not connect.
//
// Every unconnected input is reported, by one of three rules, so that what the
// port ends up holding is never a surprise: one left out with no default value
// floats and is almost always a mistake (error); one written ".d()" floats on
// purpose, and does so even when the port has a default, since a default only
// applies to a port the instance leaves out (warning; LRM 23.2.2.4, 23.3.2.2);
// one left out that has a default takes it (info). Under `unconnected_drive
// (LRM 22.9) the inputs of a module declared there are pulled to 0 or 1
// instead of floating, so one left out is reported as info as a default is (a
// default still wins), and ".d()" says what it is pulled to. An output has a legitimate
// way to be left unused, ".q()", so only an output that is not mentioned at
// all is reported: that is the mistake of forgetting it. An inout port follows
// the output rule. A port that ".*" or ".p" connects is connected, and one
// ".*" finds no signal for counts as left out. An instance in a loop or an
// array is elaborated many times but written once, so each finding is
// reported once per source position.
func checkUnconnected(c *Context, kind unconnectedKind) {
	if c.Design == nil {
		return
	}
	type key struct {
		at   ast.Position
		port string
	}
	seen := map[key]bool{}
	c.Design.Walk(func(n *elab.Node) bool {
		if c.Cancelled() {
			return false
		}
		in, ok := n.Decl.(*ast.Instance)
		if !ok || n.Def == nil || !c.siteWanted(n) {
			return true
		}
		for _, b := range n.Ports {
			if b.Kind != elab.ConnNone || b.Interface != nil {
				continue
			}
			def, pull := portDefault(b), pulled(n)
			var want bool
			switch kind {
			case inputOmitted:
				want = b.Direction == ast.DirInput && b.Omitted && def == nil && pull == ""
			case inputExplicit:
				want = b.Direction == ast.DirInput && !b.Omitted
			case inputDefaulted:
				want = b.Direction == ast.DirInput && b.Omitted && (def != nil || pull != "")
			case outputOmitted:
				want = b.Direction != ast.DirInput && b.Omitted
			}
			if !want {
				continue
			}
			k := key{in.Pos(), b.Name}
			if seen[k] {
				continue
			}
			seen[k] = true
			var related []diag.Related
			if b.Port != nil && b.Port.Decl != nil {
				related = []diag.Related{{Range: b.Port.Decl.Pos(), Message: "the port"}}
			}
			missing := "is not connected"
			if hasWildcard(in) {
				missing = "is not connected (.* found no signal named " + b.Name + ")"
			}
			holds := "floats (z)"
			if pull != "" {
				holds = "is pulled to " + pull[len(pull)-1:] + " by `unconnected_drive " + pull
			}
			switch kind {
			case inputOmitted:
				c.ReportRelated(in.Pos(), related, "input port %q of %q %s, so it floats (z)", b.Name, n.Def.Name, missing)
			case inputExplicit:
				if def != nil {
					c.ReportRelated(in.Pos(), related, "input port %q of %q is left open with .%s(), so it %s: its default %s is not used", b.Name, n.Def.Name, b.Name, holds, ast.ExprString(def))
				} else {
					c.ReportRelated(in.Pos(), related, "input port %q of %q is left open with .%s(), so it %s", b.Name, n.Def.Name, b.Name, holds)
				}
			case inputDefaulted:
				if def != nil {
					c.ReportRelated(in.Pos(), related, "input port %q of %q %s, so it takes its default %s", b.Name, n.Def.Name, missing, ast.ExprString(def))
				} else {
					c.ReportRelated(in.Pos(), related, "input port %q of %q %s, so it %s", b.Name, n.Def.Name, missing, holds)
				}
			case outputOmitted:
				c.ReportRelated(in.Pos(), related, "%s port %q of %q is not connected: connect it, or write .%s() to leave it open", b.Direction, b.Name, n.Def.Name, b.Name)
			}
		}
		return true
	})
}

// portDefault is the default value of an input port, nil if it has none. Only
// an input in an ANSI header can have one (LRM 23.2.2.4).
func portDefault(b elab.PortBinding) ast.Expr {
	if b.Port == nil {
		return nil
	}
	if p := b.Port.Port; p != nil && p.Direction == ast.DirInput {
		return p.DefaultExpr
	}
	return nil
}

// hasWildcard reports whether an instance connects ports with ".*", so a port
// left out is one ".*" found no signal for (LRM 23.3.2.4).
func hasWildcard(in *ast.Instance) bool {
	for i := range in.Connections {
		if in.Connections[i].Wildcard {
			return true
		}
	}
	return false
}

// pulled is the `unconnected_drive in force where n's definition was declared,
// "pull0" or "pull1", or "" if none was (LRM 22.9).
func pulled(n *elab.Node) string {
	if c, ok := n.Def.Decl.(*ast.Container); ok {
		return c.UnconnectedDrive
	}
	return ""
}
