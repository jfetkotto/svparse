package sema

import (
	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/diag"
)

// strengthPolarity recognizes the strength0 and strength1 productions of
// LRM A.2.2.2. Only drive pairs can substitute highz for either strength.
func strengthPolarity(word string, allowHighZ bool) byte {
	switch word {
	case "supply0", "strong0", "pull0", "weak0":
		return '0'
	case "supply1", "strong1", "pull1", "weak1":
		return '1'
	case "highz0", "highz1":
		if allowHighZ {
			return word[len(word)-1]
		}
	}
	return 0
}

// driveStrength checks net, assignment, gate and UDP pairs (LRM A.2.2.2).
// The parser reports length errors. An invalid pair takes precedence over
// a missing net initializer.
func (c *nameChecker) driveStrength(at ast.Position, st []string, clause string) bool {
	if len(st) != 2 {
		return false
	}
	a, b := strengthPolarity(st[0], true), strengthPolarity(st[1], true)
	var msg string
	switch {
	case a == 0 || b == 0:
		clause = "A.2.2.2"
		msg = "a charge strength cannot be part of a drive strength pair"
	case a == b:
		msg = "a drive strength pair must specify both 0 and 1"
	case strengthPolarity(st[0], false) == 0 && strengthPolarity(st[1], false) == 0:
		msg = "a drive strength cannot be highz for both values"
	default:
		return true
	}
	c.set.Add(diag.Diagnostic{Code: diag.CodeInvalidType, Clause: clause, Severity: diag.Error, Range: at, Message: msg})
	return false
}

// LRM A.3.2 allows either order in a pull pair, but a single strength
// must match the value driven by the source (LRM 28.10).
func (c *nameChecker) pullStrength(n *ast.GateInstantiation) {
	st := n.DriveStrength
	clause := "A.3.2"
	var msg string
	switch len(st) {
	case 1:
		want := byte('1')
		msg = "a single pullup strength must be supply1, strong1, pull1 or weak1"
		if n.Gate == "pulldown" {
			want = '0'
			msg = "a single pulldown strength must be supply0, strong0, pull0 or weak0"
		}
		got := strengthPolarity(st[0], false)
		if got == want {
			return
		}
		if got != 0 {
			clause = "28.10"
		}
	case 2:
		a, b := strengthPolarity(st[0], false), strengthPolarity(st[1], false)
		if a != 0 && b != 0 && a != b {
			return
		}
		msg = "a " + n.Gate + " strength pair must specify 0 and 1 without highz or charge strengths"
	default:
		return
	}
	c.set.Add(diag.Diagnostic{Code: diag.CodeInvalidType, Clause: clause, Severity: diag.Error, Range: n.Pos(), Message: msg})
}
