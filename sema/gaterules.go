package sema

import (
	"strconv"

	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/diag"
)

// gateShape is what a built-in gate takes: its delay count at most, and the
// least and greatest number of terminals (LRM 28.3, 28.4).
type gateShape struct{ delays, minTerms, maxTerms int }

var gateShapes = func() map[string]gateShape {
	m := map[string]gateShape{}
	for _, g := range []string{"and", "nand", "or", "nor", "xor", "xnor"} {
		m[g] = gateShape{2, 3, 1 << 20}
	}
	for _, g := range []string{"buf", "not"} {
		m[g] = gateShape{2, 2, 1 << 20}
	}
	for _, g := range []string{"bufif0", "bufif1", "notif0", "notif1"} {
		m[g] = gateShape{3, 3, 3}
	}
	for _, g := range []string{"nmos", "pmos", "rnmos", "rpmos"} {
		m[g] = gateShape{3, 3, 3}
	}
	for _, g := range []string{"cmos", "rcmos"} {
		m[g] = gateShape{3, 4, 4}
	}
	for _, g := range []string{"tran", "rtran"} {
		m[g] = gateShape{0, 2, 2}
	}
	for _, g := range []string{"tranif0", "tranif1", "rtranif0", "rtranif1"} {
		m[g] = gateShape{2, 3, 3}
	}
	m["pullup"] = gateShape{0, 1, 1}
	m["pulldown"] = gateShape{0, 1, 1}
	return m
}()

// gateRules checks a gate instantiation: delays, terminal counts, strengths,
// instance names and the widths of terminals of an instance array.
func (c *nameChecker) gateRules(s *Scope, n *ast.GateInstantiation) {
	shape, ok := gateShapes[n.Gate]
	if !ok || s == nil || c.suppress > 0 {
		return
	}
	add := func(clause string, at ast.Position, msg string) {
		c.set.Add(diag.Diagnostic{Code: diag.CodeInvalidType, Clause: clause, Severity: diag.Error, Range: at, Message: msg})
	}
	if len(n.Delay) > shape.delays {
		add("28.3.3", n.Pos(), "a "+n.Gate+" takes at most "+strconv.Itoa(shape.delays)+" delay(s), not "+strconv.Itoa(len(n.Delay))+"")
	}
	if len(n.DriveStrength) > 0 {
		zero := func(x string) bool { return len(x) > 1 && x[len(x)-1] == '0' }
		one := func(x string) bool { return len(x) > 1 && x[len(x)-1] == '1' }
		st := n.DriveStrength
		switch {
		case (n.Gate == "pullup" || n.Gate == "pulldown") && len(st) == 1:
			want := one
			if n.Gate == "pulldown" {
				want = zero
			}
			for _, x := range st {
				if !want(x) {
					add("28.10", n.Pos(), "a "+n.Gate+" takes one strength for "+map[bool]string{true: "1", false: "0"}[n.Gate == "pullup"]+"")
				}
			}
		case len(st) == 2 && n.Gate != "pullup" && n.Gate != "pulldown":
			switch {
			case st[0] == "highz0" && st[1] == "highz1" || st[0] == "highz1" && st[1] == "highz0":
				add("28.3.2", n.Pos(), "a drive strength cannot be highz for both values")
			case zero(st[0]) && zero(st[1]) || one(st[0]) && one(st[1]):
				add("28.3.2", n.Pos(), "a drive strength gives one strength for 0 and one for 1")
			}
		}
	}
	names := c.gateNames[s]
	for i := range n.Instances {
		in := &n.Instances[i]
		if len(in.Terminals) < shape.minTerms || len(in.Terminals) > shape.maxTerms {
			add(gateClause(n.Gate), in.Pos(), "a "+n.Gate+" has "+terminalRange(shape)+" terminal(s), not "+strconv.Itoa(len(in.Terminals)))
		}
		if in.Name != "" {
			if names == nil {
				if c.gateNames == nil {
					c.gateNames = map[*Scope]map[string]bool{}
				}
				names = map[string]bool{}
				c.gateNames[s] = names
			}
			if names[canonName(in.Name)] {
				add("28.3.4", in.Pos(), "instance name "+in.Name+" is already used")
			}
			names[canonName(in.Name)] = true
		}
		if len(in.UnpackedDims) == 1 {
			c.whereWritten(func(c *nameChecker) { c.gateArrayWidths(s, in) })
		}
	}
}

func terminalRange(g gateShape) string {
	switch {
	case g.maxTerms >= 1<<20:
		return "at least " + strconv.Itoa(g.minTerms)
	case g.minTerms == g.maxTerms:
		return strconv.Itoa(g.minTerms)
	}
	return strconv.Itoa(g.minTerms) + " to " + strconv.Itoa(g.maxTerms)
}

// gateArrayWidths checks that each terminal of an array of gates is one bit or
// as wide as the array (LRM 28.3.5).
func (c *nameChecker) gateArrayWidths(s *Scope, in *ast.GateInstance) {
	d := &in.UnpackedDims[0]
	if d.LeftExpr == nil {
		return
	}
	if d.RightExpr == nil {
		c.sizeBound(s, in.UnpackedDims)
		if n, _ := c.ask().Eval(s, d.LeftExpr); !n.Invalid() { // "[N]" is "[0:N-1]" (LRM 7.4.2)
			if size, ok := n.Int64(); ok && size > 0 {
				c.gateTerminals(s, in, int(size))
			}
		}
		return
	}
	lo, _ := c.ask().Eval(s, d.LeftExpr)
	hi, _ := c.ask().Eval(s, d.RightExpr)
	a, ok1 := lo.Int64()
	b, ok2 := hi.Int64()
	if !ok1 || !ok2 || lo.Invalid() || hi.Invalid() {
		return
	}
	count := int(b - a)
	if count < 0 {
		count = -count
	}
	count++
	c.gateTerminals(s, in, count)
}

// gateTerminals is gateArrayWidths for an array of count gates.
func (c *nameChecker) gateTerminals(s *Scope, in *ast.GateInstance, count int) {
	for _, t := range in.Terminals {
		x, _ := c.ask().Query(s, t)
		if x == nil || unknownType(x.Type()) || IsInvalid(x.Type()) {
			continue
		}
		if w, ok := Bits(x.Type()); ok && IsIntegral(x.Type()) && w != 1 && w != count {
			c.set.Add(diag.Diagnostic{Code: diag.CodeInvalidType, Clause: "28.3.6", Severity: diag.Error, Range: t.Pos(),
				Message: "a terminal of an array of " + strconv.Itoa(count) + " gates is 1 or " + strconv.Itoa(count) + " bits, not " + strconv.Itoa(w)})
		}
	}
}

// gateClause is the clause that describes the terminals of a gate kind.
func gateClause(gate string) string {
	switch gate {
	case "buf", "not":
		return "28.5"
	case "bufif0", "bufif1", "notif0", "notif1":
		return "28.6"
	case "nmos", "pmos", "rnmos", "rpmos":
		return "28.7"
	case "tran", "rtran", "tranif0", "tranif1", "rtranif0", "rtranif1":
		return "28.8"
	case "cmos", "rcmos":
		return "28.9"
	case "pullup", "pulldown":
		return "28.10"
	}
	return "28.4"
}
