package sema

import (
	"regexp"
	"strings"

	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/diag"
)

var timeLiteral = regexp.MustCompile(`^(\d+)(s|ms|us|ns|ps|fs)$`)

var timeExponent = map[string]int{"s": 0, "ms": -3, "us": -6, "ns": -9, "ps": -12, "fs": -15}

// timeRules checks the timeunit and timeprecision declarations of a design
// element: each given once, before anything else in it, with a magnitude of 1,
// 10 or 100, and a precision no coarser than the unit (LRM 3.14.2.2).
func (c *nameChecker) timeRules(body []ast.Decl) {
	if c.suppress > 0 {
		return
	}
	add := func(clause string, at ast.Position, msg string) {
		c.set.Add(diag.Diagnostic{Code: diag.CodeInvalidType, Clause: clause, Severity: diag.Error, Range: at, Message: msg})
	}
	exponent := func(lit string) (int, bool) {
		m := timeLiteral.FindStringSubmatch(strings.ReplaceAll(lit, " ", ""))
		if m == nil {
			return 0, false
		}
		mag, ok := map[string]int{"1": 0, "10": 1, "100": 2}[m[1]]
		return mag + timeExponent[m[2]], ok
	}
	var unit, prec int
	haveUnit, havePrec, other := false, false, false
	for _, d := range body {
		t, ok := d.(*ast.TimeUnit)
		if !ok {
			other = true
			continue
		}
		if other {
			add("3.14.2.2", t.Pos(), t.Keyword+" comes before the other items of its element")
		}
		e, ok := exponent(t.Value)
		if !ok {
			add("3.14.2.2", t.Pos(), t.Keyword+" takes a magnitude of 1, 10 or 100 and a time unit")
			continue
		}
		switch {
		case t.Keyword == "timeunit" && haveUnit, t.Keyword == "timeprecision" && havePrec:
			add("3.14.2.2", t.Pos(), t.Keyword+" is declared twice in one element")
			continue
		case t.Keyword == "timeunit":
			unit, haveUnit = e, true
			if t.Divisor != "" {
				if pe, ok := exponent(t.Divisor); ok {
					prec, havePrec = pe, true
				}
			}
		default:
			prec, havePrec = e, true
		}
		if haveUnit && havePrec && prec > unit {
			add("3.14.2.2", t.Pos(), "the time precision is no coarser than the time unit")
		}
	}
}
