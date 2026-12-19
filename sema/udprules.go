package sema

import (
	"strconv"
	"strings"

	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/diag"
)

// udpRules checks a primitive declaration against LRM chapter 29: the output
// is the first port and the only one, ports are scalar inputs, every table row
// has a field for each input (and a current state for a sequential one), no
// two rows disagree, and the initial value is 0, 1 or x.
func (c *nameChecker) udpRules(n *ast.UDP) {
	if c.suppress > 0 {
		return
	}
	add := func(clause string, at ast.Position, msg string) {
		c.set.Add(diag.Diagnostic{Code: diag.CodeInvalidType, Clause: clause, Severity: diag.Error, Range: at, Message: msg})
	}
	inputs, outputs := 0, 0
	seqOutput := false
	if ex := c.m.comp.index().externs[key(n.Name)]; n.WildcardPorts && (ex == nil || ex.Kind != "primitive") {
		c.set.Add(diag.Diagnostic{Code: diag.CodeUndeclared, Clause: "23.5", Severity: diag.Error, Range: n.Pos(),
			Message: "primitive " + n.Name + " takes its ports from an extern declaration with (.*), and none is declared"})
		return // without its ports the rows cannot be checked
	}
	ports := c.m.comp.UDPPorts(n)
	for i := range ports {
		p := &ports[i]
		switch p.Direction {
		case ast.DirOutput:
			outputs++
			if i != 0 {
				add("29.3", p.Pos(), "the output of a primitive is its first port")
			}
			seqOutput = p.Type.Name == "reg"
		case ast.DirInput, "":
			inputs++
		case ast.DirInout:
			add("29.3", p.Pos(), "a primitive has inputs and one output, not an inout")
		}
		if len(p.Type.PackedDims) > 0 {
			add("29.3", p.Pos(), "a primitive port is a scalar")
		}
	}
	if outputs > 1 {
		add("29.3", n.Pos(), "a primitive has one output")
	}
	for _, d := range n.Body {
		if v, ok := d.(*ast.Variable); ok && v.Type.Name == "reg" {
			seqOutput = true // "output q; reg q;"
		}
	}
	for _, d := range n.Body {
		if in, ok := d.(*ast.Initial); ok {
			if !seqOutput && !n.Sequential {
				add("29.3.3", in.Pos(), "only a sequential primitive has an initial value")
			}
			if a, ok := in.Body.(*ast.Assign); ok {
				if lit, ok := a.RHS.(*ast.Literal); ok && !validUDPInitial(lit.Text) {
					add("29.3.3", lit.Pos(), "the initial value of a primitive is 0, 1 or x")
				}
			}
		}
	}
	type key struct{ in, cur string }
	seen := map[key]string{}
	for i := range n.Rows {
		r := &n.Rows[i]
		if len(r.Inputs) != inputs {
			add("29.3.4", r.Pos(), "a table row has "+strconv.Itoa(inputs)+" input field(s), not "+strconv.Itoa(len(r.Inputs))+"")
			continue
		}
		if seqOutput && r.Current == "" {
			add("29.3.4", r.Pos(), "a sequential primitive row has a current state field")
		}
		if !seqOutput && r.Current != "" {
			add("29.3", r.Pos(), "a combinational primitive row has no current state field")
		}
		if !strings.ContainsAny(strings.Join(r.Inputs, "")+r.Current, "?bBxX(*") {
			k := key{strings.Join(r.Inputs, " "), r.Current}
			if prev, ok := seen[k]; ok && prev != r.Next {
				add("29.3", r.Pos(), "this row and an earlier one have the same inputs but different outputs")
			}
			seen[k] = r.Next
		}
	}
}

func validUDPInitial(t string) bool {
	switch strings.ToLower(t) {
	case "0", "1", "x", "1'b0", "1'b1", "1'bx", "1'b x":
		return true
	}
	return false
}
